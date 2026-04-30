package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/lengyue1084/ginapi/internal/conf"
)

// go build -ldflags "-X main.Version=x.y.z"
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

	srv := &http.Server{
		Addr:    addr,
		Handler: engine,
	}

	go func() {
		log.Printf("server listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen failed: %v", err)
		}
	}()

	var pprofSrv *http.Server
	if config.Conf.GetBool("server.pprof.enabled") {
		pprofPort := config.Conf.GetString("server.pprof.port")
		if pprofPort == "" {
			pprofPort = "6060"
		}
		pprofAddr := ":" + pprofPort
		pprofSrv = &http.Server{
			Addr:    pprofAddr,
			Handler: http.DefaultServeMux,
		}
		go func() {
			log.Printf("pprof server listening on %s", pprofAddr)
			if err := pprofSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Printf("pprof server error: %v", err)
			}
		}()
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	log.Printf("received signal %v, shutting down...", sig)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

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
