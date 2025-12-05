package middleware

import (
    "time"

    "github.com/gin-gonic/gin"
    "go.uber.org/zap"
)

func AccessLog(logger *zap.Logger) gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        c.Next()
        d := time.Since(start)
        rid, _ := c.Get("request-id")
        logger.Info("access",
            zap.String("method", c.Request.Method),
            zap.String("path", c.Request.URL.Path),
            zap.Int("status", c.Writer.Status()),
            zap.Duration("latency", d),
            zap.String("client_ip", c.ClientIP()),
            zap.String("ua", c.Request.UserAgent()),
            zap.Any("request_id", rid),
        )
    }
}
