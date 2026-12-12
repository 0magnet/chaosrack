package rasterview

import (
	"image"
	"math"
	"slices"
)

// Lines are the segments and points a View records instead of drawing them
// (View.Record), for a GPU to draw at the frame's full size. Each vertex is
// five numbers: x and y in the frame's pixels, then red, green and blue.
type Lines struct {
	// Size is the frame the vertices are placed in.
	Size image.Point
	// Segments are pairs of vertices, a line between each pair.
	Segments []float32
	// Points are vertices each drawn as a point.
	Points []float32
	// Width is how many pixels across a line or point is: the widest
	// recorded.
	Width int
	// Halo draws each line with a dim glow round it, as the page's XY scope
	// draws its beam.
	Halo bool
}

// LinesVertex is how many numbers a vertex of Lines takes.
const LinesVertex = 5

// Reset empties l for another frame, keeping its storage.
func (l *Lines) Reset() {
	*l = Lines{Segments: l.Segments[:0], Points: l.Points[:0]}
}

// record adds the segments of indices, and points Points[0] up to
// Points[1] when there are no indices, at the frame positions px, py in
// colors cr: the part of each segment in the frame, as Render steps it.
func (v View) record(size image.Point, px, py []float64, cr [][3]float32, indices []uint16) {
	l := v.Record
	l.Size = size
	l.Width = max(l.Width, v.LineWidth, 1)
	n := len(px)
	brush := float64(max(v.LineWidth, 1))
	// Room for every segment, so appending never copies what is recorded.
	l.Segments = slices.Grow(l.Segments, len(indices)/2*2*LinesVertex)
	vertex := func(dst []float32, x, y float64, c [3]float32) []float32 {
		return append(dst, float32(x), float32(y), clamp01(c[0]), clamp01(c[1]), clamp01(c[2]))
	}
	for i := 0; i+1 < len(indices); i += 2 {
		a, b := int(indices[i]), int(indices[i+1])
		if a >= n || b >= n {
			continue
		}
		dx, dy := px[b]-px[a], py[b]-py[a]
		if within(px[a], py[a], brush, size) && within(px[b], py[b], brush, size) {
			l.Segments = vertex(l.Segments, px[a], py[a], cr[a])
			l.Segments = vertex(l.Segments, px[b], py[b], cr[b])
			continue
		}
		t0, t1, ok := clipSegment(px[a], py[a], dx, dy, -brush, -brush, float64(size.X)+brush, float64(size.Y)+brush)
		if !ok {
			continue
		}
		var c0, c1 [3]float32
		for k := range 3 {
			c0[k] = cr[a][k] + float32(t0)*(cr[b][k]-cr[a][k])
			c1[k] = cr[a][k] + float32(t1)*(cr[b][k]-cr[a][k])
		}
		l.Segments = vertex(l.Segments, px[a]+dx*t0, py[a]+dy*t0, c0)
		l.Segments = vertex(l.Segments, px[a]+dx*t1, py[a]+dy*t1, c1)
	}
	if indices == nil {
		for i := max(v.Points[0], 0); i < min(v.Points[1], n); i++ {
			if math.IsNaN(px[i]) || math.IsNaN(py[i]) || px[i] < -brush || py[i] < -brush || px[i] > float64(size.X)+brush || py[i] > float64(size.Y)+brush {
				continue
			}
			l.Points = vertex(l.Points, px[i], py[i], cr[i])
		}
	}
}

// Raster draws l into dst on the CPU, its frame scaled by k with its top
// left at at, one pixel across: a small copy, as for a monitor.
func (l *Lines) Raster(dst *image.RGBA, k float64, at image.Point) {
	b := dst.Bounds()
	set := func(x, y float64, c []float32) {
		ix, iy := int(x*k)+at.X, int(y*k)+at.Y
		if ix < b.Min.X || iy < b.Min.Y || ix >= b.Max.X || iy >= b.Max.Y {
			return
		}
		o := dst.PixOffset(ix, iy)
		dst.Pix[o], dst.Pix[o+1], dst.Pix[o+2], dst.Pix[o+3] = uint8(c[0]*255), uint8(c[1]*255), uint8(c[2]*255), 255
	}
	const n = LinesVertex
	for i := 0; i+2*n <= len(l.Segments); i += 2 * n {
		a, e := l.Segments[i:i+n], l.Segments[i+n:i+2*n]
		dx, dy := float64(e[0]-a[0]), float64(e[1]-a[1])
		// Comparisons, not math.Max or max: calls per segment under wasm.
		ax, ay := dx, dy
		if ax < 0 {
			ax = -ax
		}
		if ay < 0 {
			ay = -ay
		}
		longest := ax
		if ay > ax {
			longest = ay
		}
		steps := int(longest*k) + 1
		// A strip's segment starts where the last one ended: that pixel is set.
		from := 0
		if i > 0 && [n]float32(a) == [n]float32(l.Segments[i-n:i]) {
			from = 1
		}
		var c [3]float32
		for s := from; s <= steps; s++ {
			t := float32(s) / float32(steps)
			for j := range 3 {
				c[j] = a[2+j] + t*(e[2+j]-a[2+j])
			}
			set(float64(a[0])+dx*float64(t), float64(a[1])+dy*float64(t), c[:])
		}
	}
	for i := 0; i+n <= len(l.Points); i += n {
		p := l.Points[i : i+n]
		set(float64(p[0]), float64(p[1]), p[2:5])
	}
}

// within reports whether x, y is in a frame size pixels, widened by brush on
// every side; never for NaN.
func within(x, y, brush float64, size image.Point) bool {
	return x >= -brush && y >= -brush && x <= float64(size.X)+brush && y <= float64(size.Y)+brush
}
