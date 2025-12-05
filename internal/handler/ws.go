package handler

import (
    "net/http"
    "strings"

    "github.com/gorilla/websocket"
    "github.com/gin-gonic/gin"
    "ue-digital-twin/internal/auth"
    "ue-digital-twin/internal/response"
    "ue-digital-twin/internal/ws"
)

// @Summary WebSocket 握手
// @Tags Public
// @Produce json
// @Success 101 {string} string "Switching Protocols"
// @Router /api/v1/ws [get]
func (h *Handler) WS(hub *ws.Hub) gin.HandlerFunc {
    up := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
    return func(c *gin.Context) {
        hval := c.GetHeader("Authorization")
        if hval != "" && strings.HasPrefix(hval, "Bearer ") {
            tok := strings.TrimPrefix(hval, "Bearer ")
            _, _ = auth.Parse(h.cfg.Auth.JwtSecret, tok)
        }
        conn, err := up.Upgrade(c.Writer, c.Request, nil)
        if err != nil {
            response.Fail(c, 400, response.CodeBadRequest, "upgrade failed", err.Error())
            return
        }
        cli := ws.NewClient(conn)
        hub.Register(cli)
        cli.Start(hub)
    }
}
