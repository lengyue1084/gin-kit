//go:build wireinject
// +build wireinject

package main

import (
	"github.com/gin-gonic/gin"
	"github.com/google/wire"
	"github.com/lengyue1084/gin-kit/internal/biz"
	"github.com/lengyue1084/gin-kit/internal/conf"
	"github.com/lengyue1084/gin-kit/internal/data"
	"github.com/lengyue1084/gin-kit/internal/data/database"
	"github.com/lengyue1084/gin-kit/internal/pkg/startup"
	"github.com/lengyue1084/gin-kit/internal/service"
	"github.com/lengyue1084/gin-kit/middleware"
	"github.com/lengyue1084/gin-kit/pkg/logger"
	"github.com/lengyue1084/gin-kit/router"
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
