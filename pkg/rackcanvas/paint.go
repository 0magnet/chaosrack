package rackcanvas

import (
	"image"
	"image/color"
)

// fill paints r of img in c, opaque or blended over what is there.
func fill(img *image.RGBA, r image.Rectangle, c color.RGBA) {
	r = r.Intersect(img.Rect)
	if r.Empty() {
		return
	}
	if c.A != 0xff {
		blend(img, r, c)
		return
	}
	row := img.Pix[img.PixOffset(r.Min.X, r.Min.Y):img.PixOffset(r.Max.X, r.Min.Y)]
	for i := 0; i < len(row); i += 4 {
		row[i], row[i+1], row[i+2], row[i+3] = c.R, c.G, c.B, 0xff
	}
	for y := r.Min.Y + 1; y < r.Max.Y; y++ {
		copy(img.Pix[img.PixOffset(r.Min.X, y):img.PixOffset(r.Max.X, y)], row)
	}
}

// blend lays c, straight alpha, over r of img.
func blend(img *image.RGBA, r image.Rectangle, c color.RGBA) {
	a := uint32(c.A)
	k := 0xff - a
	sr, sg, sb := uint32(c.R)*a, uint32(c.G)*a, uint32(c.B)*a
	for y := r.Min.Y; y < r.Max.Y; y++ {
		px := img.Pix[img.PixOffset(r.Min.X, y):img.PixOffset(r.Max.X, y)]
		for i := 0; i < len(px); i += 4 {
			px[i] = uint8((sr + uint32(px[i])*k + 0x7f) / 0xff)     //nolint:gosec // at most 255
			px[i+1] = uint8((sg + uint32(px[i+1])*k + 0x7f) / 0xff) //nolint:gosec // as above
			px[i+2] = uint8((sb + uint32(px[i+2])*k + 0x7f) / 0xff) //nolint:gosec // as above
		}
	}
}

// frame outlines r, w pixels wide inside it, in c, inside clip.
func frame(img *image.RGBA, r image.Rectangle, w int, c color.RGBA, clip image.Rectangle) {
	for _, side := range []image.Rectangle{
		image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+w),
		image.Rect(r.Min.X, r.Max.Y-w, r.Max.X, r.Max.Y),
		image.Rect(r.Min.X, r.Min.Y+w, r.Min.X+w, r.Max.Y-w),
		image.Rect(r.Max.X-w, r.Min.Y+w, r.Max.X, r.Max.Y-w),
	} {
		fill(img, side.Intersect(clip), c)
	}
}

// scaleNearest draws src stretched over r of dst, each pixel the nearest.
func scaleNearest(dst *image.RGBA, r image.Rectangle, src *image.RGBA) {
	r = r.Intersect(dst.Rect)
	sw, sh := src.Rect.Dx(), src.Rect.Dy()
	if r.Empty() || sw == 0 || sh == 0 {
		return
	}
	xs := make([]int, r.Dx())
	for x := range xs {
		xs[x] = 4 * (x * sw / r.Dx())
	}
	for y := range r.Dy() {
		sy := y * sh / r.Dy()
		srow := src.Pix[src.PixOffset(src.Rect.Min.X, src.Rect.Min.Y+sy):]
		drow := dst.Pix[dst.PixOffset(r.Min.X, r.Min.Y+y):dst.PixOffset(r.Max.X, r.Min.Y+y)]
		if y > 0 && sy == (y-1)*sh/r.Dy() {
			copy(drow, dst.Pix[dst.PixOffset(r.Min.X, r.Min.Y+y-1):dst.PixOffset(r.Max.X, r.Min.Y+y-1)])
			continue
		}
		for x, sx := range xs {
			copy(drow[4*x:4*x+4], srow[sx:sx+4])
		}
	}
}
