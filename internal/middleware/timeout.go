package middleware

import (
    "context"
    "time"

    "github.com/gin-gonic/gin"
    "ue-digital-twin/internal/response"
)

func Timeout(d time.Duration) gin.HandlerFunc {
    return func(c *gin.Context) {
        ctx, cancel := context.WithTimeout(c.Request.Context(), d)
        defer cancel()
        done := make(chan struct{})
        cp := c.Copy()
        go func() {
            cp.Request = cp.Request.WithContext(ctx)
            c.Next()
            close(done)
        }()
        select {
        case <-done:
            return
        case <-ctx.Done():
            response.Fail(c, 504, response.CodeTimeout, "timeout", nil)
            return
        }
    }
}
