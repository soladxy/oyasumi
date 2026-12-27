package controller

import "github.com/gofiber/fiber/v3"

// Controller 在启动时创建一次，由 bootstrap 统一调用 Register 绑定路由。
type Controller interface {
	Register(r fiber.Router)
}
