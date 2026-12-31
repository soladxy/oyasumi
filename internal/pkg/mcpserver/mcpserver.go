package mcpserver

import (
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// NewHandler 创建 MCP Streamable HTTP handler，并执行所有注册回调。
func NewHandler(registers ...func(*mcp.Server)) http.Handler {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "oyasumi",
		Version: "1.0.0",
	}, nil)
	for _, register := range registers {
		if register != nil {
			register(server)
		}
	}

	return mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return server
	}, &mcp.StreamableHTTPOptions{
		Stateless:    true,
		JSONResponse: true,
	})
}
