package database

import (
	"context"
	"fmt"
	"strings"

	"github.com/lengyue1084/gin-kit/internal/conf"
	"github.com/lengyue1084/gin-kit/internal/data/model"
	"github.com/lengyue1084/gin-kit/pkg/logger"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func isDuplicateKeyError(err error) bool {
	return err != nil && strings.Contains(err.Error(), "Error 1061")
}

func NewMysqlClient(config *conf.Conf, log *logger.Logger) (*gorm.DB, func(), error) {
	dsn := config.Conf.GetString("data.database.source")
	mysqlConfig := mysql.Config{
		DSN:                       dsn,
		DefaultStringSize:         255,
		DisableDatetimePrecision:  true,
		DontSupportRenameIndex:    true,
		DontSupportRenameColumn:   true,
		SkipInitializeWithVersion: false,
	}
	dbOpen, err := gorm.Open(mysql.New(mysqlConfig), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		log.Errorf("open mysql error:%+v", zap.Error(err))
		return nil, nil, err
	}
	db, err := dbOpen.DB()
	if err != nil {
		log.Errorf("get mysql instance error:%+v", zap.Error(err))
		return nil, nil, err
	}
	db.SetMaxIdleConns(config.Conf.GetInt("data.database.max_idle_conn"))
	db.SetMaxOpenConns(config.Conf.GetInt("data.database.max_open_conn"))
	if maxLifetime := config.Conf.GetDuration("data.database.conn_max_lifetime"); maxLifetime > 0 {
		db.SetConnMaxLifetime(maxLifetime)
	}
	if maxIdleTime := config.Conf.GetDuration("data.database.conn_max_idle_time"); maxIdleTime > 0 {
		db.SetConnMaxIdleTime(maxIdleTime)
	}
	if err := db.PingContext(context.Background()); err != nil {
		return nil, nil, fmt.Errorf("%s", err)
	}
	if config.Conf.GetBool("data.database.auto_migrate") {
		if err := dbOpen.AutoMigrate(model.Models()...); err != nil {
			if isDuplicateKeyError(err) {
				log.Warnw("auto migrate warning", "error", err)
			} else {
				return nil, nil, fmt.Errorf("%s", err)
			}
		}
		log.Info("mysql auto migrate completed")
	}
	cleanup := func() {
		if err := db.Close(); err != nil {
			log.Errorf("close mysql err:%+v", zap.Error(err))
		}
	}
	log.Info("open mysql success")
	return dbOpen, cleanup, nil
}
