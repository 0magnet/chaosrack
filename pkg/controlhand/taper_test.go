package controlhand

import (
	"math"
	"testing"
)

// A bent knob still reaches both ends, and its turn and value undo each other,
// so no value is moved by being shown on it.
func TestABentKnobGivesBackItsValue(t *testing.T) {
	for _, taper := range []float64{1, 2, 3} {
		for _, r := range [][2]float64{{0, 1}, {0.05, 10}, {1, 2000}} {
			for i := range 101 {
				v := r[0] + (r[1]-r[0])*float64(i)/100
				if got := ValueAt(taper, TurnOf(taper, v, r[0], r[1]), r[0], r[1]); math.Abs(got-v) > 1e-9*(r[1]-r[0]) {
					t.Errorf("taper %g over %v: %g comes back as %g", taper, r, v, got)
				}
			}
			if ValueAt(taper, 0, r[0], r[1]) != r[0] || ValueAt(taper, 1, r[0], r[1]) != r[1] {
				t.Errorf("taper %g misses an end of %v", taper, r)
			}
		}
	}
	if TurnOf(3, 5, 5, 5) != 0 {
		t.Error("a knob with no range is not at its left stop")
	}
}
