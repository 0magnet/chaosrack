package rackcanvas

import (
	"image"
	"image/color"
	"math"

	"github.com/0magnet/chaosrack/pkg/rackpic"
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

// scaleNearest draws src stretched over r of dst, each pixel the nearest,
// only inside clip.
func scaleNearest(dst *image.RGBA, r image.Rectangle, src *image.RGBA, clip image.Rectangle) {
	vis := r.Intersect(dst.Rect).Intersect(clip)
	sw, sh := src.Rect.Dx(), src.Rect.Dy()
	if vis.Empty() || sw == 0 || sh == 0 {
		return
	}
	xs := make([]int, vis.Dx())
	for x := range xs {
		xs[x] = 4 * ((vis.Min.X - r.Min.X + x) * sw / r.Dx())
	}
	prev := -1
	for y := vis.Min.Y; y < vis.Max.Y; y++ {
		sy := (y - r.Min.Y) * sh / r.Dy()
		drow := dst.Pix[dst.PixOffset(vis.Min.X, y):dst.PixOffset(vis.Max.X, y)]
		if sy == prev {
			copy(drow, dst.Pix[dst.PixOffset(vis.Min.X, y-1):dst.PixOffset(vis.Max.X, y-1)])
			continue
		}
		prev = sy
		srow := src.Pix[src.PixOffset(src.Rect.Min.X, src.Rect.Min.Y+sy):]
		for x, sx := range xs {
			copy(drow[4*x:4*x+4], srow[sx:sx+4])
		}
	}
}

// disc fills the ellipse inscribed in r with c, inside clip, its edge
// blended by how much of each pixel it covers.
func disc(img *image.RGBA, r image.Rectangle, c color.RGBA, clip image.Rectangle) {
	vis := r.Intersect(clip).Intersect(img.Rect)
	if vis.Empty() {
		return
	}
	cx, cy := float64(r.Min.X+r.Max.X)/2, float64(r.Min.Y+r.Max.Y)/2
	rx, ry := float64(r.Dx())/2, float64(r.Dy())/2
	for y := vis.Min.Y; y < vis.Max.Y; y++ {
		dy := (float64(y) + 0.5 - cy) / ry
		for x := vis.Min.X; x < vis.Max.X; x++ {
			dx := (float64(x) + 0.5 - cx) / rx
			// About how far inside the edge, in pixels.
			in := (1 - math.Sqrt(dx*dx+dy*dy)) * min(rx, ry)
			if in <= -0.5 {
				continue
			}
			a := c.A
			if in < 0.5 {
				a = uint8(float64(a) * (in + 0.5))
			}
			blend(img, image.Rect(x, y, x+1, y+1), color.RGBA{c.R, c.G, c.B, a})
		}
	}
}

// imageOfScene is a rackpic.Image as RGBA, new each time as the canvas may
// still hold the last.
func imageOfScene(m *rackpic.Image) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, m.W, m.H))
	n := min(m.W*m.H, len(m.Px)/3)
	for i := range n {
		dst.Pix[4*i] = m.Px[3*i]
		dst.Pix[4*i+1] = m.Px[3*i+1]
		dst.Pix[4*i+2] = m.Px[3*i+2]
		dst.Pix[4*i+3] = 255
	}
	return dst
}
