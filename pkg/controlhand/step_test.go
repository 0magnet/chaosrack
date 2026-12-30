package controlhand

import "testing"

// A step's readout has the same digits with its point in the same place whatever the
// step, and moves the point only for one too fine to read otherwise.
func TestAStepsReadoutKeepsItsPlaces(t *testing.T) {
	for _, c := range []struct {
		v, lo, hi float64
		want      string
	}{
		{10, -10, 10, "10.00000"}, {1, -10, 10, "01.00000"}, {0.1, -10, 10, "00.10000"}, {0.05, -10, 10, "00.05000"},
		{0.00001, -10, 10, "00.00001"}, {0.000002, -10, 10, "0.000002"},
		{1000, 1000, 500000, "001000.0"}, {0.1, 1000, 500000, "000000.1"}, {0.05, 1000, 500000, "00000.05"},
		{0.000005, 0, 0.0001, "0.000005"}, {0.01, 0, 1, "0.010000"}, {1, 0, 1, "1.000000"},
		{2. / 9, -8, 8, "00.22222"},
	} {
		if got := StepReading(c.v, c.lo, c.hi); got != c.want {
			t.Errorf("a step of %v over %v to %v reads %q, want %q", c.v, c.lo, c.hi, got, c.want)
		}
	}
	for _, r := range [][2]float64{{0, 1}, {0, 0.0001}, {-180, 180}, {1000, 500000}} {
		for v := r[1] - r[0]; ; v = StepDecade(v, false, r[0], r[1]) {
			if got := StepReading(v, r[0], r[1]); len(got) != StepPlaces+1 || StepReading(v, r[0], r[1]) == StepReading(0, r[0], r[1]) && v > StepDecade(v, false, r[0], r[1]) {
				t.Errorf("a step of %v over %v reads %q", v, r, got)
			}
			if v == StepDecade(v, false, r[0], r[1]) {
				break
			}
		}
	}
}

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
