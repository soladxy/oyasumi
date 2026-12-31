package middleware

import (
	"crypto/sha256"
	"crypto/subtle"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/keyauth"
)

// BearerAuth 校验 Authorization: Bearer <token>。
//
// 基于 Fiber 内置 keyauth 中间件实现，默认从 Bearer 请求头提取 Token，
// 失败返回 401 和符合 RFC 6750 的 WWW-Authenticate 响应头；
// Token 比较使用 SHA-256 定长摘要的常量时间比较，避免时序泄露。
func BearerAuth(token string) fiber.Handler {
	expected := sha256.Sum256([]byte(token))
	return keyauth.New(keyauth.Config{
		Realm: "mcp",
		Validator: func(_ fiber.Ctx, key string) (bool, error) {
			actual := sha256.Sum256([]byte(key))
			return subtle.ConstantTimeCompare(expected[:], actual[:]) == 1, nil
		},
	})
}
