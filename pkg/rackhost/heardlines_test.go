package rackhost

import (
	"slices"
	"testing"
)

// RIPPLE and CHORD come in a link, change what is drawn when there is something
// to hear, and leave the view where the still surface put it.
func TestGyroidHearsTheRack(t *testing.T) {
	for _, c := range []struct {
		name       string
		knob       string
		moves      bool
		notes      []int
		link, want string
	}{
		{"off", "gyroid-speed", false, []int{60, 64, 67}, "p.speed=2", "2"},
		{"ripple in silence", "gyroid-ripple", false, nil, "p.ripple=0.8", "0.8"},
		{"ripple", "gyroid-ripple", true, []int{36}, "p.ripple=0.8", "0.8"},
		{"chord", "gyroid-chord", true, []int{60, 64, 67}, "p.chord=1", "1"},
		{"chord without notes", "gyroid-chord", false, nil, "p.chord=1", "1"},
	} {
		o := chordRack(t, "gyroid", c.notes...)
		o.CaptureSpeakersSet(true)
		framesFor(t, o, 0.1)
		scale, mid := viewOf(o)
		still := slices.Clone(o.r.scene.fig.Points)
		if len(still) == 0 {
			t.Fatal("no surface")
		}
		set(t, o.r, c.knob, c.want)
		framesFor(t, o, 0.5)
		if moved := !slices.Equal(o.r.scene.fig.Points, still); moved != c.moves {
			t.Errorf("%s: another figure %v, want %v", c.name, moved, c.moves)
		}
		if now, at := viewOf(o); now != scale || at != mid {
			t.Errorf("%s: the view went from %g at %v to %g at %v", c.name, scale, mid, now, at)
		}
		if _, skipped, _, err := o.LinkLoad("gyroid&"+c.link, false); err != nil || len(skipped) > 0 || o.r.value(c.knob) != c.want {
			t.Errorf("%s as a link is %s, skipped %v, %v", c.link, o.r.value(c.knob), skipped, err)
		}
	}
}
