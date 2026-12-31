package controller

import (
	"context"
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
	q := strings.TrimSpace(req.Q)
	if q == "" {
		q = strings.TrimSpace(req.Query)
	}
	if q == "" {
		q = strings.TrimSpace(strings.Join(nonEmptyStrings(
			req.Street,
			req.City,
			req.State,
			req.Country,
		), " "))
	}
	if q == "" {
		return nominatimJSON(http.StatusBadRequest, nominatimErrorResponse{
			Error: "Query string is required",
		})
	}

	limit := 10
	rawLimit := req.Limit
	if rawLimit == "" {
		rawLimit = req.LimitAlt
	}
	if rawLimit != "" {
		if n, err := strconv.Atoi(strings.TrimSpace(rawLimit)); err == nil {
			limit = n
		}
	}
	limit = max(1, min(40, limit))

	bounded := false
	switch strings.ToLower(req.Bounded) {
	case "1", "true", "yes":
		bounded = true
	}

	var viewbox *service.NominatimViewbox
	if raw := req.Viewbox; raw != "" {
		parts := strings.Split(raw, ",")
		if len(parts) == 4 {
			values := make([]float64, 4)
			ok := true
			for i, part := range parts {
				n, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
				if err != nil || math.IsNaN(n) {
					ok = false
					break
				}
				values[i] = n
			}
			if ok {
				viewbox = &service.NominatimViewbox{
					Left:   values[0],
					Top:    values[1],
					Right:  values[2],
					Bottom: values[3],
				}
			}
		}
	}

	places, err := h.svc.Search(ctx, service.NominatimSearchParams{
		Query:   q,
		Limit:   limit,
		Viewbox: viewbox,
		Bounded: bounded,
	})
	if err != nil {
		return nominatimJSON(http.StatusInternalServerError, nominatimErrorResponse{
			Error: err.Error(),
		})
	}
	return nominatimJSON(http.StatusOK, places)
}

func (h *NominatimController) Reverse(ctx context.Context, req *NominatimReverseRequest) (*web.RawResponse, error) {
	lat, errLat := strconv.ParseFloat(strings.TrimSpace(req.Lat), 64)
	lon, errLon := strconv.ParseFloat(strings.TrimSpace(req.Lon), 64)
	if errLat != nil || errLon != nil || math.IsNaN(lat) || math.IsNaN(lon) {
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

func nonEmptyStrings(values ...string) []string {
	result := make([]string, 0, len(values))
	for _, v := range values {
		if v != "" {
			result = append(result, v)
		}
	}
	return result
}
