package rasterview

import (
	"image"
	"math"
)

// Cut is a plane parallel to the screen that a View draws one side of, as the
// page's uSplitSide and uSplitZ do. The zero Cut leaves nothing out.
type Cut struct {
	// Side is 1 for what is nearer the viewer than the plane, -1 for the rest
	// and 0 for all of it.
	Side int
	// Z is how far the plane comes toward the viewer, in the model's units.
	Z float64
	// eye is as near the viewer as anything is drawn, 0 for no end to it.
	eye float64
}

// Keeps reports whether what is at depth z is drawn.
func (c Cut) Keeps(z float64) bool {
	return (c.eye == 0 || z < c.eye) && (c.Side == 0 || (z >= c.Z) == (c.Side > 0))
}

// span is the part of a line from depth a to depth b that is drawn, as shares
// of it.
func (c Cut) span(a, b float64) (t0, t1 float64, ok bool) {
	if c.Side == 0 && c.eye == 0 {
		return 0, 1, true
	}
	if math.IsNaN(a) || math.IsNaN(b) {
		return 0, 0, false
	}
	low, high := math.Inf(-1), math.Inf(1)
	if c.eye != 0 {
		high = c.eye
	}
	switch {
	case c.Side > 0:
		low = c.Z
	case c.Side < 0:
		high = min(high, c.Z)
	}
	if a == b {
		return 0, 1, c.Keeps(a)
	}
	from, to := (low-a)/(b-a), (high-a)/(b-a)
	t0, t1 = max(0, min(from, to)), min(1, max(from, to))
	return t0, t1, t0 < t1
}

// meshCorner is a corner of a triangle in the frame: x, y, depth, u and v.
type meshCorner [5]float64

// triangle appends the part of tri that is drawn, as triangles.
func (c Cut) triangle(dst []meshCorner, tri [3]meshCorner) []meshCorner {
	if c.Side == 0 {
		return append(dst, tri[:]...)
	}
	var poly [4]meshCorner
	n := 0
	for i, a := range tri {
		b := tri[(i+1)%3]
		if c.Keeps(a[2]) {
			poly[n] = a
			n++
		}
		if c.Keeps(a[2]) != c.Keeps(b[2]) {
			t := (c.Z - a[2]) / (b[2] - a[2])
			for k := range a {
				poly[n][k] = a[k] + t*(b[k]-a[k])
			}
			n++
		}
	}
	for i := 2; i < n; i++ {
		dst = append(dst, poly[0], poly[i-1], poly[i])
	}
	return dst
}

// Crossings hands mark each place, 0 to 1 over a frame of size from its top left, where
// what v draws of vertices crosses the plane z: a line where its ends lie either side of
// it, and one of v.Points within near of it.
func (v View) Crossings(size image.Point, vertices []float32, indices []uint16, z, near float64, mark func(x, y float32)) {
	n := len(vertices) / 3
	maxLen := 0.0
	for i := range n {
		x, y, z := float64(vertices[3*i]), float64(vertices[3*i+1]), float64(vertices[3*i+2])
		maxLen = max(maxLen, math.Sqrt(x*x+y*y+z*z))
	}
	if maxLen == 0 || size.X <= 0 || size.Y <= 0 {
		return
	}
	p := v.projector(size.X, size.Y, maxLen)
	at := func(i int) (x, y, depth float64) {
		return p.at(float64(vertices[3*i]), float64(vertices[3*i+1]), float64(vertices[3*i+2]))
	}
	put := func(x, y float64) { mark(float32(x/float64(size.X)), float32(y/float64(size.Y))) }
	if indices == nil {
		for i := max(v.Points[0], 0); i < min(v.Points[1], n); i++ {
			if x, y, d := at(i); math.Abs(d-z) < near {
				put(x, y)
			}
		}
		return
	}
	last, lx, ly, ld := -1, 0.0, 0.0, 0.0
	for k := 0; k+1 < len(indices); k += 2 {
		a, b := int(indices[k]), int(indices[k+1])
		if a >= n || b >= n {
			continue
		}
		if a != last { // a path's lines share their ends
			lx, ly, ld = at(a)
		}
		x, y, d := at(b)
		if (ld < z) != (d < z) {
			t := (z - ld) / (d - ld)
			put(lx+t*(x-lx), ly+t*(y-ly))
		}
		last, lx, ly, ld = b, x, y, d
	}
}
