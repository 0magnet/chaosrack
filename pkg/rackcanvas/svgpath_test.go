package rackcanvas

import (
	"math"
	"testing"
)

// The commands that the waves round a selector are drawn with come out as points of
// their line, and a path with any other is none.
func TestSVGPathPoints(t *testing.T) {
	for _, c := range []struct {
		d     string
		n     int
		at    int
		point [2]float64
	}{
		{"M2,10 L2,3 L8.5,3", 3, 2, [2]float64{8.5, 3}},
		{"M1,6 C3.2,1 5.8,1 8,6", 9, 4, [2]float64{4.5, 2.25}},
		{"M1,7 C3,2 4,10 6,5 S9,2 11,7", 17, 16, [2]float64{11, 7}},
		{"M6,8 Q9,11 12,8 L13,8", 10, 4, [2]float64{9, 9.5}},
	} {
		got := svgPathPoints(c.d)
		if len(got) != c.n {
			t.Fatalf("%s: %d points, want %d: %v", c.d, len(got), c.n, got)
		}
		if p := got[c.at]; math.Hypot(p[0]-c.point[0], p[1]-c.point[1]) > 1e-9 {
			t.Errorf("%s: point %d is %v, want %v", c.d, c.at, p, c.point)
		}
	}
	for _, d := range []string{"M1,1 A2,2 0 0 1 5,5", "C1,1 2,2 3,3", "M1"} {
		if got := svgPathPoints(d); got != nil {
			t.Errorf("%s: %v, want none", d, got)
		}
	}
}
