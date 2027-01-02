package bootstrap

import (
	"context"
	"errors"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/soladxy/oyasumi/internal/config"
	"github.com/soladxy/oyasumi/internal/controller"
	"github.com/soladxy/oyasumi/internal/pkg/logger"
	"github.com/soladxy/oyasumi/internal/pkg/mcpserver"
	"github.com/soladxy/oyasumi/internal/pkg/middleware"
	"github.com/soladxy/oyasumi/internal/pkg/server"
)

// App 负责路由注册和 HTTP 服务。
type App struct {
	cfg             *config.Config
	http            *fiber.App
	httpControllers []controller.HTTPController
	mcpControllers  []controller.MCPController
}

func New(cfg *config.Config) *App {
	return &App{
		cfg:  cfg,
		http: server.New(),
	}
}

// Use 在注册路由前挂载全局中间件。
func (a *App) Use(middlewares ...fiber.Handler) {
	for _, h := range middlewares {
		a.http.Use(h)
	}
}

// Register 根据 controller 实现的接口自动注册：HTTPController 挂到 /api，MCPController 挂到 /mcp。
func (a *App) Register(controllers ...any) {
	for _, c := range controllers {
		if h, ok := c.(controller.HTTPController); ok {
			a.httpControllers = append(a.httpControllers, h)
		}
		if m, ok := c.(controller.MCPController); ok {
			a.mcpControllers = append(a.mcpControllers, m)
		}
	}
}

func (a *App) registerRoutes() {
	api := a.http.Group("/api")
	for _, c := range a.httpControllers {
		c.Register(api)
	}
	registers := make([]func(*mcp.Server), 0, len(a.mcpControllers))
	for _, c := range a.mcpControllers {
		registers = append(registers, c.RegisterMCP)
	}
	a.http.All("/mcp", middleware.BearerAuth(a.cfg.MCP.Token), adaptor.HTTPHandler(mcpserver.NewHandler(registers...)))
}

// Run 绑定路由并监听 HTTP，ctx 取消时优雅退出。
func (a *App) Run(ctx context.Context) error {
	a.registerRoutes()

	logger.WithContext(ctx).Infof("http server listening on %s", a.cfg.HTTP.Addr)
	err := a.http.Listen(a.cfg.HTTP.Addr, fiber.ListenConfig{
		GracefulContext: ctx,
		ShutdownTimeout: 10 * time.Second,
		//DisableStartupMessage: true,
	})
	if err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}
