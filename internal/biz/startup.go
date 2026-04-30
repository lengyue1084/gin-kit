package biz

import (
	"context"
	"time"

	"github.com/lengyue1084/gin-kit/pkg/logger"
)

type StartupTaskRunner struct {
	log *logger.Logger
}

func NewStartupTaskRunner(log *logger.Logger) *StartupTaskRunner {
	return &StartupTaskRunner{log: log}
}

func (r *StartupTaskRunner) RunOnce(ctx context.Context) error {
	r.log.WithContext(ctx).Info("startup tasks completed")
	return nil
}

func (r *StartupTaskRunner) RunPeriodic(ctx context.Context) {
	r.log.WithContext(ctx).Infof("periodic task tick at %s", time.Now().Format(time.RFC3339))
}
