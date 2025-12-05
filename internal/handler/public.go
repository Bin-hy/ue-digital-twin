package handler

import (
	"ue-digital-twin/internal/auth"
	"ue-digital-twin/internal/response"

	"github.com/gin-gonic/gin"
)

type TokenRequest struct {
	Name   string   `json:"name"`
	UserID string   `json:"user_id"`
	Dept   string   `json:"dept"`
	Roles  []string `json:"roles"`
}

// @Summary 健康检查
// @Tags System
// @Success 200 {object} response.Body
// @Router /healthz [get]
func (h *Handler) Health() gin.HandlerFunc {
	return func(c *gin.Context) {
		response.OK(c, gin.H{"status": "ok"})
	}
}

// @Summary Ping
// @Tags Public
// @Success 200 {object} response.Body
// @Router /api/v1/ping [get]
func (h *Handler) Ping() gin.HandlerFunc {
	return func(c *gin.Context) {
		response.OK(c, gin.H{"message": "pong"})
	}
}

// @Summary 签发令牌
// @Tags Public
// @Accept json
// @Produce json
// @Param payload body TokenRequest true "签发请求"
// @Success 200 {object} response.Body
// @Failure 400 {object} response.Body
// @Failure 500 {object} response.Body
// @Router /api/v1/token [post]
func (h *Handler) Token() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req TokenRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Fail(c, 400, response.CodeBadRequest, "bad request", err.Error())
			return
		}
		roles := req.Roles
		if len(roles) == 0 {
			if req.Name == "alice" {
				roles = []string{"role_admin"}
			} else {
				roles = []string{"role_user"}
			}
		}
		token, err := auth.Sign(h.cfg.Auth.JwtSecret, h.cfg.Auth.Issuer, h.cfg.Auth.Expiry, auth.Claims{Name: req.Name, UserID: req.UserID, Roles: roles, Dept: req.Dept})
		if err != nil {
			response.Fail(c, 500, response.CodeInternal, "sign error", nil)
			return
		}
		response.OK(c, gin.H{"token": token})
	}
}
