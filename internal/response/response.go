package response

import (
    "net/http"

    "github.com/gin-gonic/gin"
)

const (
    CodeOK              = 0
    CodeBadRequest      = 40000
    CodeUnauthorized    = 40100
    CodeForbidden       = 40300
    CodeTooManyRequests = 42900
    CodeInternal        = 50000
    CodeTimeout         = 50400
)

type Body struct {
    Code   int         `json:"code"`
    Msg    string      `json:"msg"`
    Data   interface{} `json:"data,omitempty"`
    Detail interface{} `json:"detail,omitempty"`
}

func OK(c *gin.Context, data interface{}) {
    c.JSON(http.StatusOK, Body{Code: CodeOK, Msg: "ok", Data: data})
}

func Created(c *gin.Context, data interface{}) {
    c.JSON(http.StatusCreated, Body{Code: CodeOK, Msg: "ok", Data: data})
}

func NoContent(c *gin.Context) {
    c.JSON(http.StatusNoContent, Body{Code: CodeOK, Msg: "ok"})
}

func Fail(c *gin.Context, status int, code int, msg string, detail interface{}) {
    c.AbortWithStatusJSON(status, Body{Code: code, Msg: msg, Detail: detail})
}
