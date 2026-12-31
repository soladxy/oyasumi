package controller

import (
	"context"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/soladxy/oyasumi/internal/pkg/errs"
	"github.com/soladxy/oyasumi/internal/pkg/logger"
	"github.com/soladxy/oyasumi/internal/pkg/web"
	"github.com/soladxy/oyasumi/internal/service"
)

type DailyController struct {
	svc service.ToolsService
}

func NewDailyController(svc service.ToolsService) *DailyController {
	return &DailyController{svc: svc}
}

func (h *DailyController) Register(r fiber.Router) {
	daily := r.Group("/daily")
	daily.Get("/poem", web.WrapHTTP(h.Poem))
	daily.Get("/quote", web.WrapHTTP(h.Quote))
}

func (h *DailyController) RegisterMCP(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "daily_poem",
		Description: "Get the daily poem with title, dynasty, author, full text and translation.",
		Annotations: &mcp.ToolAnnotations{
			ReadOnlyHint:   true,
			IdempotentHint: true,
		},
	}, web.WrapMCP(h.Poem))
	mcp.AddTool(server, &mcp.Tool{
		Name:        "daily_quote",
		Description: "Get the daily English quote with author, translation and share image.",
		Annotations: &mcp.ToolAnnotations{
			ReadOnlyHint:   true,
			IdempotentHint: true,
		},
	}, web.WrapMCP(h.Quote))
}

func (h *DailyController) Poem(ctx context.Context, _ *web.EmptyRequest) (*DailyPoemResponse, error) {
	sentence, err := h.svc.JinrishiciSentence(ctx)
	if err != nil {
		logger.WithContext(ctx).WithError(err).Error("fetch daily poem failed")
		return nil, errs.InternalErr
	}
	if sentence == nil {
		return nil, errs.InternalErr
	}
	resp, err := toDailyPoemResponse(sentence)
	if err != nil {
		logger.WithContext(ctx).WithError(err).Error("parse daily poem time failed")
		return nil, errs.InternalErr
	}
	return resp, nil
}

func (h *DailyController) Quote(ctx context.Context, _ *web.EmptyRequest) (*DailyQuoteResponse, error) {
	quote, err := h.svc.ShanbayQuote(ctx)
	if err != nil {
		logger.WithContext(ctx).WithError(err).Error("fetch daily quote failed")
		return nil, errs.InternalErr
	}
	if quote == nil {
		return nil, errs.InternalErr
	}
	return toDailyQuoteResponse(quote), nil
}

func toDailyPoemResponse(sentence *service.JinrishiciSentence) (*DailyPoemResponse, error) {
	cacheAt, err := parseCacheAt(sentence.CacheAt)
	if err != nil {
		return nil, err
	}
	return &DailyPoemResponse{
		Content:     sentence.Content,
		Title:       sentence.Origin.Title,
		Dynasty:     sentence.Origin.Dynasty,
		Author:      sentence.Origin.Author,
		FullContent: sentence.Origin.Content,
		Translation: sentence.Origin.Translate,
		CacheAt:     cacheAt.Format(time.DateTime),
	}, nil
}

func toDailyQuoteResponse(quote *service.ShanbayQuote) *DailyQuoteResponse {
	shareImgURLs := make([]string, 0, 1)
	if len(quote.ShareImgURLs) > 0 {
		shareImgURLs = append(shareImgURLs, quote.ShareImgURLs[0])
	}
	return &DailyQuoteResponse{
		Content:      quote.Content,
		Author:       quote.Author,
		AssignDate:   quote.AssignDate,
		Translation:  quote.Translation,
		ShareImgURLs: shareImgURLs,
	}
}

func parseCacheAt(value string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339Nano, value); err == nil {
		return t, nil
	}
	t, err := time.ParseInLocation("2006-01-02T15:04:05", value, time.Local)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse cacheAt %q: %w", value, err)
	}
	return t, nil
}
