package catalog

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"math"
)

// PlaceholderWidth is the width of the inlined placeholder in pixels. The browser
// upscales it with smoothing, which gives the blurred look without a CSS filter.
const PlaceholderWidth = 10

// Placeholder box-averages img down to PlaceholderWidth pixels wide and returns an
// opaque PNG as a data URI. ok is false when the image has any transparency (a
// blurred backdrop would show through the photo) or is empty.
func Placeholder(img image.Image) (uri string, ok bool) {
	b := img.Bounds()
	if b.Dx() == 0 || b.Dy() == 0 {
		return "", false
	}
	w := min(PlaceholderWidth, b.Dx())
	h := max(1, int(math.Round(float64(w)*float64(b.Dy())/float64(b.Dx()))))
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		y0, y1 := b.Min.Y+y*b.Dy()/h, b.Min.Y+(y+1)*b.Dy()/h
		for x := 0; x < w; x++ {
			x0, x1 := b.Min.X+x*b.Dx()/w, b.Min.X+(x+1)*b.Dx()/w
			var r, g, bl, n uint64
			for sy := y0; sy < max(y1, y0+1); sy++ {
				for sx := x0; sx < max(x1, x0+1); sx++ {
					cr, cg, cb, ca := img.At(sx, sy).RGBA()
					if ca != 0xffff {
						return "", false
					}
					r, g, bl, n = r+uint64(cr), g+uint64(cg), bl+uint64(cb), n+1
				}
			}
			i := out.PixOffset(x, y)
			out.Pix[i], out.Pix[i+1], out.Pix[i+2], out.Pix[i+3] =
				uint8(r/n>>8), uint8(g/n>>8), uint8(bl/n>>8), 0xff
		}
	}
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&buf, out); err != nil {
		return "", false
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), true
}

// RatioMatches reports whether a thumbnail of tw×th has the aspect ratio of an
// original ow×oh, allowing for Commons rounding the thumbnail height.
func RatioMatches(tw, th, ow, oh int) bool {
	if tw == 0 || ow == 0 || oh == 0 {
		return false
	}
	want := float64(tw) * float64(oh) / float64(ow)
	return math.Abs(float64(th)-want) <= 1.0
}
