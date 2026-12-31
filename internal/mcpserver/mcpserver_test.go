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
	"github.com/soladxy/oyasumi/internal/mcpserver"
	"github.com/soladxy/oyasumi/internal/repository/model"
)

type fakeHealthService struct {
	record *model.AppTest
}

func (f *fakeHealthService) Ping(context.Context) (*model.AppTest, error) {
	return f.record, nil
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

func TestPingToolProvider(t *testing.T) {
	healthCtrl := controller.NewHealthController(&fakeHealthService{
		record: &model.AppTest{ID: 1, Note: "ok"},
	})
	mux := http.NewServeMux()
	mux.Handle("/mcp", mcpserver.NewHandler(healthCtrl))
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
