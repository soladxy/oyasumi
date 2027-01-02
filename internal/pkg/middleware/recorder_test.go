package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/soladxy/oyasumi/internal/service"
)

type fakeRequestLogService struct {
	records chan service.RequestLogInput
}

func newFakeRequestLogService() *fakeRequestLogService {
	return &fakeRequestLogService{records: make(chan service.RequestLogInput, 16)}
}

func (f *fakeRequestLogService) Record(_ context.Context, input service.RequestLogInput) error {
	f.records <- input
	return nil
}

func (f *fakeRequestLogService) URLStats(context.Context, service.RequestLogQuery) ([]service.URLStat, error) {
	return nil, nil
}

func (f *fakeRequestLogService) VisitorStats(context.Context, service.VisitorLogQuery) ([]service.VisitorStat, error) {
	return nil, nil
}

func waitRecord(t *testing.T, ch <-chan service.RequestLogInput) service.RequestLogInput {
	t.Helper()
	select {
	case record := <-ch:
		return record
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for request record")
		return service.RequestLogInput{}
	}
}

func TestRequestRecorderRecordsRequest(t *testing.T) {
	svc := newFakeRequestLogService()
	app := fiber.New()
	app.Use(RequestRecorder(svc))
	app.Get("/hello", func(c fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/hello?name=world", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	resp.Body.Close()

	record := waitRecord(t, svc.records)
	if record.Path != "/hello" || record.IP == "" {
		t.Fatalf("unexpected record: %+v", record)
	}
}

func TestRequestRecorderUsesRoutePathWithoutQuery(t *testing.T) {
	svc := newFakeRequestLogService()
	app := fiber.New()
	app.Use(RequestRecorder(svc))
	api := app.Group("/api")
	api.Get("/tiles/:style/:z/:x/:y", func(c fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/api/tiles/std/1/2/3?token=secret", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	resp.Body.Close()

	record := waitRecord(t, svc.records)
	if record.Path != "/api/tiles/:style/:z/:x/:y" {
		t.Fatalf("path = %q, want route template", record.Path)
	}
}

func TestRequestRecorderFallsBackToActualPathForUnmatchedRoute(t *testing.T) {
	svc := newFakeRequestLogService()
	app := fiber.New()
	app.Use(RequestRecorder(svc))
	app.Get("/hello", func(c fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/missing?q=1", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	resp.Body.Close()

	record := waitRecord(t, svc.records)
	if record.Path != "/missing" {
		t.Fatalf("path = %q, want /missing", record.Path)
	}
}
