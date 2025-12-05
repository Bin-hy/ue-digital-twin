package middleware

import (
    "strings"

    "github.com/gin-gonic/gin"
    "ue-digital-twin/internal/auth"
    "ue-digital-twin/internal/config"
    "ue-digital-twin/internal/response"
)

type Subject struct {
    Name    string
    UserID  string
    Roles   []string
    Dept    string
    Attrs   map[string]string
    IsAdmin bool
}

func Auth(cfg *config.Config) gin.HandlerFunc {
    return func(c *gin.Context) {
        h := c.GetHeader("Authorization")
        if h == "" || !strings.HasPrefix(h, "Bearer ") {
            response.Fail(c, 401, response.CodeUnauthorized, "unauthorized", nil)
            return
        }
        tok := strings.TrimPrefix(h, "Bearer ")
        cl, err := auth.Parse(cfg.Auth.JwtSecret, tok)
        if err != nil {
            response.Fail(c, 401, response.CodeUnauthorized, "invalid token", nil)
            return
        }
        s := Subject{Name: cl.Name, UserID: cl.UserID, Roles: cl.Roles, Dept: cl.Dept, Attrs: cl.Attrs}
        for _, r := range s.Roles {
            if r == "role_admin" {
                s.IsAdmin = true
                break
            }
        }
        c.Set("subject", s)
        c.Next()
    }
}
