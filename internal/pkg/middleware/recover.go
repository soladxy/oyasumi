package middleware

import (
	"fmt"
	"runtime/debug"

	"github.com/gofiber/fiber/v3"
	"github.com/soladxy/oyasumi/internal/pkg/logger"
)

// Recover 捕获 panic，记录堆栈并把错误交给全局 ErrorHandler。
func Recover() fiber.Handler {
	return func(c fiber.Ctx) (err error) {
		defer func() {
			if r := recover(); r != nil {
				logger.WithContext(c).WithField("stack", string(debug.Stack())).Errorf("panic: %v", r)
				err = fmt.Errorf("panic: %v", r)
			}
		}()
		return c.Next()
	}
}
