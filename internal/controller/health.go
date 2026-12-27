package controller

import (
	"github.com/gofiber/fiber/v3"
	"github.com/soladxy/oyasumi/internal/logger"
	"github.com/soladxy/oyasumi/internal/pkg/errs"
	"github.com/soladxy/oyasumi/internal/service"
)

type HealthController struct {
	svc service.HealthService
}

func NewHealthController(svc service.HealthService) *HealthController {
	return &HealthController{svc: svc}
}

func (h *HealthController) Register(r fiber.Router) {
	r.Get("/ping", h.Ping)
}

func (h *HealthController) Ping(c fiber.Ctx) error {
	ctx := c.Context()
	record, err := h.svc.Ping(ctx)
	if err != nil {
		logger.WithContext(ctx).WithError(err).Error("query app_test failed")
		return errs.InternalErr
	}
	return c.JSON(fiber.Map{
		"message": "pong",
		"data":    record,
	})
}
