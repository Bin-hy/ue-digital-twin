package middleware

import (
    "net"
    "sync"
    "time"

    "github.com/gin-gonic/gin"
    "golang.org/x/time/rate"
    "ue-digital-twin/internal/response"
)

type limiterEntry struct {
    l *rate.Limiter
    t time.Time
}

type Limiter struct {
    r float64
    b int
    m sync.Map
}

func NewLimiter(r float64, b int) *Limiter {
    return &Limiter{r: r, b: b}
}

func (l *Limiter) Middleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        ip := clientIP(c)
        v, ok := l.m.Load(ip)
        if !ok {
            le := &limiterEntry{l: rate.NewLimiter(rate.Limit(l.r), l.b), t: time.Now()}
            l.m.Store(ip, le)
            v = le
        }
        le := v.(*limiterEntry)
        le.t = time.Now()
        if !le.l.Allow() {
            response.Fail(c, 429, response.CodeTooManyRequests, "too many requests", nil)
            return
        }
        c.Next()
    }
}

func clientIP(c *gin.Context) string {
    ip := c.ClientIP()
    if ip == "" {
        host, _, err := net.SplitHostPort(c.Request.RemoteAddr)
        if err == nil {
            ip = host
        }
    }
    return ip
}
