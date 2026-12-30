package rackhost

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlhand"
	"github.com/0magnet/chaosrack/pkg/controlsurface"
)

// handOf is control id's knob as a front end has it.
func handOf(t *testing.T, r *Rack, id string) (controlhand.Knob, float64) {
	t.Helper()
	i, ok := r.byID[id]
	if !ok {
		t.Fatalf("no %s", id)
	}
	c := r.ctls[i]
	return r.KnobHand(id, controlsurface.KnobHand(&c)), controlsurface.Number(&c)
}

// An endless knob goes on past its range, as the page's: a second octave on a
// generator's FREQ, which has twelve detents a turn as there.
func TestAnEndlessKnobPassesItsRange(t *testing.T) {
	r := newRack(t)
	k, _ := handOf(t, r, "gen-y-freq")
	if k.Lap == nil || k.Detents != 12 {
		t.Fatalf("FREQ's laps are given %v, with %d detents", k.Lap != nil, k.Detents)
	}
	id := "lorenz-s"
	set(t, r, r.selector, "lorenz")
	k, _ = handOf(t, r, id)
	if k.Lap == nil || !k.FineCap || k.Detents != 24 {
		t.Fatalf("%s: laps %v, a fine cap %v, %d detents", id, k.Lap != nil, k.FineCap, k.Detents)
	}
	past := k.Hi + 2*k.Step
	set(t, r, id, k.Text(past))
	if _, v := handOf(t, r, id); v != past {
		t.Errorf("%s set past its range to %v stands at %v", id, past, v)
	}
}

// A knob with an OFF under its range falls into it and comes out at its lowest.
func TestAnOffDetentIsANotch(t *testing.T) {
	r := newRack(t)
	k, _ := handOf(t, r, "scope-illum")
	if k.Notch == nil || k.Rest == nil {
		t.Fatal("SCALE ILLUM has no OFF")
	}
	if v := k.Nudged(k.Lo, false, false); v != k.Lo {
		t.Errorf("a notch down from OFF is %v", v)
	}
	if v := k.Nudged(k.Lo, true, false); v <= k.Lo {
		t.Errorf("a notch up from OFF is %v", v)
	}
}

// The names round a selector's knob are where a click finds them.
func TestOptionAt(t *testing.T) {
	r := newRack(t)
	for k, item := range r.optRings["knob-style"].items {
		it := r.pic.Items[item]
		want := r.ctls[r.byID["knob-style"]].Options[k]
		if id, v, ok := r.OptionAt(it.X+it.W/2, it.Y+it.H/2); !ok || id != "knob-style" || v != want {
			t.Errorf("at %q: %s %s %v, want %s", it.Text, id, v, ok, want)
		}
	}
	if _, _, ok := r.OptionAt(-5, -5); ok {
		t.Error("an option off the panel")
	}
}

// A click on a color round the LED color's knob chooses it.
func TestALEDColorIsChosenByItsDot(t *testing.T) {
	r := newRack(t)
	dots := r.ledColorDots()
	if len(dots) != len(attractor.LEDColors) {
		t.Fatalf("%d dots for %d colors", len(dots), len(attractor.LEDColors))
	}
	for k, i := range dots {
		it := r.pic.Items[i]
		if id, v, _ := r.OptionAt(it.X+it.W/2, it.Y+it.H/2); id != "led-color" || v != attractor.LEDColors[k].Name {
			t.Errorf("at %s: %s %s", attractor.LEDColors[k].Name, id, v)
		}
	}
}
