package router

import (
	"ue-digital-twin/internal/config"
	"ue-digital-twin/internal/handler"
	"ue-digital-twin/internal/middleware"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
)

func MountSecure(v1 *gin.RouterGroup, h *handler.Handler, cfg *config.Config, e *casbin.Enforcer) {
	secure := v1.Group("/secure")
	secure.Use(middleware.Auth(cfg), middleware.Enforce(e))
	secure.GET("/profile", h.Profile())
	secure.GET("/report", h.Report())
	secure.PUT("/items/:id", h.PutItem())
}
