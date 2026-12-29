package rackcanvas

import (
	"encoding/binary"
	"image"
	"image/color"
	"math"
	"runtime"
	"sync"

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

// scaleBilinear draws src stretched over r of dst, each pixel a blend of the
// four nearest, only inside clip: a picture drawn at half the pixels comes
// up soft rather than in blocks.
func scaleBilinear(dst *image.RGBA, r image.Rectangle, src *image.RGBA, clip image.Rectangle) {
	vis := r.Intersect(dst.Rect).Intersect(clip)
	sw, sh := src.Rect.Dx(), src.Rect.Dy()
	if vis.Empty() || sw < 2 || sh < 2 {
		scaleNearest(dst, r, src, clip)
		return
	}
	if dx, dy := r.Dx()-2*sw, r.Dy()-2*sh; dx >= 0 && dx <= 1 && dy >= 0 && dy <= 1 {
		scaleDouble(dst, r, src, vis)
		return
	}
	bilinearAnySize(dst, r, src, vis)
}

// bilinearAnySize is scaleBilinear for any sizes, inside vis.
func bilinearAnySize(dst *image.RGBA, r image.Rectangle, src *image.RGBA, vis image.Rectangle) {
	sw, sh := src.Rect.Dx(), src.Rect.Dy()
	// Each destination column's source column, as an index into a row of
	// three channels, and its weight in 1/256ths.
	cols, weights := make([]int, vis.Dx()), make([]int32, vis.Dx())
	for x := range cols {
		f := (float64(vis.Min.X-r.Min.X+x)+0.5)*float64(sw)/float64(r.Dx()) - 0.5
		fx := int(max(0, min(float64(sw-1)-1.0/256, f)) * 256)
		cols[x], weights[x] = 3*(fx>>8), int32(fx&0xff) //nolint:gosec // under 256
	}
	// A row blended between two source rows, then across.
	row := make([]int32, 3*sw)
	for y := vis.Min.Y; y < vis.Max.Y; y++ {
		f := (float64(y-r.Min.Y)+0.5)*float64(sh)/float64(r.Dy()) - 0.5
		fy := int(max(0, min(float64(sh-1)-1.0/256, f)) * 256)
		sy, wy := fy>>8, int32(fy&0xff) //nolint:gosec // under 256
		row0 := src.Pix[src.PixOffset(src.Rect.Min.X, src.Rect.Min.Y+sy):][:4*sw]
		row1 := src.Pix[src.PixOffset(src.Rect.Min.X, src.Rect.Min.Y+sy+1):][:4*sw]
		for i := range sw {
			a, b := row0[4*i:4*i+3:4*i+3], row1[4*i:4*i+3:4*i+3]
			o := row[3*i : 3*i+3 : 3*i+3]
			o[0] = int32(a[0])*(256-wy) + int32(b[0])*wy
			o[1] = int32(a[1])*(256-wy) + int32(b[1])*wy
			o[2] = int32(a[2])*(256-wy) + int32(b[2])*wy
		}
		drow := dst.Pix[dst.PixOffset(vis.Min.X, y):dst.PixOffset(vis.Max.X, y)]
		for x, c := range cols {
			wx := weights[x]
			p := row[c : c+6 : c+6]
			d := drow[4*x : 4*x+4 : 4*x+4]
			d[0] = uint8((p[0]*(256-wx) + p[3]*wx) >> 16) //nolint:gosec // a blend of bytes is a byte
			d[1] = uint8((p[1]*(256-wx) + p[4]*wx) >> 16) //nolint:gosec // a blend of bytes is a byte
			d[2] = uint8((p[2]*(256-wx) + p[5]*wx) >> 16) //nolint:gosec // a blend of bytes is a byte
			d[3] = 0xff
		}
	}
}

// scaleDouble is scaleBilinear for a src half of r, r perhaps a pixel more
// (that column or row repeats its neighbor), inside vis. The weights are
// fixed quarters, so a pixel's red and blue, and its green and alpha, are
// blended a pair at a time in one word: the model's scene every frame. Bands
// of rows go to goroutines of their own.
func scaleDouble(dst *image.RGBA, r image.Rectangle, src *image.RGBA, vis image.Rectangle) {
	const bandRows = 48
	bands := min(runtime.GOMAXPROCS(0), max(1, vis.Dy()/bandRows))
	if bands == 1 {
		scaleDoubleRows(dst, r, src, vis)
		return
	}
	var wg sync.WaitGroup
	for b := range bands {
		band := vis
		band.Min.Y = vis.Min.Y + vis.Dy()*b/bands
		band.Max.Y = vis.Min.Y + vis.Dy()*(b+1)/bands
		wg.Go(func() { scaleDoubleRows(dst, r, src, band) })
	}
	wg.Wait()
}

// scaleDoubleRows is scaleDouble for the rows of vis, on this goroutine.
func scaleDoubleRows(dst *image.RGBA, r image.Rectangle, src *image.RGBA, vis image.Rectangle) {
	sw, sh := src.Rect.Dx(), src.Rect.Dy()
	const lanes = 0x00ff00ff
	// Each source row's pixels as two lane words, three of one row and one
	// of its neighbor's, with the edge pixel repeated on each side so pixel
	// i's neighbors are always i-1 and i+1 of the padded row.
	rb, ga := make([]uint32, sw+2), make([]uint32, sw+2)
	// The whole doubled row, r's width, of which vis's columns are copied.
	line := make([]byte, 4*r.Dx())
	for y := vis.Min.Y; y < vis.Max.Y; y++ {
		v := min(y-r.Min.Y, 2*sh-1)
		sy, near := v/2, v/2-1
		if v%2 == 1 {
			near = sy + 1
		}
		near = max(0, min(sh-1, near))
		row := src.Pix[src.PixOffset(src.Rect.Min.X, src.Rect.Min.Y+sy):][:4*sw]
		other := src.Pix[src.PixOffset(src.Rect.Min.X, src.Rect.Min.Y+near):][:4*sw]
		for i := range sw {
			a := binary.LittleEndian.Uint32(row[4*i:])
			b := binary.LittleEndian.Uint32(other[4*i:])
			rb[i+1] = 3*(a&lanes) + b&lanes
			ga[i+1] = 3*(a>>8&lanes) + b>>8&lanes
		}
		rb[0], ga[0], rb[sw+1], ga[sw+1] = rb[1], ga[1], rb[sw], ga[sw]
		for i := range sw {
			r3, g3 := 3*rb[i+1], 3*ga[i+1]
			left := (r3+rb[i])>>4&lanes | ((g3+ga[i])>>4&lanes)<<8 | 0xff000000
			right := (r3+rb[i+2])>>4&lanes | ((g3+ga[i+2])>>4&lanes)<<8 | 0xff000000
			binary.LittleEndian.PutUint32(line[8*i:], left)
			binary.LittleEndian.PutUint32(line[8*i+4:], right)
		}
		if r.Dx() > 2*sw {
			copy(line[8*sw:], line[8*sw-4:8*sw])
		}
		copy(dst.Pix[dst.PixOffset(vis.Min.X, y):dst.PixOffset(vis.Max.X, y)], line[4*(vis.Min.X-r.Min.X):])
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
func imageOfScene(m *rackpic.Image) *image.RGBA { return imageOfSceneInto(nil, m) }

// imageOfSceneInto is imageOfScene in dst, where that is an image of its size.
func imageOfSceneInto(dst *image.RGBA, m *rackpic.Image) *image.RGBA {
	if r := image.Rect(0, 0, m.W, m.H); dst == nil || dst.Rect != r {
		dst = image.NewRGBA(r)
	}
	n := min(m.W*m.H, len(m.Px)/3)
	for i := range n {
		to, from := dst.Pix[4*i:4*i+4:4*i+4], m.Px[3*i:3*i+3:3*i+3]
		to[0], to[1], to[2], to[3] = from[0], from[1], from[2], 255
	}
	return dst
}

// fillCover lays c over the box from x0, y0 to x1, y1 in fractions of a
// pixel, each pixel in the share of it the box covers, as a browser draws
// a small square off the pixel grid.
func fillCover(img *image.RGBA, x0, y0, x1, y1 float64, c color.RGBA, clip image.Rectangle) {
	box := image.Rect(int(math.Floor(x0)), int(math.Floor(y0)), int(math.Ceil(x1)), int(math.Ceil(y1))).Intersect(clip).Intersect(img.Rect)
	for y := box.Min.Y; y < box.Max.Y; y++ {
		cy := min(y1, float64(y+1)) - max(y0, float64(y))
		for x := box.Min.X; x < box.Max.X; x++ {
			cover := cy * (min(x1, float64(x+1)) - max(x0, float64(x)))
			if cover <= 0 {
				continue
			}
			blend(img, image.Rect(x, y, x+1, y+1), color.RGBA{c.R, c.G, c.B, uint8(math.Round(float64(c.A) * min(1, cover)))})
		}
	}
}
