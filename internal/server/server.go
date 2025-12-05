package server

import (
    "net/http"

    "ue-digital-twin/internal/config"
)

func New(cfg *config.Config, h http.Handler) *http.Server {
    s := &http.Server{
        Addr:           cfg.Server.Addr,
        Handler:        h,
        ReadTimeout:    cfg.Server.ReadTimeout,
        WriteTimeout:   cfg.Server.WriteTimeout,
        MaxHeaderBytes: cfg.Server.MaxHeaderBytes,
    }
    return s
}
