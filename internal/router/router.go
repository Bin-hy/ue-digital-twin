package router

import (
	docs "ue-digital-twin/docs"
	"ue-digital-twin/internal/config"
	"ue-digital-twin/internal/handler"
	"ue-digital-twin/internal/middleware"
	"ue-digital-twin/internal/ws"

	"github.com/casbin/casbin/v2"
	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
)

func New(cfg *config.Config, logger *zap.Logger, e *casbin.Enforcer, h *handler.Handler, hub *ws.Hub) *gin.Engine {
	if cfg.App.Env == "prod" {
		gin.SetMode(gin.ReleaseMode)
	}
	docs.SwaggerInfo.Title = "UE Digital Twin API"
	docs.SwaggerInfo.Description = "企业级、高并发 Gin 脚手架 API"
	docs.SwaggerInfo.Version = "v1"
	docs.SwaggerInfo.BasePath = "/"
	if cfg.TLS.Enabled {
		docs.SwaggerInfo.Schemes = []string{"https"}
	} else {
		docs.SwaggerInfo.Schemes = []string{"http"}
	}
	r := gin.New()
	r.Use(middleware.RequestID())
	r.Use(middleware.Recovery(logger))
	r.Use(middleware.AccessLog(logger))
	if len(cfg.CORS.AllowOrigins) > 0 {
		r.Use(middleware.CORS(&cfg.CORS))
	}
	if cfg.RateLimit.Enabled {
		r.Use(middleware.NewLimiter(cfg.RateLimit.Rps, cfg.RateLimit.Burst).Middleware())
	}
	if cfg.Timeout.Enabled {
		r.Use(middleware.Timeout(cfg.Timeout.Duration))
	}
	if cfg.Pprof.Enabled {
		pprof.Register(r)
	}
	if cfg.Metrics.Enabled {
		r.GET("/metrics", gin.WrapH(promhttp.Handler()))
	}
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	MountSystem(r, h)
	api := r.Group("/api")
	v1 := api.Group("/v1")
	MountPublic(v1, h, hub)
	MountSecure(v1, h, cfg, e)
	return r
}
