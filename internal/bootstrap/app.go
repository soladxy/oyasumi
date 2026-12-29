package bootstrap

import (
	"context"
	"errors"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/soladxy/oyasumi/internal/config"
	"github.com/soladxy/oyasumi/internal/controller"
	"github.com/soladxy/oyasumi/internal/logger"
	"github.com/soladxy/oyasumi/internal/server"
)

// App 负责路由注册和 HTTP 服务。
type App struct {
	cfg         config.HTTPConfig
	http        *fiber.App
	controllers []controller.Controller
}

func New(cfg config.HTTPConfig) *App {
	return &App{
		cfg:  cfg,
		http: server.New(cfg),
	}
}

func (a *App) Register(controllers ...controller.Controller) {
	a.controllers = append(a.controllers, controllers...)
}

// Run 绑定路由并监听 HTTP，ctx 取消时优雅退出。
func (a *App) Run(ctx context.Context) error {
	api := a.http.Group("/api")
	for _, c := range a.controllers {
		c.Register(api)
	}

	logger.WithContext(ctx).Infof("http server listening on %s", a.cfg.Addr)
	err := a.http.Listen(a.cfg.Addr, fiber.ListenConfig{
		GracefulContext:       ctx,
		ShutdownTimeout:       10 * time.Second,
		DisableStartupMessage: true,
	})
	if err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}
