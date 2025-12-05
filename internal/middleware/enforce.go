package middleware

import (
    "github.com/casbin/casbin/v2"
    "github.com/gin-gonic/gin"
    "ue-digital-twin/internal/response"
)

func Enforce(e *casbin.Enforcer) gin.HandlerFunc {
    return func(c *gin.Context) {
        v, ok := c.Get("subject")
        if !ok {
            response.Fail(c, 401, response.CodeUnauthorized, "unauthorized", nil)
            return
        }
        s := v.(Subject)
        obj := c.FullPath()
        act := c.Request.Method
        pass, _ := e.Enforce(s, obj, act)
        if !pass {
            response.Fail(c, 403, response.CodeForbidden, "forbidden", nil)
            return
        }
        c.Next()
    }
}
