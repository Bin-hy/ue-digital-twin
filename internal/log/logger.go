package log

import (
    "os"
    "path/filepath"

    "ue-digital-twin/internal/config"

    "go.uber.org/zap"
    "go.uber.org/zap/zapcore"
    "gopkg.in/natefinch/lumberjack.v2"
)

func New(cfg *config.Config) *zap.Logger {
	var level zapcore.Level
	_ = level.UnmarshalText([]byte(cfg.Log.Level))
	encCfg := zap.NewProductionEncoderConfig()
	encCfg.EncodeTime = zapcore.ISO8601TimeEncoder
    // Build cores: file and console
    var cores []zapcore.Core
    // Console core
    consoleEnc := zapcore.NewConsoleEncoder(encCfg)
    cores = append(cores, zapcore.NewCore(consoleEnc, zapcore.AddSync(os.Stdout), level))
    // File core if configured
    if cfg.Log.File != "" {
        _ = os.MkdirAll(filepath.Dir(cfg.Log.File), 0755)
        var fileEnc zapcore.Encoder
        if cfg.Log.Encoding == "json" {
            fileEnc = zapcore.NewJSONEncoder(encCfg)
        } else {
            fileEnc = zapcore.NewConsoleEncoder(encCfg)
        }
        fileWS := zapcore.AddSync(&lumberjack.Logger{
            Filename:   cfg.Log.File,
            MaxSize:    cfg.Log.MaxSize,
            MaxBackups: cfg.Log.MaxBackups,
            MaxAge:     cfg.Log.MaxAge,
            Compress:   cfg.Log.Compress,
        })
        cores = append(cores, zapcore.NewCore(fileEnc, fileWS, level))
    }
    core := zapcore.NewTee(cores...)
    logger := zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1))
    return logger
}
