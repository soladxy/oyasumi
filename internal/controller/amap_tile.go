package controller

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/soladxy/oyasumi/internal/pkg/errs"
	"github.com/soladxy/oyasumi/internal/pkg/web"
	"github.com/soladxy/oyasumi/internal/service"
)

type AMapTileController struct {
	svc service.AMapTileService
}

func NewAMapTileController(svc service.AMapTileService) *AMapTileController {
	return &AMapTileController{svc: svc}
}

func (h *AMapTileController) Register(r fiber.Router) {
	r.Get("/amap-tile", web.WrapHTTPRaw(h.Tile))
	r.Get("/amap-tile/:style/:z/:x/:y", web.WrapHTTPRaw(h.Tile))
}

func (h *AMapTileController) Tile(ctx context.Context, req *AMapTileRequest) (*web.RawResponse, error) {
	rawStyle := strings.ToLower(strings.TrimSpace(req.Style))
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
		return nil, errs.ParamErr.WithMsg("unknown_style, styles: std, sat, webrd, webst, road, traffic")
	}

	z, errZ := strconv.Atoi(strings.TrimSpace(req.Z))
	x, errX := strconv.Atoi(strings.TrimSpace(req.X))
	y, errY := strconv.Atoi(strings.TrimSpace(req.Y))
	if errZ != nil || errX != nil || errY != nil ||
		z < 0 || z > 19 || x < 0 || y < 0 || x >= 1<<z || y >= 1<<z {
		return nil, errs.ParamErr.WithMsg("expect z/x/y like /14/13489/6253")
	}

	result, err := h.svc.Tile(ctx, style, z, x, y)
	if err != nil {
		return nil, errs.InternalErr.WithMsg(err.Error())
	}
	if result == nil {
		return nil, errs.InternalErr.WithMsg("base tile could not be decoded")
	}

	return &web.RawResponse{
		Status:      http.StatusOK,
		ContentType: "image/png",
		Headers: map[string]string{
			"Cache-Control":               "public, max-age=" + strconv.Itoa(result.MaxAge),
			"Access-Control-Allow-Origin": "*",
		},
		Body: result.Data,
	}, nil
}
