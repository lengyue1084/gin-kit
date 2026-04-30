package startup

import (
	"context"
	"time"

	"github.com/lengyue1084/gin-kit/internal/biz"
	_const "github.com/lengyue1084/gin-kit/pkg/const"
	"github.com/lengyue1084/gin-kit/pkg/logger"
)

type Ticker struct {
	stop  chan struct{}
	tasks *biz.StartupTaskRunner
	log   *logger.Logger
}

func NewTicker(tasks *biz.StartupTaskRunner, log *logger.Logger) *Ticker {
	return &Ticker{
		stop:  make(chan struct{}),
		tasks: tasks,
		log:   log,
	}
}

func (t *Ticker) Start() {
	timer := time.NewTicker(time.Second * _const.RefreshTickerTime)
	defer timer.Stop()
	for {
		select {
		case <-timer.C:
			t.runPeriodic()
		case <-t.stop:
			return
		}
	}
}

func (t *Ticker) RunOnce() {
	defer func() {
		if r := recover(); r != nil {
			t.log.Errorf("run once task panic recovered: %v", r)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*_const.CommonContextTimeout)
	defer cancel()
	if err := t.tasks.RunOnce(ctx); err != nil {
		t.log.Errorf("startup tasks failed: %v", err)
	}
}

func (t *Ticker) runPeriodic() {
	defer func() {
		if r := recover(); r != nil {
			t.log.Errorf("periodic task panic recovered: %v", r)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*_const.CommonContextTimeout)
	defer cancel()
	t.tasks.RunPeriodic(ctx)
}

func (t *Ticker) Stop() {
	select {
	case <-t.stop:
	default:
		close(t.stop)
	}
}
