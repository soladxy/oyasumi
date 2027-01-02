package controller

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/soladxy/oyasumi/internal/pkg/errs"
	"github.com/soladxy/oyasumi/internal/service"
)

type fakeStatsService struct {
	urlStats     []service.URLStat
	visitorStats []service.VisitorStat
	lastURLQuery service.RequestLogQuery
	lastVisQuery service.VisitorLogQuery
}

func (f *fakeStatsService) Record(context.Context, service.RequestLogInput) error {
	return nil
}

func (f *fakeStatsService) URLStats(_ context.Context, query service.RequestLogQuery) ([]service.URLStat, error) {
	f.lastURLQuery = query
	return f.urlStats, nil
}

func (f *fakeStatsService) VisitorStats(_ context.Context, query service.VisitorLogQuery) ([]service.VisitorStat, error) {
	f.lastVisQuery = query
	return f.visitorStats, nil
}

func TestStatsControllerURLs(t *testing.T) {
	svc := &fakeStatsService{
		urlStats: []service.URLStat{{Path: "/api/ping", Requests: 3, UniqueIPs: 2}},
	}
	h := NewStatsController(svc)
	items, err := h.URLs(context.Background(), &URLStatsRequest{
		Start: "20270101",
		End:   "20270102",
		Limit: "10",
	})
	if err != nil {
		t.Fatalf("URLs() error: %v", err)
	}
	want := URLStatItem{Path: "/api/ping", Requests: 3, UniqueIPs: 2}
	if len(items) != 1 || items[0] != want {
		t.Fatalf("unexpected items: %+v", items)
	}
	if svc.lastURLQuery.Limit != 10 || svc.lastURLQuery.Start != "20270101" || svc.lastURLQuery.End != "20270102" {
		t.Fatalf("unexpected query: %+v", svc.lastURLQuery)
	}
}

func TestStatsControllerVisitors(t *testing.T) {
	lastSeen := time.Date(2027, 1, 2, 10, 30, 0, 0, time.Local)
	svc := &fakeStatsService{
		visitorStats: []service.VisitorStat{{IP: "1.2.3.4", Requests: 5, LastSeen: lastSeen}},
	}
	h := NewStatsController(svc)
	items, err := h.Visitors(context.Background(), &VisitorStatsRequest{Path: "/api/ping"})
	if err != nil {
		t.Fatalf("Visitors() error: %v", err)
	}
	want := VisitorStatItem{IP: "1.2.3.4", Requests: 5, LastSeen: "2027-01-02 10:30:00"}
	if len(items) != 1 || items[0] != want {
		t.Fatalf("unexpected items: %+v", items)
	}
	if svc.lastVisQuery.Path != "/api/ping" || svc.lastVisQuery.Limit != defaultStatsLimit {
		t.Fatalf("unexpected query: %+v", svc.lastVisQuery)
	}
}

func TestStatsControllerRejectsInvalidParams(t *testing.T) {
	h := NewStatsController(&fakeStatsService{})
	tests := []struct {
		name string
		call func() error
	}{
		{name: "limit zero", call: func() error {
			_, err := h.URLs(context.Background(), &URLStatsRequest{Limit: "0"})
			return err
		}},
		{name: "limit not number", call: func() error {
			_, err := h.URLs(context.Background(), &URLStatsRequest{Limit: "abc"})
			return err
		}},
		{name: "start not date", call: func() error {
			_, err := h.URLs(context.Background(), &URLStatsRequest{Start: "not-a-date"})
			return err
		}},
		{name: "start hyphenated", call: func() error {
			_, err := h.URLs(context.Background(), &URLStatsRequest{Start: "2027-01-01"})
			return err
		}},
		{name: "start timestamp", call: func() error {
			_, err := h.URLs(context.Background(), &URLStatsRequest{Start: "2027-01-01T00:00:00Z"})
			return err
		}},
		{name: "start invalid day", call: func() error {
			_, err := h.URLs(context.Background(), &URLStatsRequest{Start: "20270132"})
			return err
		}},
		{name: "start invalid month", call: func() error {
			_, err := h.URLs(context.Background(), &URLStatsRequest{Start: "20271301"})
			return err
		}},
		{name: "start after end", call: func() error {
			_, err := h.URLs(context.Background(), &URLStatsRequest{Start: "20270103", End: "20270102"})
			return err
		}},
		{name: "invalid end", call: func() error {
			_, err := h.Visitors(context.Background(), &VisitorStatsRequest{End: "20270132"})
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.call()
			var appErr *errs.Error
			if !errors.As(err, &appErr) || appErr.HTTPStatus != http.StatusBadRequest {
				t.Fatalf("error = %v, want param error", err)
			}
		})
	}
}
