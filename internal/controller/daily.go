package controller

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/soladxy/oyasumi/internal/logger"
	"github.com/soladxy/oyasumi/internal/pkg/errs"
	"github.com/soladxy/oyasumi/internal/pkg/response"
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
	daily.Get("/poem", h.Poem)
	daily.Get("/quote", h.Quote)
}

func (h *DailyController) Poem(c fiber.Ctx) error {
	sentence, err := h.svc.JinrishiciSentence(c.Context())
	if err != nil {
		logger.WithContext(c.Context()).WithError(err).Error("fetch daily poem failed")
		return errs.InternalErr
	}
	if sentence == nil {
		return errs.InternalErr
	}
	resp, err := toDailyPoemResponse(sentence)
	if err != nil {
		logger.WithContext(c.Context()).WithError(err).Error("parse daily poem time failed")
		return errs.InternalErr
	}
	return response.Success(c, resp)
}

func (h *DailyController) Quote(c fiber.Ctx) error {
	quote, err := h.svc.ShanbayQuote(c.Context())
	if err != nil {
		logger.WithContext(c.Context()).WithError(err).Error("fetch daily quote failed")
		return errs.InternalErr
	}
	if quote == nil {
		return errs.InternalErr
	}
	return response.Success(c, toDailyQuoteResponse(quote))
}

func toDailyPoemResponse(sentence *service.JinrishiciSentence) (*dailyPoemResponse, error) {
	cacheAt, err := parseCacheAt(sentence.CacheAt)
	if err != nil {
		return nil, err
	}
	return &dailyPoemResponse{
		Content:     sentence.Content,
		Title:       sentence.Origin.Title,
		Dynasty:     sentence.Origin.Dynasty,
		Author:      sentence.Origin.Author,
		FullContent: sentence.Origin.Content,
		Translation: sentence.Origin.Translate,
		CacheAt:     cacheAt.Format(time.DateTime),
	}, nil
}

func toDailyQuoteResponse(quote *service.ShanbayQuote) *dailyQuoteResponse {
	shareImgURLs := make([]string, 0, 1)
	if len(quote.ShareImgURLs) > 0 {
		shareImgURLs = append(shareImgURLs, quote.ShareImgURLs[0])
	}
	return &dailyQuoteResponse{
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
