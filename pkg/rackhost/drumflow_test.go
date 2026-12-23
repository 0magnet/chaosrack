package rackhost

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/drumkit"
)

// The model's flow plays the Drums only once it is asked to, and rests for a
// model that is no flow.
func TestDrumFlowIsOffUntilAsked(t *testing.T) {
	o := chordRack(t, "lorenz")
	loud := func() float64 {
		var peak float64
		for end := o.FrameTime() + 4; o.FrameTime() < end; {
			_, l, _, err := o.Frame(48, 48, nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			for _, v := range l {
				peak = max(peak, float64(v), -float64(v))
			}
		}
		return peak
	}
	if p := loud(); p != 0 {
		t.Errorf("at rest the rack sounds at %v", p)
	}
	set(t, o.r, drumkit.FlowID, "240")
	if p := loud(); p < 0.05 {
		t.Errorf("asked for, the flow plays at %v", p)
	}
	set(t, o.r, o.r.selector, "gyroid")
	loud()
	if p := loud(); p != 0 {
		t.Errorf("the Gyroid plays the Drums at %v", p)
	}
}
