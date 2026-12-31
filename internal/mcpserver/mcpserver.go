package mcpserver

import (
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/soladxy/oyasumi/internal/controller"
)

// NewHandler 创建 MCP Streamable HTTP handler，并注册所有实现了 MCPController 的 controller。
func NewHandler(controllers ...controller.MCPController) http.Handler {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "oyasumi",
		Version: "1.0.0",
	}, nil)
	for _, c := range controllers {
		if c != nil {
			c.RegisterMCP(server)
		}
	}

	return mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return server
	}, &mcp.StreamableHTTPOptions{
		Stateless:    true,
		JSONResponse: true,
	})
}
