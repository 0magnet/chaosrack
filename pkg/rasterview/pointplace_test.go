package rasterview

import (
	"math"
	"testing"
)

func TestPointAtUndoesPointPlace(t *testing.T) {
	for _, dist := range []float64{0, 9} {
		v := View{AngleX: 0.4, AngleY: -1.1, AngleZ: 2.3, Dist: dist, PanX: 0.2, PanY: -0.1, PixelAspect: 0.5}
		want := [3]float64{1.2, -0.7, 0.9}
		x, y, near := v.PointPlace(want, 640, 360, 3)
		got := v.PointAt(x, y, near, 640, 360, 3)
		for a := range 3 {
			if math.Abs(got[a]-want[a]) > 1e-9 {
				t.Errorf("distance %v: %v came back as %v", dist, want, got)
			}
		}
	}
}
