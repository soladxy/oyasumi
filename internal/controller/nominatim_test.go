package controller

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/soladxy/oyasumi/internal/service"
)

type stubNominatimService struct {
	searchResult []*service.NominatimPlace
	searchErr    error
	lastSearch   *service.NominatimSearchParams

	reverseResult *service.NominatimPlace
	reverseErr    error
	lastLat       float64
	lastLon       float64
}

func (s *stubNominatimService) Status() service.NominatimStatus {
	return service.NominatimStatus{Status: 0, Message: "OK"}
}

func (s *stubNominatimService) Search(_ context.Context, params service.NominatimSearchParams) ([]*service.NominatimPlace, error) {
	s.lastSearch = &params
	return s.searchResult, s.searchErr
}

func (s *stubNominatimService) Reverse(_ context.Context, lat, lon float64) (*service.NominatimPlace, error) {
	s.lastLat = lat
	s.lastLon = lon
	return s.reverseResult, s.reverseErr
}

func TestSearchQuery(t *testing.T) {
	tests := []struct {
		name string
		req  NominatimSearchRequest
		want string
	}{
		{name: "q wins", req: NominatimSearchRequest{Q: " 西湖 ", Query: "other"}, want: "西湖"},
		{name: "query fallback", req: NominatimSearchRequest{Query: " 杭州 "}, want: "杭州"},
		{name: "structured address", req: NominatimSearchRequest{Street: " 南山路 ", City: " 杭州市 ", State: " 浙江省 ", Country: " 中国 "}, want: "南山路 杭州市 浙江省 中国"},
		{name: "empty", req: NominatimSearchRequest{}, want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := searchQuery(&tt.req); got != tt.want {
				t.Fatalf("searchQuery() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseLimitAndBounded(t *testing.T) {
	if got := parseLimit(""); got != 10 {
		t.Fatalf("parseLimit(\"\") = %d, want 10", got)
	}
	if got := parseLimit("100"); got != 40 {
		t.Fatalf("parseLimit(\"100\") = %d, want 40", got)
	}
	if got := parseLimit("0"); got != 1 {
		t.Fatalf("parseLimit(\"0\") = %d, want 1", got)
	}
	if got := parseLimit("bad"); got != 10 {
		t.Fatalf("parseLimit(\"bad\") = %d, want 10", got)
	}
	for _, raw := range []string{"1", "true", "YES"} {
		if !parseBounded(raw) {
			t.Fatalf("parseBounded(%q) = false, want true", raw)
		}
	}
	if parseBounded("0") {
		t.Fatal("parseBounded(\"0\") = true, want false")
	}
}

func TestParseViewbox(t *testing.T) {
	vb, err := parseViewbox("")
	if err != nil || vb != nil {
		t.Fatalf("parseViewbox(\"\") = (%v, %v), want (nil, nil)", vb, err)
	}
	vb, err = parseViewbox("116.1,39.9,116.5,39.7")
	if err != nil {
		t.Fatalf("parseViewbox() error: %v", err)
	}
	if vb.Left != 116.1 || vb.Top != 39.9 || vb.Right != 116.5 || vb.Bottom != 39.7 {
		t.Fatalf("unexpected viewbox: %+v", vb)
	}
	for _, raw := range []string{"1,2,3", "1,2,3,4,5", "1,2,x,4", "1,NaN,3,4", "1,+Inf,3,4"} {
		if _, err := parseViewbox(raw); err == nil {
			t.Fatalf("parseViewbox(%q) expected error", raw)
		}
	}
}

func TestNominatimControllerSearch(t *testing.T) {
	svc := &stubNominatimService{searchResult: []*service.NominatimPlace{{Name: "西湖"}}}
	h := NewNominatimController(svc, nil)

	resp, err := h.Search(context.Background(), &NominatimSearchRequest{
		City:    "杭州市",
		Limit:   "3",
		Viewbox: "120,30.5,120.5,30",
		Bounded: "true",
	})
	if err != nil {
		t.Fatalf("Search() error: %v", err)
	}
	if resp.Status != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.Status)
	}
	params := svc.lastSearch
	if params == nil || params.Query != "杭州市" || params.Limit != 3 || !params.Bounded {
		t.Fatalf("unexpected service params: %+v", params)
	}
	if params.Viewbox == nil || params.Viewbox.Left != 120 || params.Viewbox.Top != 30.5 {
		t.Fatalf("unexpected viewbox: %+v", params.Viewbox)
	}
}

func TestNominatimControllerSearchErrors(t *testing.T) {
	h := NewNominatimController(&stubNominatimService{}, nil)

	resp, err := h.Search(context.Background(), &NominatimSearchRequest{})
	if err != nil {
		t.Fatalf("Search() error: %v", err)
	}
	if resp.Status != http.StatusBadRequest || !strings.Contains(string(resp.Body), "Query string is required") {
		t.Fatalf("unexpected response: status=%d body=%s", resp.Status, resp.Body)
	}

	resp, err = h.Search(context.Background(), &NominatimSearchRequest{Q: "x", Viewbox: "bad"})
	if err != nil {
		t.Fatalf("Search() error: %v", err)
	}
	if resp.Status != http.StatusBadRequest || !strings.Contains(string(resp.Body), "invalid viewbox parameter") {
		t.Fatalf("unexpected response: status=%d body=%s", resp.Status, resp.Body)
	}
}

func TestNominatimControllerReverseErrors(t *testing.T) {
	h := NewNominatimController(&stubNominatimService{}, nil)

	resp, err := h.Reverse(context.Background(), &NominatimReverseRequest{Lat: "bad", Lon: "120"})
	if err != nil {
		t.Fatalf("Reverse() error: %v", err)
	}
	if resp.Status != http.StatusBadRequest || !strings.Contains(string(resp.Body), "required") {
		t.Fatalf("unexpected response: status=%d body=%s", resp.Status, resp.Body)
	}

	resp, err = h.Reverse(context.Background(), &NominatimReverseRequest{Lat: "91", Lon: "120"})
	if err != nil {
		t.Fatalf("Reverse() error: %v", err)
	}
	if resp.Status != http.StatusBadRequest || !strings.Contains(string(resp.Body), "out of range") {
		t.Fatalf("unexpected response: status=%d body=%s", resp.Status, resp.Body)
	}
}
