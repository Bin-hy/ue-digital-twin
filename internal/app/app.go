package app

import (
	"context"
	"net/http"
	"time"

	"ue-digital-twin/internal/config"
	"ue-digital-twin/internal/db"
	"ue-digital-twin/internal/handler"
	"ue-digital-twin/internal/log"
	"ue-digital-twin/internal/router"
	"ue-digital-twin/internal/security"
	"ue-digital-twin/internal/server"
	"ue-digital-twin/internal/ws"

	"github.com/casbin/casbin/v2"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

func Run() {
	fx.New(
		fx.Provide(
			config.Load,
			log.New,
			db.New,
			handler.New,
			fx.Annotate(
				router.New,
				fx.As(new(http.Handler)),
			),
			server.New,
			func() string { return "configs/casbin_model.conf" },
			security.New,
			ws.New,
		),
		fx.Invoke(func(e *casbin.Enforcer) {}),
		fx.Invoke(ws.Start),
		fx.Invoke(func(lc fx.Lifecycle, srv *http.Server, logger *zap.Logger, e *casbin.Enforcer, cfg *config.Config) {
			lc.Append(fx.Hook{
				OnStart: func(ctx context.Context) error {
					_ = security.Seed(e)
					go func() {
						if cfg.TLS.Enabled && cfg.TLS.CertFile != "" && cfg.TLS.KeyFile != "" {
							logger.Info("server starting", zap.String("scheme", "https"), zap.String("addr", srv.Addr))
							_ = srv.ListenAndServeTLS(cfg.TLS.CertFile, cfg.TLS.KeyFile)
						} else {
							logger.Info("server starting", zap.String("scheme", "http"), zap.String("addr", srv.Addr))
							_ = srv.ListenAndServe()
						}
					}()
					return nil
				},
				OnStop: func(ctx context.Context) error {
					c, cancel := context.WithTimeout(ctx, 5*time.Second)
					defer cancel()
					return srv.Shutdown(c)
				},
			})
		}),
	).Run()
}
