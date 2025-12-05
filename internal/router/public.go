package router

import (
    "github.com/gin-gonic/gin"
    "ue-digital-twin/internal/handler"
    "ue-digital-twin/internal/ws"
)

func MountPublic(v1 *gin.RouterGroup, h *handler.Handler, hub *ws.Hub) {
    v1.GET("/ping", h.Ping())
    v1.POST("/token", h.Token())
    v1.GET("/ws", h.WS(hub))
}
