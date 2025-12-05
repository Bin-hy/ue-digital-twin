package db

import (
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
    "ue-digital-twin/internal/config"
)

func New(cfg *config.Config) (*gorm.DB, error) {
    var dial gorm.Dialector
    dial = postgres.Open(cfg.Database.Dsn)
    g, err := gorm.Open(dial, &gorm.Config{Logger: logger.Default.LogMode(logger.Warn)})
    if err != nil {
        return nil, err
    }
    sqlDB, err := g.DB()
    if err != nil {
        return nil, err
    }
    sqlDB.SetMaxOpenConns(cfg.Database.MaxOpen)
    sqlDB.SetMaxIdleConns(cfg.Database.MaxIdle)
    sqlDB.SetConnMaxLifetime(cfg.Database.ConnMaxLifetime)
    return g, nil
}
