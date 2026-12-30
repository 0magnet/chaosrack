package rackhost

import (
	"math"
	"strconv"
	"testing"
)

// A number typed into a display is in the display's unit, and comes back in it.
func TestWhatIsTypedIsInTheDisplaysUnit(t *testing.T) {
	r := newRack(t)
	for _, c := range []struct {
		id, typed string
		want      float64
	}{{"camera-zoom", "90", 47.5}, {"pan-x", "-45", -2}, {"pan-y", "180", 8}, {"line-width", "3", 3}} {
		got, err := strconv.ParseFloat(r.ReadoutTyped(c.id, c.typed), 64)
		if err != nil || math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%s typed as %s is %v, want %v (%v)", c.id, c.typed, got, c.want, err)
		}
	}
	for _, id := range []string{"camera-zoom", "pan-x", "gen-x-freq", "wander-rate"} {
		if back := r.ReadoutShown(id, r.ReadoutTyped(id, "120")); back != "120" {
			t.Errorf("120 typed into %s shows %s", id, back)
		}
	}
	if got := r.ReadoutTyped("pan-x", "abc"); got != "abc" {
		t.Errorf("abc became %q", got)
	}
}
