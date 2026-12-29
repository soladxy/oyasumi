package controller

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/soladxy/oyasumi/internal/pkg/errs"
	"github.com/soladxy/oyasumi/internal/service"
)

type AMapTileController struct {
	svc service.AMapTileService
}

func NewAMapTileController(svc service.AMapTileService) *AMapTileController {
	return &AMapTileController{svc: svc}
}

func (h *AMapTileController) Register(r fiber.Router) {
	r.Get("/amap-tile", h.Tile)
	r.Get("/amap-tile/:style/:z/:x/:y", h.Tile)
}

func (h *AMapTileController) Tile(c fiber.Ctx) error {
	rawStyle := strings.ToLower(tileParam(c, "style"))
	var style service.TileStyle
	switch rawStyle {
	case "", string(service.TileStyleStd):
		style = service.TileStyleStd
	case string(service.TileStyleSat):
		style = service.TileStyleSat
	case string(service.TileStyleWebRD):
		style = service.TileStyleWebRD
	case string(service.TileStyleWebST):
		style = service.TileStyleWebST
	case string(service.TileStyleRoad):
		style = service.TileStyleRoad
	case string(service.TileStyleTraffic):
		style = service.TileStyleTraffic
	default:
		return errs.ParamErr.WithMsg("unknown_style, styles: std, sat, webrd, webst, road, traffic")
	}

	z, errZ := strconv.Atoi(tileParam(c, "z"))
	x, errX := strconv.Atoi(tileParam(c, "x"))
	y, errY := strconv.Atoi(tileParam(c, "y"))
	if errZ != nil || errX != nil || errY != nil ||
		z < 0 || z > 19 || x < 0 || y < 0 || x >= 1<<z || y >= 1<<z {
		return errs.ParamErr.WithMsg("expect z/x/y like /14/13489/6253")
	}

	result, err := h.svc.Tile(c.Context(), style, z, x, y)
	if err != nil {
		return errs.InternalErr.WithMsg(err.Error())
	}
	if result == nil {
		return errs.InternalErr.WithMsg("base tile could not be decoded")
	}

	c.Set("Content-Type", "image/png")
	c.Set("Cache-Control", "public, max-age="+strconv.Itoa(result.MaxAge))
	c.Set("Access-Control-Allow-Origin", "*")
	return c.Send(result.Data)
}

func tileParam(c fiber.Ctx, name string) string {
	if v := c.Params(name); v != "" {
		return v
	}
	return strings.TrimSpace(c.Query(name))
}
