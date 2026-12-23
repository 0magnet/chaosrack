package beampath

import (
	"math"
	"testing"
)

func TestCycle(t *testing.T) {
	c := Cycle{Places: []Point{{1, 5}, {3, 5}, {5, 6}, {3, 5}}}.Fitted()
	for _, w := range []struct{ part, x float64 }{{0, -1}, {0.125, -0.5}, {0.5, 1}, {0.75, 0}, {0.875, -0.5}} {
		if got := c.At(w.part)[0]; math.Abs(got-w.x) > 1e-12 {
			t.Errorf("%v of the way round it is at %v, want %v", w.part, got, w.x)
		}
	}
	if y := c.At(0.5)[1]; math.Abs(y-0.25) > 1e-12 {
		t.Errorf("the lesser swing reaches %v, want a quarter of the greater", y)
	}
	if got := (Cycle{}).Fitted().At(0.5); got != (Point{}) {
		t.Errorf("no cycle is at %v", got)
	}
}
