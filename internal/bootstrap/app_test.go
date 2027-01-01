package bootstrap

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/soladxy/oyasumi/internal/config"
	"github.com/soladxy/oyasumi/internal/controller"
	"github.com/soladxy/oyasumi/internal/pkg/logger"
	"github.com/soladxy/oyasumi/internal/repository/model"
)

type fakeHealthService struct {
	record *model.AppTest
}

func (f *fakeHealthService) Ping(context.Context) (*model.AppTest, error) {
	return f.record, nil
}

func TestMain(m *testing.M) {
	_ = logger.Init(config.LogConfig{Level: "error"})
	os.Exit(m.Run())
}

func TestAppRegistersControllersByInterface(t *testing.T) {
	const token = "test-mcp-token"
	app := New(&config.Config{MCP: config.MCPConfig{Token: token}})
	// 这个 controller 同时实现了 HTTPController 和 MCPController。
	app.Register(controller.NewHealthController(&fakeHealthService{
		record: &model.AppTest{ID: 1, Note: "ok"},
	}))
	app.registerRoutes()

	apiResp, err := app.http.Test(httptest.NewRequest(http.MethodGet, "/api/ping", nil), fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("request /api/ping failed: %v", err)
	}
	apiResp.Body.Close()
	if apiResp.StatusCode != http.StatusOK {
		t.Fatalf("expected /api/ping 200, got %d", apiResp.StatusCode)
	}

	body := `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`

	// 未携带 Token 的 MCP 请求应返回 401，且不影响普通 HTTP 接口。
	unauthReq := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(body))
	unauthReq.Header.Set("Content-Type", "application/json")
	unauthReq.Header.Set("Accept", "application/json, text/event-stream")
	unauthResp, err := app.http.Test(unauthReq, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("request unauthorized /mcp failed: %v", err)
	}
	unauthResp.Body.Close()
	if unauthResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected unauthorized /mcp 401, got %d", unauthResp.StatusCode)
	}

	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := app.http.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("request /mcp failed: %v", err)
	}
	data, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !bytes.Contains(data, []byte(`"name":"ping"`)) {
		t.Fatalf("unexpected /mcp response: %d %s", resp.StatusCode, data)
	}

	apiReq := httptest.NewRequest(http.MethodPost, "/api/mcp", bytes.NewBufferString(body))
	apiReq.Header.Set("Content-Type", "application/json")
	apiReq.Header.Set("Authorization", "Bearer "+token)
	apiResp2, err := app.http.Test(apiReq, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("request /api/mcp failed: %v", err)
	}
	apiResp2.Body.Close()
	if apiResp2.StatusCode != http.StatusNotFound {
		t.Fatalf("expected /api/mcp 404, got %d", apiResp2.StatusCode)
	}
}
