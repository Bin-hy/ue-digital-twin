package handler

import (
    "go.uber.org/zap"
    "ue-digital-twin/internal/config"
)

type Handler struct {
    cfg    *config.Config
    logger *zap.Logger
}

func New(cfg *config.Config, logger *zap.Logger) *Handler {
    return &Handler{cfg: cfg, logger: logger}
}
