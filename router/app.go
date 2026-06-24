package router

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lengyue1084/gin-kit/internal/conf"
	"github.com/lengyue1084/gin-kit/internal/pkg/startup"
	"github.com/lengyue1084/gin-kit/middleware"
)

type App struct {
	app     *gin.Engine
	mw      *middleware.Middleware
	timeout time.Duration
}

func NewApp(mw *middleware.Middleware, conf *conf.Conf, initializer *startup.Initializer) *App {
	if !conf.Conf.GetBool("server.dev") {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	proxies := conf.Conf.GetStringSlice("server.http.trusted_proxies")
	if len(proxies) == 0 {
		_ = r.SetTrustedProxies(nil)
	} else {
		_ = r.SetTrustedProxies(proxies)
	}

	timeoutDuration := conf.Conf.GetDuration("server.http.timeout")
	if timeoutDuration <= 0 {
		timeoutDuration = conf.Conf.GetDuration("server.timeout")
	}

	r.Use(
		mw.TraceIdMiddleware(),
		mw.CorsMiddleware(),
		mw.RecoveryMiddleware(),
		mw.LoggerMiddleware(),
	)

	if err := initializer.Initialize(); err != nil {
		initializer.Log.Infof("application initialization failed: %v", err)
	}
	initializer.Log.Info("application initialization completed")

	return &App{
		app:     r,
		mw:      mw,
		timeout: timeoutDuration,
	}
}

// GetEngine returns the underlying gin.Engine
func (a *App) GetEngine() *gin.Engine {
	return a.app
}

// RegisterGlobalMiddleware 注册全局中间件
func (a *App) RegisterGlobalMiddleware(handlers ...gin.HandlerFunc) {
	for _, h := range handlers {
		a.app.Use(h)
	}
}
