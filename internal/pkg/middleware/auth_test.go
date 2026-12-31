package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/soladxy/oyasumi/internal/pkg/middleware"
)

func TestBearerAuth(t *testing.T) {
	const token = "secret-token"
	app := fiber.New()
	app.All("/mcp", middleware.BearerAuth(token), func(c fiber.Ctx) error {
		return c.SendStatus(http.StatusOK)
	})

	cases := []struct {
		name        string
		header      string
		wantStatus  int
		wantBareWWW bool
	}{
		{name: "missing header", header: "", wantStatus: http.StatusUnauthorized, wantBareWWW: true},
		{name: "wrong scheme", header: "Basic " + token, wantStatus: http.StatusUnauthorized, wantBareWWW: true},
		{name: "wrong token", header: "Bearer wrong-token", wantStatus: http.StatusUnauthorized},
		{name: "valid token", header: "Bearer " + token, wantStatus: http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("app.Test: %v", err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("expected %d, got %d", tc.wantStatus, resp.StatusCode)
			}
			if tc.wantStatus == http.StatusUnauthorized {
				www := resp.Header.Get("WWW-Authenticate")
				if www == "" {
					t.Fatal("expected WWW-Authenticate header")
				}
				if tc.wantBareWWW && www != `Bearer realm="mcp"` {
					t.Fatalf("unexpected challenge %q", www)
				}
			}
		})
	}
}
