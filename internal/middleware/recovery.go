package middleware

import (
    "github.com/gin-gonic/gin"
    "go.uber.org/zap"
    "ue-digital-twin/internal/response"
)

func Recovery(logger *zap.Logger) gin.HandlerFunc {
    return func(c *gin.Context) {
        defer func() {
            if r := recover(); r != nil {
                logger.Error("panic", zap.Any("error", r))
                response.Fail(c, 500, response.CodeInternal, "internal error", nil)
            }
        }()
        c.Next()
    }
}
