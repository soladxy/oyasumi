package mcpserver_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/soladxy/oyasumi/internal/controller"
	"github.com/soladxy/oyasumi/internal/pkg/mcpserver"
	"github.com/soladxy/oyasumi/internal/repository/model"
	"github.com/soladxy/oyasumi/internal/service"
)

type fakeHealthService struct {
	record *model.AppTest
}

func (f *fakeHealthService) Ping(context.Context) (*model.AppTest, error) {
	return f.record, nil
}

type fakeToolsService struct {
	sentence *service.JinrishiciSentence
	quote    *service.ShanbayQuote
}

func (f *fakeToolsService) JinrishiciSentence(context.Context) (*service.JinrishiciSentence, error) {
	return f.sentence, nil
}

func (f *fakeToolsService) ShanbayQuote(context.Context) (*service.ShanbayQuote, error) {
	return f.quote, nil
}

func TestMCPInitializeWithNoProviders(t *testing.T) {
	mux := http.NewServeMux()
	mux.Handle("/mcp", mcpserver.NewHandler())
	ts := httptest.NewServer(mux)
	defer ts.Close()

	resp := postJSON(t, ts.URL+"/mcp", `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"test","version":"1.0"}}}`)
	result, ok := resp["result"].(map[string]any)
	if !ok {
		t.Fatalf("unexpected initialize response: %v", resp)
	}
	serverInfo, _ := result["serverInfo"].(map[string]any)
	if serverInfo["name"] != "oyasumi" {
		t.Fatalf("unexpected serverInfo: %v", serverInfo)
	}

	listResp := postJSON(t, ts.URL+"/mcp", `{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`)
	result, _ = listResp["result"].(map[string]any)
	tools, _ := result["tools"].([]any)
	if len(tools) != 0 {
		t.Fatalf("expected no tools, got %v", tools)
	}
}

func TestPingTool(t *testing.T) {
	healthCtrl := controller.NewHealthController(&fakeHealthService{
		record: &model.AppTest{ID: 1, Note: "ok"},
	})
	mux := http.NewServeMux()
	mux.Handle("/mcp", mcpserver.NewHandler(healthCtrl.RegisterMCP))
	ts := httptest.NewServer(mux)
	defer ts.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1.0.0"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint:             ts.URL + "/mcp",
		DisableStandaloneSSE: true,
	}, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer session.Close()

	list, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("list tools: %v", err)
	}
	if len(list.Tools) != 1 || list.Tools[0].Name != "ping" {
		t.Fatalf("unexpected tools: %+v", list.Tools)
	}

	res, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "ping",
		Arguments: map[string]any{},
	})
	if err != nil {
		t.Fatalf("call tool: %v", err)
	}
	if res.IsError {
		t.Fatalf("tool error: %v", res.Content)
	}
	text, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("unexpected content: %v", res.Content)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(text.Text), &payload); err != nil {
		t.Fatalf("decode ping text %q: %v", text.Text, err)
	}
	if payload["message"] != "pong" {
		t.Fatalf("unexpected ping payload: %v", payload)
	}
	data, _ := payload["data"].(map[string]any)
	if data["note"] != "ok" {
		t.Fatalf("unexpected ping data: %v", payload)
	}
}

func TestDailyTools(t *testing.T) {
	dailyCtrl := controller.NewDailyController(&fakeToolsService{
		sentence: &service.JinrishiciSentence{
			Content: "大漠孤烟直，长河落日圆。",
			Origin: service.JinrishiciOrigin{
				Title:     "使至塞上",
				Dynasty:   "唐代",
				Author:    "王维",
				Content:   []string{"大漠孤烟直，长河落日圆。"},
				Translate: []string{"浩瀚沙漠中孤烟直上，黄河尽头落日浑圆。"},
			},
			CacheAt: "2026-12-31T17:10:09.089958461",
		},
		quote: &service.ShanbayQuote{
			Content:      "In every walk with nature, one receives far more than he seeks.",
			Author:       "John Muir",
			AssignDate:   "2026-12-31",
			Translation:  "每一次与自然同行，都会有意外的收获。",
			ShareImgURLs: []string{"https://img/1.jpg", "https://img/2.jpg"},
		},
	})
	mux := http.NewServeMux()
	mux.Handle("/mcp", mcpserver.NewHandler(dailyCtrl.RegisterMCP))
	ts := httptest.NewServer(mux)
	defer ts.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1.0.0"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint:             ts.URL + "/mcp",
		DisableStandaloneSSE: true,
	}, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer session.Close()

	list, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("list tools: %v", err)
	}
	names := map[string]bool{}
	for _, tool := range list.Tools {
		names[tool.Name] = true
	}
	if len(list.Tools) != 2 || !names["daily_poem"] || !names["daily_quote"] {
		t.Fatalf("unexpected tools: %+v", list.Tools)
	}

	poemRes, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "daily_poem", Arguments: map[string]any{}})
	if err != nil {
		t.Fatalf("call daily_poem: %v", err)
	}
	var poem map[string]any
	if err := json.Unmarshal([]byte(poemRes.Content[0].(*mcp.TextContent).Text), &poem); err != nil {
		t.Fatalf("decode daily_poem: %v", err)
	}
	if poem["title"] != "使至塞上" || poem["cache_at"] != "2026-12-31 17:10:09" {
		t.Fatalf("unexpected daily_poem payload: %v", poem)
	}
	if translations, _ := poem["translation"].([]any); len(translations) != 1 {
		t.Fatalf("unexpected daily_poem translation: %v", poem)
	}

	quoteRes, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "daily_quote", Arguments: map[string]any{}})
	if err != nil {
		t.Fatalf("call daily_quote: %v", err)
	}
	var quote map[string]any
	if err := json.Unmarshal([]byte(quoteRes.Content[0].(*mcp.TextContent).Text), &quote); err != nil {
		t.Fatalf("decode daily_quote: %v", err)
	}
	if quote["author"] != "John Muir" {
		t.Fatalf("unexpected daily_quote payload: %v", quote)
	}
	if images, _ := quote["share_img_urls"].([]any); len(images) != 1 || images[0] != "https://img/1.jpg" {
		t.Fatalf("unexpected daily_quote images: %v", quote)
	}
}

func postJSON(t *testing.T, url, body string) map[string]any {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBufferString(body))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %d: %s", resp.StatusCode, data)
	}
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("decode response %q: %v", data, err)
	}
	return out
}
