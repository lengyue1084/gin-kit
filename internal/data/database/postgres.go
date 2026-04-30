package database

import (
	"context"
	"fmt"

	"github.com/lengyue1084/gin-kit/internal/conf"
	"github.com/lengyue1084/gin-kit/internal/data/model"
	"github.com/lengyue1084/gin-kit/pkg/logger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewPgClient(config *conf.Conf, log2 *logger.GormLogger, log *logger.Logger) (*gorm.DB, func(), error) {
	dsn := config.Conf.GetString("data.database.pg_source")
	gormConfig := &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true}
	if config.Conf.GetBool("data.database.log_sql") {
		gormConfig.Logger = log2
	}
	dbOpen, err := gorm.Open(postgres.New(postgres.Config{
		DSN:                  dsn,
		PreferSimpleProtocol: false,
	}), gormConfig)
	if err != nil {
		return nil, nil, err
	}
	db, err := dbOpen.DB()
	if err != nil {
		return nil, nil, err
	}
	db.SetMaxIdleConns(config.Conf.GetInt("data.database.pg_max_idle_conn"))
	db.SetMaxOpenConns(config.Conf.GetInt("data.database.pg_max_open_conn"))
	if maxLifetime := config.Conf.GetDuration("data.database.pg_conn_max_lifetime"); maxLifetime > 0 {
		db.SetConnMaxLifetime(maxLifetime)
	}
	if maxIdleTime := config.Conf.GetDuration("data.database.pg_conn_max_idle_time"); maxIdleTime > 0 {
		db.SetConnMaxIdleTime(maxIdleTime)
	}
	if err := db.PingContext(context.Background()); err != nil {
		return nil, nil, fmt.Errorf("%s", err)
	}
	if config.Conf.GetBool("data.database.auto_migrate") {
		if err := dbOpen.AutoMigrate(model.Models()...); err != nil {
			return nil, nil, fmt.Errorf("%s", err)
		}
	}
	cleanup := func() {
		_ = db.Close()
	}
	log.Info("open postgresql success")
	return dbOpen, cleanup, nil
}
