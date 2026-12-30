package controller

import (
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/soladxy/oyasumi/internal/service"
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
	g.Get("/", h.Status)
	g.Get("/status", h.Status)
	g.Get("/status.php", h.Status)
	g.Get("/health", h.Status)
	g.Get("/search", h.Search)
	g.Get("/search.php", h.Search)
	g.Get("/reverse", h.Reverse)
	g.Get("/reverse.php", h.Reverse)
}

func (h *NominatimController) Status(c fiber.Ctx) error {
	c.Set("Cache-Control", "public, max-age=300")
	if strings.ToLower(c.Query("format")) == "json" {
		return c.JSON(h.svc.Status())
	}
	return c.SendString("OK")
}

func (h *NominatimController) Search(c fiber.Ctx) error {
	c.Set("Cache-Control", "public, max-age=300")

	q := strings.TrimSpace(c.Query("q"))
	if q == "" {
		q = strings.TrimSpace(c.Query("query"))
	}
	if q == "" {
		q = strings.TrimSpace(strings.Join(nonEmptyStrings(
			c.Query("street"),
			c.Query("city"),
			c.Query("state"),
			c.Query("country"),
		), " "))
	}
	if q == "" {
		return c.Status(http.StatusBadRequest).JSON(nominatimErrorResponse{
			Error: "Query string is required",
		})
	}

	limit := 10
	rawLimit := c.Query("limit")
	if rawLimit == "" {
		rawLimit = c.Query("limit_")
	}
	if rawLimit != "" {
		if n, err := strconv.Atoi(strings.TrimSpace(rawLimit)); err == nil {
			limit = n
		}
	}
	limit = max(1, min(40, limit))

	bounded := false
	switch strings.ToLower(c.Query("bounded")) {
	case "1", "true", "yes":
		bounded = true
	}

	var viewbox *service.NominatimViewbox
	if raw := c.Query("viewbox"); raw != "" {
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

	places, err := h.svc.Search(c.Context(), service.NominatimSearchParams{
		Query:   q,
		Limit:   limit,
		Viewbox: viewbox,
		Bounded: bounded,
	})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(nominatimErrorResponse{
			Error: err.Error(),
		})
	}
	return c.JSON(places)
}

func (h *NominatimController) Reverse(c fiber.Ctx) error {
	c.Set("Cache-Control", "public, max-age=300")

	lat, errLat := strconv.ParseFloat(strings.TrimSpace(c.Query("lat")), 64)
	lon, errLon := strconv.ParseFloat(strings.TrimSpace(c.Query("lon")), 64)
	if errLat != nil || errLon != nil || math.IsNaN(lat) || math.IsNaN(lon) {
		return c.Status(http.StatusBadRequest).JSON(nominatimErrorResponse{
			Error: "Parameters 'lat' and 'lon' are required",
		})
	}
	if lat < -90 || lat > 90 || lon < -180 || lon > 180 {
		return c.Status(http.StatusBadRequest).JSON(nominatimErrorResponse{
			Error: "lat/lon out of range",
		})
	}

	place, err := h.svc.Reverse(c.Context(), lat, lon)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(nominatimErrorResponse{
			Error: err.Error(),
		})
	}
	if place == nil {
		return c.Status(http.StatusNotFound).JSON(nominatimErrorResponse{
			Error: "Unable to geocode",
		})
	}
	return c.JSON(place)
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
