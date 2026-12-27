package server

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/soladxy/oyasumi/internal/config"
	"github.com/soladxy/oyasumi/internal/logger"
	"github.com/soladxy/oyasumi/internal/middleware"
	"github.com/soladxy/oyasumi/internal/pkg/errs"
	"github.com/soladxy/oyasumi/internal/pkg/response"
)

func New(_ config.HTTPConfig) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:             "oyasumi",
		PassLocalsToContext: true,
		ErrorHandler:        errorHandler(),
	})

	app.Use(requestid.New())
	app.Use(middleware.Logger())
	app.Use(middleware.Recover())
	return app
}

func errorHandler() fiber.ErrorHandler {
	return func(c fiber.Ctx, err error) error {
		if appErr, ok := errors.AsType[*errs.Error](err); ok {
			return response.Error(c, appErr)
		}
		// 未注册路由等 Fiber 内置错误保留原状态码
		if fiberErr, ok := errors.AsType[*fiber.Error](err); ok {
			return c.Status(fiberErr.Code).JSON(response.Body{
				St:  int32(fiberErr.Code),
				Msg: fiberErr.Message,
			})
		}
		logger.WithContext(c).WithError(err).Error("unhandled error")
		return response.Error(c, errs.InternalErr)
	}
}
