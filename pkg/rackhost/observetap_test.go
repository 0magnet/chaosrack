package rackhost

import (
	"math"
	"testing"
)

// observed is a second of an observation of the rack hearing tap.
func observed(t *testing.T, r *Rack, tap string) (l, rt []float32) {
	t.Helper()
	if err := r.ObserveTap(tap); err != nil {
		t.Fatal(err)
	}
	if _, err := r.ObserveStart(nil); err != nil {
		t.Fatal(err)
	}
	listen(r)
	c, err := r.ObserveStop()
	if err != nil {
		t.Fatal(err)
	}
	return c.L, c.R
}

// A generator pinned only to RACK L is heard on the rack's tap and not on
// the speakers', and the tap goes back to the speakers after the stop.
func TestATapHearsWhatTheSpeakersDoNot(t *testing.T) {
	r := newRack(t)
	r.SetSpeaker(&fakeSpeaker{r: r})
	set(t, r, "gen-x-wave", "0", "gen-x-lvl", "50", "mix-rl-cl", "0", "mix-rr-cr", "0", "mix-rl-g1", "1")
	listen(r) // the level glides down from its 0.8 first
	l, rt := observed(t, r, "rack")
	if hz, p := pitch(l); math.Abs(hz-196) > 2 || math.Abs(p-0.5) > 0.02 {
		t.Errorf("RACK L is %.1f Hz at %.2f, want G3 (196 Hz) at 0.50", hz, p)
	}
	if _, p := pitch(rt); p != 0 {
		t.Errorf("RACK R peaks at %v", p)
	}
	if _, p := pitch(observedLeft(t, r, "gen1")); math.Abs(p-0.5) > 0.02 {
		t.Errorf("Gen 1 alone peaks at %.2f", p)
	}
	if _, p := pitch(observedLeft(t, r, "speakers")); p != 0 {
		t.Errorf("the speakers peak at %v", p)
	}
	if err := r.ObserveTap("scene"); err == nil {
		t.Error("a native rack offered a scene's sound")
	}
	if err := r.ObserveTap("bass"); err == nil {
		t.Error("an unknown point was taken")
	}
}

func observedLeft(t *testing.T, r *Rack, tap string) []float32 {
	t.Helper()
	l, _ := observed(t, r, tap)
	return l
}
