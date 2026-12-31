package controller

import (
	"context"
	"encoding/json"

	"github.com/gofiber/fiber/v3"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/soladxy/oyasumi/internal/logger"
	"github.com/soladxy/oyasumi/internal/pkg/errs"
	"github.com/soladxy/oyasumi/internal/repository/model"
	"github.com/soladxy/oyasumi/internal/service"
)

type HealthController struct {
	svc service.HealthService
}

type pingResponse struct {
	Message string         `json:"message"`
	Data    *model.AppTest `json:"data"`
}

func NewHealthController(svc service.HealthService) *HealthController {
	return &HealthController{svc: svc}
}

func (h *HealthController) Register(r fiber.Router) {
	r.Get("/ping", h.Ping)
}

func (h *HealthController) RegisterMCP(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "ping",
		Description: "Check service health and database connectivity.",
		Annotations: &mcp.ToolAnnotations{
			ReadOnlyHint:   true,
			IdempotentHint: true,
		},
	}, h.PingMCP)
}

func (h *HealthController) Ping(c fiber.Ctx) error {
	resp, err := h.ping(c.Context())
	if err != nil {
		return err
	}
	return c.JSON(resp)
}

func (h *HealthController) PingMCP(ctx context.Context, _ *mcp.CallToolRequest, _ any) (*mcp.CallToolResult, any, error) {
	resp, err := h.ping(ctx)
	if err != nil {
		return nil, nil, err
	}
	data, err := json.Marshal(resp)
	if err != nil {
		return nil, nil, err
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(data)}},
	}, nil, nil
}

func (h *HealthController) ping(ctx context.Context) (*pingResponse, error) {
	record, err := h.svc.Ping(ctx)
	if err != nil {
		logger.WithContext(ctx).WithError(err).Error("query app_test failed")
		return nil, errs.InternalErr
	}
	return &pingResponse{
		Message: "pong",
		Data:    record,
	}, nil
}
