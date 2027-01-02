package middleware

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/soladxy/oyasumi/internal/pkg/logger"
	"github.com/soladxy/oyasumi/internal/service"
)

const requestRecordTimeout = 2 * time.Second

// RequestRecorder 按 (path, 访问者 IP) 异步累计请求次数，不阻塞请求响应。
func RequestRecorder(svc service.RequestLogService) fiber.Handler {
	return func(c fiber.Ctx) error {
		defer func() {
			ctx := context.WithoutCancel(c.Context())
			input := service.RequestLogInput{
				Path: requestPath(c),
				IP:   c.IP(),
			}
			go recordRequest(ctx, svc, input)
		}()
		return c.Next()
	}
}

func recordRequest(ctx context.Context, svc service.RequestLogService, input service.RequestLogInput) {
	ctx, cancel := context.WithTimeout(ctx, requestRecordTimeout)
	defer cancel()
	if err := svc.Record(ctx, input); err != nil {
		logger.WithContext(ctx).
			WithError(err).
			WithField("path", input.Path).
			WithField("ip", input.IP).
			Error("record request failed")
	}
}

// requestPath 优先使用匹配路由的模板路径，避免路径参数产生不同统计项；
// 未匹配到路由时回退到实际请求路径（不包含 query 参数）。
func requestPath(c fiber.Ctx) string {
	if route := c.Endpoint(); route != nil && route.Path != "" {
		return route.Path
	}
	return c.Path()
}
