package database

import (
	"context"
	"fmt"

	"github.com/go-redis/redis/v8"
	"github.com/lengyue1084/gin-kit/internal/conf"
	"github.com/lengyue1084/gin-kit/pkg/logger"
)

func NewRedisClient(config *conf.Conf, log *logger.Logger) (*redis.Client, func(), error) {
	ctx := context.Background()
	rdb := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%s", config.Conf.GetString("data.redis.addr"), config.Conf.GetString("data.redis.port")),
		Username:     config.Conf.GetString("data.redis.username"),
		Password:     config.Conf.GetString("data.redis.password"),
		DB:           config.Conf.GetInt("data.redis.default_db"),
		DialTimeout:  config.Conf.GetDuration("data.redis.dial_timeout"),
		ReadTimeout:  config.Conf.GetDuration("data.redis.read_timeout"),
		WriteTimeout: config.Conf.GetDuration("data.redis.write_timeout"),
		PoolSize:     config.Conf.GetInt("data.redis.pool_size"),
		MinIdleConns: config.Conf.GetInt("data.redis.min_idle_conns"),
		MaxRetries:   config.Conf.GetInt("data.redis.max_retries"),
	})
	_, err := rdb.Ping(ctx).Result()
	cleanup := func() {
		_ = rdb.Close()
	}
	if err != nil {
		return nil, cleanup, err
	}
	log.Info("open redis success")
	return rdb, cleanup, nil
}
