package service

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func encodeTestTile(t *testing.T, c color.NRGBA) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	img.SetNRGBA(0, 0, c)
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png.Encode() error: %v", err)
	}
	return buf.Bytes()
}

func TestHasTileData(t *testing.T) {
	if hasTileData([][]byte{nil, {}}) {
		t.Fatal("hasTileData() = true, want false")
	}
	if !hasTileData([][]byte{nil, []byte("x")}) {
		t.Fatal("hasTileData() = false, want true")
	}
}

func TestBlendLayers(t *testing.T) {
	red := encodeTestTile(t, color.NRGBA{R: 255, A: 255})
	blue := encodeTestTile(t, color.NRGBA{B: 255, A: 255})
	invalid := []byte("not an image")

	t.Run("uses first valid layer as base and blends following layers", func(t *testing.T) {
		base, ok := blendLayers([][]byte{red, blue})
		if !ok {
			t.Fatal("blendLayers() failed")
		}
		got := base.NRGBAAt(0, 0)
		if got != (color.NRGBA{B: 255, A: 255}) {
			t.Fatalf("pixel = %+v, want blue", got)
		}
	})

	t.Run("skips failed base layer", func(t *testing.T) {
		base, ok := blendLayers([][]byte{nil, blue})
		if !ok {
			t.Fatal("blendLayers() failed")
		}
		if got := base.NRGBAAt(0, 0); got != (color.NRGBA{B: 255, A: 255}) {
			t.Fatalf("pixel = %+v, want blue", got)
		}
	})

	t.Run("skips invalid layer", func(t *testing.T) {
		base, ok := blendLayers([][]byte{invalid, red})
		if !ok {
			t.Fatal("blendLayers() failed")
		}
		if got := base.NRGBAAt(0, 0); got != (color.NRGBA{R: 255, A: 255}) {
			t.Fatalf("pixel = %+v, want red", got)
		}
	})

	t.Run("skips failed overlay layer", func(t *testing.T) {
		base, ok := blendLayers([][]byte{red, nil, invalid})
		if !ok {
			t.Fatal("blendLayers() failed")
		}
		if got := base.NRGBAAt(0, 0); got != (color.NRGBA{R: 255, A: 255}) {
			t.Fatalf("pixel = %+v, want red", got)
		}
	})

	t.Run("fails only when every layer is unusable", func(t *testing.T) {
		if _, ok := blendLayers([][]byte{nil, invalid}); ok {
			t.Fatal("blendLayers() = true, want false")
		}
	})
}
