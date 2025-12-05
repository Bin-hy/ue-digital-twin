package handler

import (
	"ue-digital-twin/internal/response"

	"github.com/gin-gonic/gin"
)

// @Summary 查看个人信息
// @Tags Secure
// @Security BearerAuth
// @Success 200 {object} response.Body
// @Failure 401 {object} response.Body
// @Router /api/v1/secure/profile [get]
func (h *Handler) Profile() gin.HandlerFunc {
	return func(c *gin.Context) {
		v, _ := c.Get("subject")
		response.OK(c, gin.H{"subject": v})
	}
}

// @Summary 查看报表
// @Tags Secure
// @Security BearerAuth
// @Success 200 {object} response.Body
// @Failure 401 {object} response.Body
// @Router /api/v1/secure/report [get]
func (h *Handler) Report() gin.HandlerFunc {
	return func(c *gin.Context) {
		response.OK(c, gin.H{"report": "ok"})
	}
}

// @Summary 更新条目
// @Tags Secure
// @Security BearerAuth
// @Param id path string true "条目ID"
// @Success 200 {object} response.Body
// @Failure 401 {object} response.Body
// @Router /api/v1/secure/items/{id} [put]
func (h *Handler) PutItem() gin.HandlerFunc {
	return func(c *gin.Context) {
		response.OK(c, gin.H{"id": c.Param("id")})
	}
}
