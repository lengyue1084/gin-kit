package biz

import (
	"context"

	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	NewExampleUseCase,
	NewStartupTaskRunner,
)

type Transaction interface {
	ExecTx(ctx context.Context, fn func(ctx context.Context) error) error
}
