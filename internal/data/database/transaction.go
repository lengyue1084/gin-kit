package database

import (
	"context"

	"github.com/lengyue1084/gin-kit/internal/biz"
	_const "github.com/lengyue1084/gin-kit/pkg/const"
	"gorm.io/gorm"
)

type transaction struct {
	data *Data
}

func NewTransaction(d *Data) biz.Transaction {
	return &transaction{data: d}
}

func (t *transaction) ExecTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return t.data.DB.Transaction(func(tx *gorm.DB) error {
		ctx = context.WithValue(ctx, _const.TxKey, tx)
		return fn(ctx)
	})
}
