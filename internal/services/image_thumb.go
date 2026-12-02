package services

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"

	// 只注册能解码的格式；webp 需要额外依赖，遇到就回退原图
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
)

// 缩略图长边。
//
// 列表里的格子是 40~112 逻辑像素，手机上按 3x 算也只要 336px，400 足够，
// 再大只是浪费流量。主意是「一张小票从 2MB 降到几十 KB」，别指望它当大图看。
const attachmentThumbSide = 400

// thumbJPEGQuality 缩略图质量：肉眼够用，体积可控
const thumbJPEGQuality = 82

// makeThumbnail 把原图缩到长边 maxSide 的 JPEG。
//
// 返回 ok=false 表示这张图没法生成缩略图（解码失败 / 本来就是小图），
// 调用方应当回退到原图——宁可慢一点，也别让图变成破图。
func makeThumbnail(data []byte, maxSide int) ([]byte, bool) {
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, false
	}
	bounds := src.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width <= 0 || height <= 0 {
		return nil, false
	}
	// 已经比缩略图还小：不放大，也不重编码（重编码只会更糊）
	if width <= maxSide && height <= maxSide {
		return nil, false
	}

	dstW, dstH := fitWithin(width, height, maxSide)
	dst := resizeArea(src, dstW, dstH)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: thumbJPEGQuality}); err != nil {
		return nil, false
	}
	return buf.Bytes(), true
}

// fitWithin 等比缩放到长边 = maxSide
func fitWithin(width, height, maxSide int) (int, int) {
	if width >= height {
		h := height * maxSide / width
		if h < 1 {
			h = 1
		}
		return maxSide, h
	}
	w := width * maxSide / height
	if w < 1 {
		w = 1
	}
	return w, maxSide
}

// resizeArea 区域平均缩放（每个目标像素取源像素块的均值）
//
// 没用 golang.org/x/image 是为了不加依赖：缩略图这个尺寸，区域平均的质量
// 和 CatmullRom 的差别肉眼看不出来，而代码只有几十行。
func resizeArea(src image.Image, dstW, dstH int) *image.RGBA {
	sb := src.Bounds()
	srcW, srcH := sb.Dx(), sb.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))

	for y := 0; y < dstH; y++ {
		y0 := sb.Min.Y + y*srcH/dstH
		y1 := sb.Min.Y + (y+1)*srcH/dstH
		if y1 <= y0 {
			y1 = y0 + 1
		}
		for x := 0; x < dstW; x++ {
			x0 := sb.Min.X + x*srcW/dstW
			x1 := sb.Min.X + (x+1)*srcW/dstW
			if x1 <= x0 {
				x1 = x0 + 1
			}

			var r, g, b, a uint64
			var n uint64
			for sy := y0; sy < y1; sy++ {
				for sx := x0; sx < x1; sx++ {
					cr, cg, cb, ca := src.At(sx, sy).RGBA()
					r += uint64(cr)
					g += uint64(cg)
					b += uint64(cb)
					a += uint64(ca)
					n++
				}
			}
			if n == 0 {
				continue
			}
			dst.SetRGBA(x, y, color.RGBA{
				R: uint8(r / n >> 8),
				G: uint8(g / n >> 8),
				B: uint8(b / n >> 8),
				A: uint8(a / n >> 8),
			})
		}
	}
	return dst
}
