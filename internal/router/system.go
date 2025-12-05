package router

import (
    "github.com/gin-gonic/gin"
    "ue-digital-twin/internal/handler"
)

func MountSystem(r *gin.Engine, h *handler.Handler) {
    r.GET("/healthz", h.Health())
}
