package controlhand

import "testing"

// A step knob goes a decade a notch, between a ten-millionth of the range
// and all of it, written to three figures.
func TestAStepKnobGoesADecadeANotch(t *testing.T) {
	if v := StepDecade(0.5, true, 0, 10); v != 5 {
		t.Errorf("0.5 up = %v", v)
	}
	if v := StepDecade(5, true, 0, 10); v != 10 {
		t.Errorf("5 up = %v, want held at the range", v)
	}
	if v := StepDecade(1e-6, false, 0, 10); v != 1e-6 {
		t.Errorf("1e-6 down = %v, want held at a ten-millionth", v)
	}
	if v := StepHeld(0.123456, 0, 10); v != 0.123 {
		t.Errorf("StepHeld = %v", v)
	}
	if d := StepKnobDeg(10, 0, 10); d != 135 {
		t.Errorf("the whole range points at %v", d)
	}
}
