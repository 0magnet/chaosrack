package rasterview

import "math"

// Cut is a plane parallel to the screen that a View draws one side of, as the
// page's uSplitSide and uSplitZ do. The zero Cut leaves nothing out.
type Cut struct {
	// Side is 1 for what is nearer the viewer than the plane, -1 for the rest
	// and 0 for all of it.
	Side int
	// Z is how far the plane comes toward the viewer, in the model's units.
	Z float64
}

// Keeps reports whether what is at depth z is drawn.
func (c Cut) Keeps(z float64) bool { return c.Side == 0 || (z >= c.Z) == (c.Side > 0) }

// span is the part of a line from depth a to depth b that is drawn, as shares
// of it.
func (c Cut) span(a, b float64) (t0, t1 float64, ok bool) {
	ka, kb := c.Keeps(a), c.Keeps(b)
	switch {
	case ka && kb:
		return 0, 1, true
	case !ka && !kb || math.IsNaN(a) || math.IsNaN(b):
		return 0, 0, false
	case ka:
		return 0, (c.Z - a) / (b - a), true
	}
	return (c.Z - a) / (b - a), 1, true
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
