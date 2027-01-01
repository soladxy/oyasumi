package controller

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/soladxy/oyasumi/internal/pkg/web"
	"github.com/soladxy/oyasumi/internal/service"
)

const (
	nominatimCacheHeader = "Cache-Control"
	nominatimCacheValue  = "public, max-age=300"
)

type NominatimController struct {
	svc       service.NominatimService
	rateLimit fiber.Handler
}

func NewNominatimController(svc service.NominatimService, rateLimit fiber.Handler) *NominatimController {
	return &NominatimController{svc: svc, rateLimit: rateLimit}
}

func (h *NominatimController) Register(r fiber.Router) {
	g := r.Group("/nominatim", h.rateLimit)
	g.Get("/", web.WrapHTTPRaw(h.Status))
	g.Get("/status", web.WrapHTTPRaw(h.Status))
	g.Get("/status.php", web.WrapHTTPRaw(h.Status))
	g.Get("/health", web.WrapHTTPRaw(h.Status))
	g.Get("/search", web.WrapHTTPRaw(h.Search))
	g.Get("/search.php", web.WrapHTTPRaw(h.Search))
	g.Get("/reverse", web.WrapHTTPRaw(h.Reverse))
	g.Get("/reverse.php", web.WrapHTTPRaw(h.Reverse))
}

func nominatimJSON(status int, v any) (*web.RawResponse, error) {
	resp, err := web.JSONResponse(status, v)
	if err != nil {
		return nil, err
	}
	resp.Headers = map[string]string{nominatimCacheHeader: nominatimCacheValue}
	return resp, nil
}

func (h *NominatimController) Status(_ context.Context, req *NominatimStatusRequest) (*web.RawResponse, error) {
	if strings.ToLower(req.Format) == "json" {
		return nominatimJSON(http.StatusOK, h.svc.Status())
	}
	return &web.RawResponse{
		Status:      http.StatusOK,
		ContentType: fiber.MIMETextPlainCharsetUTF8,
		Headers:     map[string]string{nominatimCacheHeader: nominatimCacheValue},
		Body:        []byte("OK"),
	}, nil
}

func (h *NominatimController) Search(ctx context.Context, req *NominatimSearchRequest) (*web.RawResponse, error) {
	q := searchQuery(req)
	if q == "" {
		return nominatimJSON(http.StatusBadRequest, nominatimErrorResponse{
			Error: "Query string is required",
		})
	}

	rawLimit := req.Limit
	if rawLimit == "" {
		rawLimit = req.LimitAlt
	}
	viewbox, err := parseViewbox(req.Viewbox)
	if err != nil {
		return nominatimJSON(http.StatusBadRequest, nominatimErrorResponse{
			Error: err.Error(),
		})
	}

	places, err := h.svc.Search(ctx, service.NominatimSearchParams{
		Query:   q,
		Limit:   parseLimit(rawLimit),
		Viewbox: viewbox,
		Bounded: parseBounded(req.Bounded),
	})
	if err != nil {
		return nominatimJSON(http.StatusInternalServerError, nominatimErrorResponse{
			Error: err.Error(),
		})
	}
	return nominatimJSON(http.StatusOK, places)
}

func (h *NominatimController) Reverse(ctx context.Context, req *NominatimReverseRequest) (*web.RawResponse, error) {
	lat, okLat := parseCoordinate(req.Lat)
	lon, okLon := parseCoordinate(req.Lon)
	if !okLat || !okLon {
		return nominatimJSON(http.StatusBadRequest, nominatimErrorResponse{
			Error: "Parameters 'lat' and 'lon' are required",
		})
	}
	if lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		return nominatimJSON(http.StatusBadRequest, nominatimErrorResponse{
			Error: "lat/lon out of range",
		})
	}

	place, err := h.svc.Reverse(ctx, lat, lon)
	if err != nil {
		return nominatimJSON(http.StatusInternalServerError, nominatimErrorResponse{
			Error: err.Error(),
		})
	}
	if place == nil {
		return nominatimJSON(http.StatusNotFound, nominatimErrorResponse{
			Error: "Unable to geocode",
		})
	}
	return nominatimJSON(http.StatusOK, place)
}

func searchQuery(req *NominatimSearchRequest) string {
	if q := strings.TrimSpace(req.Q); q != "" {
		return q
	}
	if q := strings.TrimSpace(req.Query); q != "" {
		return q
	}
	parts := make([]string, 0, 4)
	for _, part := range []string{req.Street, req.City, req.State, req.Country} {
		if part = strings.TrimSpace(part); part != "" {
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, " ")
}

func parseLimit(raw string) int {
	limit := 10
	if raw = strings.TrimSpace(raw); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil {
			limit = n
		}
	}
	return max(1, min(40, limit))
}

func parseBounded(raw string) bool {
	switch strings.ToLower(raw) {
	case "1", "true", "yes":
		return true
	default:
		return false
	}
}

func parseViewbox(raw string) (*service.NominatimViewbox, error) {
	if raw == "" {
		return nil, nil
	}
	parts := strings.Split(raw, ",")
	if len(parts) != 4 {
		return nil, errors.New("invalid viewbox parameter")
	}
	values := make([]float64, 4)
	for i, part := range parts {
		n, ok := parseCoordinate(part)
		if !ok || math.IsInf(n, 0) {
			return nil, errors.New("invalid viewbox parameter")
		}
		values[i] = n
	}
	return &service.NominatimViewbox{
		Left:   values[0],
		Top:    values[1],
		Right:  values[2],
		Bottom: values[3],
	}, nil
}

func parseCoordinate(raw string) (float64, bool) {
	n, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil || math.IsNaN(n) {
		return 0, false
	}
	return n, true
}
