package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cloudflare/tableflip"
	"github.com/lengyue1084/gin-kit/internal/conf"
)

var (
	flagConf string
)

func init() {
	flag.StringVar(&flagConf, "conf", "./configs", "config dir, eg: -conf /configs")
}

func main() {
	flag.Parse()
	config := conf.NewConf(flagConf)

	engine, cleanup, err := initApp(config)
	if err != nil {
		panic(err)
	}
	defer cleanup()

	addr := fmt.Sprintf("%s:%s",
		config.Conf.GetString("server.http.addr"),
		config.Conf.GetString("server.http.port"))

	upg, restartEnabled, err := newUpgrader(config)
	if err != nil {
		panic(err)
	}
	if upg != nil {
		defer upg.Stop()
		watchRestartSignals(upg)
	}

	listener, err := listen(upg, "tcp", addr)
	if err != nil {
		panic(err)
	}

	srv := &http.Server{
		Handler: engine.Engine.GetEngine(),
	}

	go func() {
		log.Printf("server listening on %s", addr)
		if err := srv.Serve(listener); err != nil && err != http.ErrServerClosed {
			log.Printf("listen failed: %v", err)
		}
	}()

	var pprofSrv *http.Server
	if config.Conf.GetBool("server.pprof.enabled") {
		pprofPort := config.Conf.GetString("server.pprof.port")
		if pprofPort == "" {
			pprofPort = "6060"
		}
		pprofAddr := ":" + pprofPort
		pprofListener, err := listen(upg, "tcp", pprofAddr)
		if err != nil {
			panic(err)
		}
		pprofSrv = &http.Server{
			Handler: http.DefaultServeMux,
		}
		go func() {
			log.Printf("pprof server listening on %s", pprofAddr)
			if err := pprofSrv.Serve(pprofListener); err != nil && err != http.ErrServerClosed {
				log.Printf("pprof server error: %v", err)
			}
		}()
	}

	if upg != nil {
		if err := upg.Ready(); err != nil {
			panic(err)
		}
	}

	log.Printf("%s, shutting down...", waitForShutdown(upg, restartEnabled))

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	time.AfterFunc(35*time.Second, func() {
		log.Println("graceful shutdown timed out, forcing exit")
		os.Exit(1)
	})

	if pprofSrv != nil {
		if err := pprofSrv.Shutdown(ctx); err != nil {
			log.Printf("pprof server shutdown error: %v", err)
		}
	}

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("server shutdown error: %v", err)
	}
	log.Println("server stopped, running cleanup...")
}

func newUpgrader(config *conf.Conf) (*tableflip.Upgrader, bool, error) {
	restartEnabled := config.Conf.GetBool("server.graceful_restart.enabled")
	if !restartEnabled {
		return nil, false, nil
	}

	upg, err := tableflip.New(tableflip.Options{
		PIDFile: config.Conf.GetString("server.graceful_restart.pid_file"),
	})
	if err == nil {
		return upg, true, nil
	}
	if errors.Is(err, tableflip.ErrNotSupported) {
		log.Printf("graceful restart is not supported on this platform, fallback to graceful shutdown only")
		return nil, false, nil
	}
	return nil, false, err
}

func watchRestartSignals(upg *tableflip.Upgrader) {
	reload := make(chan os.Signal, 1)
	signal.Notify(reload, syscall.SIGHUP)

	go func() {
		for range reload {
			log.Printf("received SIGHUP, starting graceful restart")
			if err := upg.Upgrade(); err != nil {
				log.Printf("graceful restart failed: %v", err)
			}
		}
	}()
}

func listen(upg *tableflip.Upgrader, network, addr string) (net.Listener, error) {
	if upg != nil {
		return upg.Listen(network, addr)
	}
	return net.Listen(network, addr)
}

func waitForShutdown(upg *tableflip.Upgrader, restartEnabled bool) string {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	if upg == nil {
		sig := <-quit
		return fmt.Sprintf("received signal %v", sig)
	}

	select {
	case sig := <-quit:
		return fmt.Sprintf("received signal %v", sig)
	case <-upg.Exit():
		if restartEnabled {
			return "graceful restart completed in child process"
		}
		return "upgrader exit requested"
	}
}
