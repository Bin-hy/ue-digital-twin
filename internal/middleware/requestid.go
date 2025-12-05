package middleware

import (
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

func RequestID() gin.HandlerFunc {
    return func(c *gin.Context) {
        id := c.Request.Header.Get("X-Request-ID")
        if id == "" {
            id = uuid.New().String()
        }
        c.Writer.Header().Set("X-Request-ID", id)
        c.Set("request-id", id)
        c.Next()
    }
}
