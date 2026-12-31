package controller

import (
	"github.com/gofiber/fiber/v3"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// HTTPController 在全局 /api 分组下注册 HTTP 路由。
type HTTPController interface {
	Register(r fiber.Router)
}

// MCPController 向 MCP Server 注册 tools。
type MCPController interface {
	RegisterMCP(server *mcp.Server)
}
