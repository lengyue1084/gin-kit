package startup

import (
	"sync"

	"github.com/google/wire"
	"github.com/lengyue1084/gin-kit/internal/conf"
	"github.com/lengyue1084/gin-kit/pkg/logger"
)

var ProviderSet = wire.NewSet(NewInitializer, NewTicker)

type Initializer struct {
	conf        *conf.Conf
	Log         *logger.Logger
	initialized bool
	mux         sync.Mutex
	ticker      *Ticker
}

func NewInitializer(conf *conf.Conf, ticker *Ticker, log *logger.Logger) (*Initializer, func()) {
	i := &Initializer{
		conf:   conf,
		Log:    log,
		mux:    sync.Mutex{},
		ticker: ticker,
	}
	cleanup := func() {
		i.Shutdown()
	}
	return i, cleanup
}

func (i *Initializer) Initialize() error {
	i.mux.Lock()
	defer i.mux.Unlock()
	if i.initialized {
		return nil
	}
	i.Log.Info("starting application initialization")
	i.ticker.RunOnce()
	go func() {
		defer func() {
			if r := recover(); r != nil {
				i.Log.Errorf("ticker panic: %v", r)
			}
		}()
		i.ticker.Start()
	}()
	i.initialized = true
	i.Log.Info("application initialization completed")
	return nil
}

func (i *Initializer) IsInitialized() bool {
	i.mux.Lock()
	defer i.mux.Unlock()
	return i.initialized
}

func (i *Initializer) Shutdown() {
	i.mux.Lock()
	defer i.mux.Unlock()
	if !i.initialized {
		return
	}
	i.Log.Info("shutting down initializer, stopping ticker")
	i.ticker.Stop()
	i.initialized = false
	i.Log.Info("ticker stopped")
}
