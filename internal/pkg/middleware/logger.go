package middleware

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/sirupsen/logrus"
	"github.com/soladxy/oyasumi/internal/pkg/logger"
)

// Logger 记录访问日志，request_id 由全局 logger 自动带上。
func Logger() fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()

		nextErr := c.Next()
		// 在记录访问日志前完成错误到响应的转换，保证 status 准确。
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
		entry := logger.WithContext(c).WithFields(fields)
		if nextErr != nil {
			entry.WithError(nextErr).Error("request failed")
		} else {
			entry.Info("request")
		}
		return nil
	}
}
