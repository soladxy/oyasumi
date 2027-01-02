package controller

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/soladxy/oyasumi/internal/pkg/date"
	"github.com/soladxy/oyasumi/internal/pkg/errs"
	"github.com/soladxy/oyasumi/internal/pkg/logger"
	"github.com/soladxy/oyasumi/internal/pkg/web"
	"github.com/soladxy/oyasumi/internal/service"
)

const (
	defaultStatsLimit = 50
	maxStatsLimit     = 500
)

type StatsController struct {
	svc service.RequestLogService
}

func NewStatsController(svc service.RequestLogService) *StatsController {
	return &StatsController{svc: svc}
}

func (h *StatsController) Register(r fiber.Router) {
	// HTTP 接口暂时关闭，后续再放开；当前通过 MCP tools 暴露。
	// g := r.Group("/stats")
	// g.Get("/urls", web.WrapHTTP(h.URLs))
	// g.Get("/visitors", web.WrapHTTP(h.Visitors))
}

func (h *StatsController) RegisterMCP(server *mcp.Server) {
	closedWorld := false
	mcp.AddTool(server, &mcp.Tool{
		Name:         "stats_urls",
		Title:        "URL 请求统计",
		Description:  "按请求路径统计请求次数和独立访客数，可按 YYYYMMDD 日期范围过滤。",
		OutputSchema: web.OutputSchema[[]URLStatItem](),
		Annotations: &mcp.ToolAnnotations{
			Title:          "URL 请求统计",
			ReadOnlyHint:   true,
			IdempotentHint: true,
			OpenWorldHint:  &closedWorld,
		},
	}, web.WrapMCP(h.URLs))
	mcp.AddTool(server, &mcp.Tool{
		Name:         "stats_visitors",
		Title:        "访问者统计",
		Description:  "按访问者 IP 统计请求次数和最后访问时间，可按路径及 YYYYMMDD 日期范围过滤。",
		OutputSchema: web.OutputSchema[[]VisitorStatItem](),
		Annotations: &mcp.ToolAnnotations{
			Title:          "访问者统计",
			ReadOnlyHint:   true,
			IdempotentHint: true,
			OpenWorldHint:  &closedWorld,
		},
	}, web.WrapMCP(h.Visitors))
}

func (h *StatsController) URLs(ctx context.Context, req *URLStatsRequest) ([]URLStatItem, error) {
	start, end, err := parseStatsWindow(req.Start, req.End)
	if err != nil {
		return nil, err
	}
	limit, err := parseStatsLimit(req.Limit)
	if err != nil {
		return nil, err
	}
	stats, err := h.svc.URLStats(ctx, service.RequestLogQuery{
		Start: start,
		End:   end,
		Limit: limit,
	})
	if err != nil {
		logger.WithContext(ctx).WithError(err).Error("query url stats failed")
		return nil, errs.InternalErr
	}
	items := make([]URLStatItem, 0, len(stats))
	for _, stat := range stats {
		items = append(items, URLStatItem{
			Path:      stat.Path,
			Requests:  stat.Requests,
			UniqueIPs: stat.UniqueIPs,
		})
	}
	return items, nil
}

func (h *StatsController) Visitors(ctx context.Context, req *VisitorStatsRequest) ([]VisitorStatItem, error) {
	start, end, err := parseStatsWindow(req.Start, req.End)
	if err != nil {
		return nil, err
	}
	limit, err := parseStatsLimit(req.Limit)
	if err != nil {
		return nil, err
	}
	stats, err := h.svc.VisitorStats(ctx, service.VisitorLogQuery{
		Path:  strings.TrimSpace(req.Path),
		Start: start,
		End:   end,
		Limit: limit,
	})
	if err != nil {
		logger.WithContext(ctx).WithError(err).Error("query visitor stats failed")
		return nil, errs.InternalErr
	}
	items := make([]VisitorStatItem, 0, len(stats))
	for _, stat := range stats {
		items = append(items, VisitorStatItem{
			IP:       stat.IP,
			Requests: stat.Requests,
			LastSeen: stat.LastSeen.Format(time.DateTime),
		})
	}
	return items, nil
}

func parseStatsWindow(startRaw, endRaw string) (string, string, error) {
	start, err := parseStatsDate(startRaw)
	if err != nil {
		return "", "", errs.ParamErr.WithMsg(fmt.Sprintf("invalid start: %v", err))
	}
	end, err := parseStatsDate(endRaw)
	if err != nil {
		return "", "", errs.ParamErr.WithMsg(fmt.Sprintf("invalid end: %v", err))
	}
	if start != "" && end != "" && start > end {
		return "", "", errs.ParamErr.WithMsg("start must not be after end")
	}
	return start, end, nil
}

func parseStatsDate(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	if _, err := time.ParseInLocation(date.Layout, raw, time.Local); err != nil {
		return "", fmt.Errorf("expected format %s", date.Layout)
	}
	return raw, nil
}

func parseStatsLimit(raw string) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return defaultStatsLimit, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 0, errs.ParamErr.WithMsg("limit must be a positive integer")
	}
	return min(n, maxStatsLimit), nil
}
