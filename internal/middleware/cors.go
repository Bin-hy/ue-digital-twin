package middleware

import (
    "github.com/gin-contrib/cors"
    "github.com/gin-gonic/gin"
    "ue-digital-twin/internal/config"
)

func CORS(c *config.CORS) gin.HandlerFunc {
    cfg := cors.Config{
        AllowOrigins:     c.AllowOrigins,
        AllowMethods:     c.AllowMethods,
        AllowHeaders:     c.AllowHeaders,
        AllowCredentials: c.AllowCredentials,
    }
    return cors.New(cfg)
}
