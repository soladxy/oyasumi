package middleware

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/sirupsen/logrus"
	"github.com/soladxy/oyasumi/internal/pkg/logger"
)

// maxBodyLogBytes 限制 access 日志中单个请求体/响应体记录的最大字节数。
const maxBodyLogBytes = 4 * 1024

// Logger 记录访问日志（含请求/响应的可读内容），request_id 由全局 logger 自动带上。
func Logger() fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()

		nextErr := c.Next()
		// 在记录访问日志前完成错误到响应的转换，保证 status 和响应体准确。
		if nextErr != nil {
			_ = c.App().Config().ErrorHandler(c, nextErr)
		}

		fields := logrus.Fields{
			"method":     c.Method(),
			"path":       c.Path(),
			"status":     c.Response().StatusCode(),
			"latency_ms": float64(time.Since(start).Microseconds()) / 1000,
			"ip":         c.IP(),
		}
		if query := logger.QueryForLog(string(c.Request().URI().QueryString())); query != "" {
			fields["query"] = query
		}
		if body, ok := logger.BodyForLog(c.Get(fiber.HeaderContentType), c.Body(), maxBodyLogBytes); ok {
			fields["req_body"] = body
		}
		if body, ok := logger.BodyForLog(c.GetRespHeader(fiber.HeaderContentType), c.Response().Body(), maxBodyLogBytes); ok {
			fields["resp_body"] = body
		}

		entry := logger.WithContext(c).WithFields(fields)
		if nextErr != nil {
			entry.WithError(nextErr).Error("request failed")
		} else {
			entry.Info("request")
		}
		return nil
	}
}
