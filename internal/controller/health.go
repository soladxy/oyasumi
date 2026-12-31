package controller

import (
	"context"

	"github.com/gofiber/fiber/v3"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/soladxy/oyasumi/internal/pkg/errs"
	"github.com/soladxy/oyasumi/internal/pkg/logger"
	"github.com/soladxy/oyasumi/internal/pkg/web"
	"github.com/soladxy/oyasumi/internal/repository/model"
	"github.com/soladxy/oyasumi/internal/service"
)

type HealthController struct {
	svc service.HealthService
}

type PingResponse struct {
	Message string         `json:"message"`
	Data    *model.AppTest `json:"data"`
}

func NewHealthController(svc service.HealthService) *HealthController {
	return &HealthController{svc: svc}
}

func (h *HealthController) Register(r fiber.Router) {
	r.Get("/ping", web.WrapHTTP(h.Ping))
}

// RegisterMCP 注册健康检查工具；显式提供 OutputSchema 是为了使用规范化后的
// anyOf 可空写法，避免 SDK 默认推断出的 type 数组。
func (h *HealthController) RegisterMCP(server *mcp.Server) {
	closedWorld := false
	mcp.AddTool(server, &mcp.Tool{
		Name:         "ping",
		Title:        "服务健康检查",
		Description:  "检查服务健康状态和数据库连接。",
		OutputSchema: web.OutputSchema[PingResponse](),
		Annotations: &mcp.ToolAnnotations{
			Title:          "服务健康检查",
			ReadOnlyHint:   true,
			IdempotentHint: true,
			OpenWorldHint:  &closedWorld,
		},
	}, web.WrapMCP(h.Ping))
}

func (h *HealthController) Ping(ctx context.Context, _ *web.EmptyRequest) (*PingResponse, error) {
	record, err := h.svc.Ping(ctx)
	if err != nil {
		logger.WithContext(ctx).WithError(err).Error("query app_test failed")
		return nil, errs.InternalErr
	}
	return &PingResponse{
		Message: "pong",
		Data:    record,
	}, nil
}
