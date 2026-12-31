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

func (h *HealthController) RegisterMCP(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "ping",
		Description: "Check service health and database connectivity.",
		Annotations: &mcp.ToolAnnotations{
			ReadOnlyHint:   true,
			IdempotentHint: true,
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
