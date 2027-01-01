package attractor

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/controlhand"
)

// The View's knobs on the layer inside reach both ends of what they turn, stand at the top
// at its default and come back to where they were put.
func TestLayerKnobsTurnOnceRound(t *testing.T) {
	for _, k := range LayerKnobs {
		c := moduleInside.control(k.Of)
		for deg, want := range map[float64]float64{-180: c.Min, 0: c.Def, 180: c.Max} {
			if v := k.Value(deg); math.Abs(v-want) > 0.05 {
				t.Errorf("%s at %v° is %v, want %v", k.ID, deg, v, want)
			}
			if at := k.Turned(want); math.Abs(at-deg) > 0.05 {
				t.Errorf("%s with %v stands at %v°, want %v°", k.ID, want, at, deg)
			}
		}
		last := math.Inf(-1)
		for deg := -180.0; deg <= 180; deg += 5 {
			v := k.Value(deg)
			if v <= last {
				t.Errorf("%s: %v at %v° is not over %v", k.ID, v, deg, last)
			}
			last = v
			if back := k.Turned(v); math.Abs(back-deg) > 0.6 {
				t.Errorf("%s: %v° came back as %v°", k.ID, deg, back)
			}
		}
		if controlhand.SweepDeg(k.ID) != 360 {
			t.Errorf("%s does not turn as its degree dial says", k.ID)
		}
	}
}
