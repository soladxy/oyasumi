package web

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/soladxy/oyasumi/internal/pkg/errs"
)

// EmptyRequest 用于无请求参数的接口。
type EmptyRequest struct{}

// WrapHTTP 把业务方法适配为 Fiber handler，统一封装响应。
func WrapHTTP[Req any, Resp any](fn func(context.Context, *Req) (Resp, error)) fiber.Handler {
	return func(c fiber.Ctx) error {
		req := new(Req)
		if err := c.Bind().All(req); err != nil {
			return errs.ParamErr.WithMsg(err.Error())
		}
		data, err := fn(c.Context(), req)
		if err != nil {
			return err
		}
		return Success(c, data)
	}
}

// RawResponse 用于不走统一封装的响应（Nominatim、瓦片等）。
type RawResponse struct {
	Status      int
	ContentType string
	Headers     map[string]string
	Body        []byte
}

func JSONResponse(status int, v any) (*RawResponse, error) {
	body, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return &RawResponse{
		Status:      status,
		ContentType: fiber.MIMEApplicationJSONCharsetUTF8,
		Body:        body,
	}, nil
}

// WrapHTTPRaw 把业务方法适配为 Fiber handler，按 RawResponse 直接写出状态码、响应头和响应体。
func WrapHTTPRaw[Req any](fn func(context.Context, *Req) (*RawResponse, error)) fiber.Handler {
	return func(c fiber.Ctx) error {
		req := new(Req)
		if err := c.Bind().All(req); err != nil {
			return errs.ParamErr.WithMsg(err.Error())
		}
		resp, err := fn(c.Context(), req)
		if err != nil {
			return err
		}
		for k, v := range resp.Headers {
			c.Set(k, v)
		}
		if resp.ContentType != "" {
			c.Set(fiber.HeaderContentType, resp.ContentType)
		}
		status := resp.Status
		if status == 0 {
			status = http.StatusOK
		}
		return c.Status(status).Send(resp.Body)
	}
}

// WrapMCP 把同一个业务方法适配为 MCP tool handler，直接返回 JSON 数据。
func WrapMCP[Req any, Resp any](fn func(context.Context, *Req) (Resp, error)) mcp.ToolHandlerFor[Req, any] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, input Req) (*mcp.CallToolResult, any, error) {
		data, err := fn(ctx, &input)
		if err != nil {
			return nil, nil, err
		}
		body, err := json.Marshal(data)
		if err != nil {
			return nil, nil, err
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: string(body)}},
		}, nil, nil
	}
}
