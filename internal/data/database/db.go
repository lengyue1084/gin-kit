package database

import (
	"context"
	"fmt"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/go-redis/redis/v8"
	"github.com/lengyue1084/gin-kit/internal/conf"
	_const "github.com/lengyue1084/gin-kit/pkg/const"
	"github.com/lengyue1084/gin-kit/pkg/logger"
	"gorm.io/gorm"
)

type Data struct {
	DB      *gorm.DB
	Redis   *redis.Client
	ES      *elasticsearch.Client
	ESIndex string
}

func NewData(db *gorm.DB, redis *redis.Client, es *elasticsearch.Client, config *conf.Conf, log *logger.Logger) (*Data, func(), error) {
	idx := config.Conf.GetString("data.elasticsearch.usage_index")
	if idx == "" {
		idx = _const.DefaultESIndex
	}
	cleanup := func() {
		log.Info("closing the data resources")
	}
	return &Data{DB: db, Redis: redis, ES: es, ESIndex: idx}, cleanup, nil
}

func (m *Data) GetDB(ctx context.Context) (*gorm.DB, error) {
	if tx, ok := ctx.Value(_const.TxKey).(*gorm.DB); ok {
		return tx, nil
	}
	return nil, fmt.Errorf("transaction does not exist in context")
}
