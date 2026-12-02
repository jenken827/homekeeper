package services

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

// 造一张 w×h 的 PNG（渐变，避免全同色掩盖缩放错误）
func makeTestPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x * 255 / w), G: uint8(y * 255 / h), B: 120, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestMakeThumbnail(t *testing.T) {
	original := makeTestPNG(t, 1600, 1200)
	thumb, ok := makeThumbnail(original, attachmentThumbSide)
	if !ok {
		t.Fatal("1600x1200 应该能生成缩略图")
	}
	if len(thumb) >= len(original) {
		t.Fatalf("缩略图没变小: %d vs %d", len(thumb), len(original))
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(thumb))
	if err != nil {
		t.Fatalf("缩略图解不开: %v", err)
	}
	if format != "jpeg" {
		t.Fatalf("缩略图应当是 jpeg，实际 %s", format)
	}
	if cfg.Width != attachmentThumbSide || cfg.Height != attachmentThumbSide*3/4 {
		t.Fatalf("尺寸不对: %dx%d", cfg.Width, cfg.Height)
	}
}

func TestMakeThumbnailSkipsSmallImages(t *testing.T) {
	small := makeTestPNG(t, 120, 90)
	if _, ok := makeThumbnail(small, attachmentThumbSide); ok {
		t.Fatal("比缩略图还小的图不该放大")
	}
}
