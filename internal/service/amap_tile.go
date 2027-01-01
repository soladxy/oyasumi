package service

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"math"
	"slices"
	"strings"
	"sync"

	"github.com/imroc/req/v3"
)

var tileStyles = map[TileStyle][]TileLayer{
	TileStyleStd:     {TileLayerWebRD, TileLayerRoad, TileLayerTraffic},
	TileStyleSat:     {TileLayerWebST, TileLayerRoad, TileLayerTraffic},
	TileStyleWebRD:   {TileLayerWebRD},
	TileStyleWebST:   {TileLayerWebST},
	TileStyleRoad:    {TileLayerRoad},
	TileStyleTraffic: {TileLayerTraffic},
}

type AMapTileService interface {
	// Tile 所有图层都获取失败时返回 error；已获取但全部无法解码时返回 (nil, nil)。
	Tile(ctx context.Context, style TileStyle, z, x, y int) (*TileResult, error)
}

type amapTileService struct {
	client *req.Client
}

func NewAMapTileService(client *req.Client) AMapTileService {
	return &amapTileService{client: client}
}

func (s *amapTileService) Tile(ctx context.Context, style TileStyle, z, x, y int) (*TileResult, error) {
	layers, ok := tileStyles[style]
	if !ok {
		return nil, fmt.Errorf("unknown tile style: %s", style)
	}

	bufs := make([][]byte, len(layers))
	var wg sync.WaitGroup
	for i, layer := range layers {
		wg.Add(1)
		go func(i int, layer TileLayer) {
			defer wg.Done()
			bufs[i] = s.fetchTile(ctx, tileURL(layer, z, x, y))
		}(i, layer)
	}
	wg.Wait()

	if !hasTileData(bufs) {
		return nil, fmt.Errorf("all tile layers failed (%s %d/%d/%d)", style, z, x, y)
	}

	maxAge := 86400
	if slices.Contains(layers, TileLayerTraffic) {
		maxAge = 60
	}

	if len(layers) == 1 {
		return &TileResult{Data: bufs[0], MaxAge: maxAge}, nil
	}

	base, ok := blendLayers(bufs)
	if !ok {
		return nil, nil
	}

	var out bytes.Buffer
	if err := png.Encode(&out, base); err != nil {
		return nil, fmt.Errorf("encode tile: %w", err)
	}
	return &TileResult{Data: out.Bytes(), MaxAge: maxAge}, nil
}

func hasTileData(bufs [][]byte) bool {
	for _, buf := range bufs {
		if len(buf) > 0 {
			return true
		}
	}
	return false
}

// blendLayers 按图层顺序合并所有成功解码的图层，跳过下载或解码失败的图层。
func blendLayers(bufs [][]byte) (*image.NRGBA, bool) {
	var base *image.NRGBA
	for _, buf := range bufs {
		if len(buf) == 0 {
			continue
		}
		over, ok := decodeAny(buf)
		if !ok {
			continue
		}
		if base == nil {
			base = over
			continue
		}
		blendNRGBA(base, over)
	}
	return base, base != nil
}

func (s *amapTileService) fetchTile(ctx context.Context, url string) []byte {
	resp, err := s.client.R().SetContext(ctx).Get(url)
	if err != nil || !resp.IsSuccessState() {
		return nil
	}
	if !strings.Contains(resp.GetHeader("Content-Type"), "image") {
		return nil
	}
	data := resp.Bytes()
	if len(data) < 100 {
		return nil
	}
	return data
}

func tileURL(layer TileLayer, z, x, y int) string {
	s := 1 + (x*31+y*17)%4
	switch layer {
	case TileLayerWebRD:
		return fmt.Sprintf("https://webrd0%d.is.autonavi.com/appmaptile?lang=zh_cn&size=1&scale=1&style=8&x=%d&y=%d&z=%d", s, x, y, z)
	case TileLayerWebST:
		return fmt.Sprintf("https://webst0%d.is.autonavi.com/appmaptile?style=6&x=%d&y=%d&z=%d", s, x, y, z)
	case TileLayerRoad:
		return fmt.Sprintf("https://wprd0%d.is.autonavi.com/appmaptile?x=%d&y=%d&z=%d&lang=zh_cn&size=1&scl=1&style=8&ltype=11", s, x, y, z)
	case TileLayerTraffic:
		return fmt.Sprintf("https://tm.amap.com/trafficengine/mapabc/traffictile?v=1.0&t=1&zoom=%d&x=%d&y=%d", 17-z, x, y)
	}
	return ""
}

func isPNG(b []byte) bool {
	return len(b) > 8 && b[0] == 0x89 && b[1] == 0x50 && b[2] == 0x4e && b[3] == 0x47
}

func isJPEG(b []byte) bool {
	return len(b) > 3 && b[0] == 0xff && b[1] == 0xd8
}

func decodeAny(buf []byte) (*image.NRGBA, bool) {
	var img image.Image
	var err error
	switch {
	case isPNG(buf):
		img, err = png.Decode(bytes.NewReader(buf))
	case isJPEG(buf):
		img, err = jpeg.Decode(bytes.NewReader(buf))
	default:
		return nil, false
	}
	if err != nil {
		return nil, false
	}
	if n, ok := img.(*image.NRGBA); ok {
		return n, true
	}
	bounds := img.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	draw.Draw(dst, dst.Bounds(), img, bounds.Min, draw.Src)
	return dst, true
}

// blendNRGBA 实现 source-over alpha 混合：将 over 叠到 base 上，原地修改 base。
func blendNRGBA(base, over *image.NRGBA) {
	if base.Bounds().Dx() != over.Bounds().Dx() || base.Bounds().Dy() != over.Bounds().Dy() {
		return
	}
	b := base.Pix
	o := over.Pix
	for i := 0; i+3 < len(b) && i+3 < len(o); i += 4 {
		sa := float64(o[i+3]) / 255
		if sa == 0 {
			continue
		}
		da := float64(b[i+3]) / 255 * (1 - sa)
		outA := sa + da
		if outA <= 0 {
			continue
		}
		b[i] = uint8(math.Round((float64(o[i])*sa + float64(b[i])*da) / outA))
		b[i+1] = uint8(math.Round((float64(o[i+1])*sa + float64(b[i+1])*da) / outA))
		b[i+2] = uint8(math.Round((float64(o[i+2])*sa + float64(b[i+2])*da) / outA))
		b[i+3] = uint8(math.Round(outA * 255))
	}
}
