package keysynth

import (
	"math"
	"slices"
	"testing"
)

func TestNotesFollowTheTempo(t *testing.T) {
	c := Clock{BPM: 120, PerBar: 3}
	for note, want := range map[string]float64{"": 5, "bar": 2.0 / 3, "4bar": 1.0 / 6, "4": 2, "8t": 6, "16": 8} {
		if got := (LFO{Rate: 5, Note: note}).Hertz(c); math.Abs(got-want) > 1e-12 {
			t.Errorf("an LFO of %q goes at %v, not %v", note, got, want)
		}
	}
	for note, want := range map[string]float64{"": 0.3, "4": 0.5, "8d": 0.375, "8": 0.25, "16": 0.125} {
		if got := (Room{Time: 0.3, Note: note}).On(c).Time; math.Abs(got-want) > 1e-12 {
			t.Errorf("an echo of %q takes %v, not %v", note, got, want)
		}
	}
	for _, n := range slices.Concat(LFONotes[1:], EchoNotes[1:]) {
		if c.noteBeats(n) <= 0 {
			t.Errorf("no length for %q", n)
		}
	}
}

// TestAnLFOCatchesTheClock has one start half a cycle off, and be with the
// clock within two cycles, never faster than the bend that takes.
func TestAnLFOCatchesTheClock(t *testing.T) {
	l, c := LFO{Note: "4"}, Clock{BPM: 120, PerBar: 4, Running: true}
	ph, dt := 0.45, 1.0/3000
	for range 3000 {
		ph += l.Hertz(c)*dt + CatchUp(l.Late(c, ph), l.Hertz(c), dt)
		ph -= math.Floor(ph)
		c.Beats += dt * 2
	}
	if off := math.Abs(l.Late(c, ph)); off > 1e-9 {
		t.Errorf("it is %v of a cycle off after a second", off)
	}
}
