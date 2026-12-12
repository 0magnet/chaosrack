package rackcanvas

import "testing"

// An address's first number is its bay.
func TestAnAddressSaysItsBay(t *testing.T) {
	for loc, want := range map[string]int{"1.3.2": 1, "12.1.1a": 12, "": 0, "x.1": 0} {
		if got := bayOf(loc); got != want {
			t.Errorf("bayOf(%q) = %d, want %d", loc, got, want)
		}
	}
}

// The View module's position knobs turn a whole way round; the rest 270°.
func TestAKnobSweepsAsThePagesDoes(t *testing.T) {
	if knobSweepDeg("pan-x") != 360 || knobSweepDeg("globe-lat") != 270 {
		t.Error("the sweeps are not the page's")
	}
}
