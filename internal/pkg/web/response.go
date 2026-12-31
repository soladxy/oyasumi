package web

import (
	"errors"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/soladxy/oyasumi/internal/pkg/errs"
)

// Body 是普通接口的统一响应结构。
type Body struct {
	St   int32  `json:"st"`
	Msg  string `json:"msg"`
	Data any    `json:"data,omitempty"`
}

// Success 输出成功响应。
func Success(c fiber.Ctx, data any) error {
	return c.Status(http.StatusOK).JSON(Body{St: 0, Msg: "success", Data: data})
}

// Error 输出错误响应。
func Error(c fiber.Ctx, err error) error {
	var appErr *errs.Error
	if !errors.As(err, &appErr) {
		appErr = errs.InternalErr
	}
	status := appErr.HTTPStatus
	if status == 0 {
		status = http.StatusInternalServerError
	}
	return c.Status(status).JSON(Body{St: appErr.Code, Msg: appErr.Msg})
}
