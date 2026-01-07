package interfaces

import (
	"github.com/Bin-hy/ue-server/internal/interfaces/middlewares"
	"github.com/Bin-hy/ue-server/internal/service"
	"github.com/gin-gonic/gin"
)

// 存放路由信息

func NewRouter(svc *service.Service) *gin.Engine {
	router := gin.New()

	router.Use(middlewares.RecoveryMiddleware())
	router.Use(gin.Logger())
	router.Use(middlewares.Cors())

	v1 := router.Group("/v1")
	{
		// 定义路由
		v1.GET("/ping", Ping)

		// User Location Routes
		v1.GET("/users/locations", GetUserLocationsHandler(svc))
		v1.GET("/users/:id/basic", GetUserBasicHandler(svc))

		// Test/Simulation Route
		v1.POST("/users/:id/location", UpdateUserLocationHandler(svc))

		// User Management Routes
		v1.GET("/users", ListUsersHandler(svc))
		v1.POST("/users", CreateUserHandler(svc))
		v1.PUT("/users/:id", UpdateUserHandler(svc))
		v1.PUT("/users/:id/status", UpdateUserStatusHandler(svc))
		v1.DELETE("/users/:id", DeleteUserHandler(svc))
	}
	return router
}

func Ping(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "pong",
	})
}
