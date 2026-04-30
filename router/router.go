package router

import (
	"github.com/gin-gonic/gin"
	"github.com/google/wire"
	"github.com/lengyue1084/ginapi/api"
	"github.com/lengyue1084/ginapi/internal/service"
)

var ProviderSet = wire.NewSet(NewApp, NewRouter)

func NewRouter(app *App, exampleService *service.ExampleService) *gin.Engine {
	app.app.GET("/health", func(c *gin.Context) {
		c.JSON(200, &api.HealthResponse{
			Status:  "ok",
			Service: "ginapi-scaffold",
		})
	})

	app.app.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	example := app.app.Group("/example")
	example.Use(app.mw.TimeoutMiddleware(app.timeout))
	{
		example.GET("", exampleService.List)
		example.POST("", exampleService.Create)
	}

	app.app.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{"message": "404 not found"})
	})

	return app.app
}
