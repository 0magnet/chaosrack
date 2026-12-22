package keysynth

import (
	"math"
	"testing"
)

// Each shape starts and turns where a browser's oscillator does.
func TestLFOWave(t *testing.T) {
	for _, c := range []struct {
		shape string
		want  [4]float64 // at phases 0.1, 0.25, 0.6 and 0.75
	}{
		{"sine", [4]float64{math.Sin(0.2 * math.Pi), 1, -math.Sin(0.2 * math.Pi), -1}},
		{"triangle", [4]float64{0.4, 1, -0.4, -1}},
		{"square", [4]float64{1, 1, -1, -1}},
		{"sawtooth", [4]float64{0.2, 0.5, -0.8, -0.5}},
	} {
		for i, ph := range []float64{0.1, 0.25, 0.6, 0.75} {
			if got := (LFO{Shape: c.shape}).Wave(ph); math.Abs(got-c.want[i]) > 1e-9 {
				t.Errorf("%s at %v is %v, want %v", c.shape, ph, got, c.want[i])
			}
		}
	}
}

// The level swings between full and what the depth leaves, never louder.
func TestLFOGain(t *testing.T) {
	l := LFO{Depth: 0.6}
	if l.Gain(1) != 1 || math.Abs(l.Gain(-1)-0.4) > 1e-12 {
		t.Errorf("the level swings from %v to %v, want 1 to 0.4", l.Gain(1), l.Gain(-1))
	}
	if (LFO{Dest: LFODestPitch}).Moves(LFODestPitch) {
		t.Error("an LFO of no depth moves the pitch")
	}
}
