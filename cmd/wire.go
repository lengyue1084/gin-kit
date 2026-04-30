//go:build wireinject
// +build wireinject

package main

import (
	"github.com/gin-gonic/gin"
	"github.com/google/wire"
	"github.com/lengyue1084/ginapi/internal/biz"
	"github.com/lengyue1084/ginapi/internal/conf"
	"github.com/lengyue1084/ginapi/internal/data"
	"github.com/lengyue1084/ginapi/internal/data/database"
	"github.com/lengyue1084/ginapi/internal/pkg/startup"
	"github.com/lengyue1084/ginapi/internal/service"
	"github.com/lengyue1084/ginapi/middleware"
	"github.com/lengyue1084/ginapi/pkg/logger"
	"github.com/lengyue1084/ginapi/router"
)

func initApp(config *conf.Conf) (*gin.Engine, func(), error) {
	panic(wire.Build(
		middleware.ProviderSet,
		data.ProviderSet,
		biz.ProviderSet,
		service.ProviderSet,
		router.ProviderSet,
		logger.ProviderSet,
		database.ProviderSet,
		startup.ProviderSet,
	))
}
