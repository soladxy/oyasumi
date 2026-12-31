package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

type bindTestRequest struct {
	ID    string `uri:"id"`
	Name  string `query:"name"`
	Token string `header:"X-Token"`
}

func TestWrapHTTPBindAll(t *testing.T) {
	app := fiber.New()
	app.Get("/test/:id", WrapHTTP(func(_ context.Context, req *bindTestRequest) (map[string]string, error) {
		return map[string]string{
			"id":    req.ID,
			"name":  req.Name,
			"token": req.Token,
		}, nil
	}))

	req := httptest.NewRequest(http.MethodGet, "/test/42?name=alice", nil)
	req.Header.Set("X-Token", "secret")
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var body struct {
		St   int               `json:"st"`
		Data map[string]string `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.St != 0 || body.Data["id"] != "42" || body.Data["name"] != "alice" || body.Data["token"] != "secret" {
		t.Fatalf("unexpected response: %+v", body)
	}
}
