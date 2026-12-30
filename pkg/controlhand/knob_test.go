package controlhand

import (
	"math"
	"testing"
)

func TestKnobNudged(t *testing.T) {
	pot := Knob{Lo: 0, Hi: 10, Step: 0.1, Sweep: 270, Taper: 1, FineCap: true}
	endless := Knob{Lo: 0, Hi: 10, Step: 1, Detents: 24, Lap: func(v float64) float64 { return Clamp(v, 0, 50) }}
	off := Knob{Lo: -20, Hi: 10, Step: 1, Notch: func(_, v float64) float64 {
		if v < 0 {
			return -20
		}
		return v
	}}
	for _, c := range []struct {
		name     string
		k        *Knob
		v        float64
		up, fine bool
		want     string
	}{
		{"a step", &pot, 4.1, true, false, "4.2"},
		{"the fine cap's tenth", &pot, 4.1, true, true, "4.11"},
		{"a step from between two keeps the trim", &pot, 4.13, true, false, "4.23"},
		{"held at the top", &pot, 9.95, true, false, "10"},
		{"held at the bottom", &pot, 0.05, false, false, "0"},
		{"a lap past the range", &endless, 10, true, false, "11"},
		{"held at the last lap", &endless, 50, true, false, "50"},
		{"into the detent", &off, 0, false, false, "-20"},
	} {
		if got := c.k.Text(c.k.Nudged(c.v, c.up, c.fine)); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
}

func TestKnobText(t *testing.T) {
	for _, c := range []struct {
		k    Knob
		v    float64
		want string
	}{
		{Knob{Lo: 1, Hi: 100, Step: 2}, 4.2, "5"}, // counted from the bottom of the range
		{Knob{Lo: 0, Hi: 10, Step: 3}, 10, "9"},   // the last whole step
		{Knob{Lo: 0, Hi: 10, Step: 0.1}, 0.1 + 0.2, "0.3"},
		{Knob{Lo: 0, Hi: 10, Step: 0.1, FineCap: true}, 4.11234, "4.1123"},
	} {
		if got := c.k.Text(c.v); got != c.want {
			t.Errorf("%v of %+v: %s, want %s", c.v, c.k, got, c.want)
		}
	}
}

func TestKnobTurn(t *testing.T) {
	pot := Knob{Lo: 0, Hi: 270, Step: 1, Sweep: 270, Taper: 1}
	turn := KnobTurnStart(pot, 100, false)
	if v, moved := turn.Turned(100, math.Pi/2, 0, false); !moved || math.Abs(v-190) > 1e-9 {
		t.Errorf("a quarter of a turn: %v %v, want 190", v, moved)
	}
	if v, _ := turn.Turned(190, math.Pi/2, 0, true); math.Abs(v-199) > 1e-9 {
		t.Errorf("a fine quarter: %v, want 199", v)
	}
	if v, _ := turn.Turned(199, 2*math.Pi, 0, false); v != 270 {
		t.Errorf("past the top: %v, want 270", v)
	}
	// The way past the top is not kept: the way back starts at once.
	if v, _ := turn.Turned(270, -math.Pi/2, 0, false); math.Abs(v-180) > 1e-9 {
		t.Errorf("back from the top: %v, want 180", v)
	}

	enc := Knob{Lo: 0, Hi: 10, Step: 1, Detents: 24}
	turn = KnobTurnStart(enc, 5, true)
	if _, moved := turn.Turned(5, 2*math.Pi/24*0.4, 0, false); moved {
		t.Error("an encoder moved before its detent")
	}
	if v, moved := turn.Turned(5, 2*math.Pi/24*0.4, 1000, false); !moved || math.Abs(v-5.1) > 1e-9 {
		t.Errorf("a detent on the fine cap: %v %v, want 5.1", v, moved)
	}
}

// A selector kept as a number steps as one: up to the earlier setting, held at
// the ends by the wheel and round and round by a turn.
func TestKnobOfSettings(t *testing.T) {
	k := Knob{Lo: 0, Hi: 2, Step: 1, Settings: 3}
	if v := k.Nudged(1, true, false); v != 0 {
		t.Errorf("a notch up went from 1 to %v", v)
	}
	if v := k.Nudged(2, false, false); v != 2 {
		t.Errorf("a notch down went past the last, to %v", v)
	}
	turn := KnobTurnStart(k, 2, false)
	if v, moved := turn.Turned(2, 2.2, 0, false); !moved || v != 0 {
		t.Errorf("a third of a turn went from 2 to %v", v)
	}
}

// Shift turns a knob of whole steps, with no fine cap, a tenth as far too.
func TestShiftOnAKnobOfWholeSteps(t *testing.T) {
	detents := func(shift bool) (v float64) {
		turn := KnobTurnStart(Knob{Lo: 0, Hi: 100, Step: 1, Sweep: 270, Taper: 1, Detents: 24}, 0, false)
		for i := range 240 {
			v, _ = turn.Turned(v, 2*math.Pi/24, float64(i)*1000, shift)
		}
		return v
	}
	if v := detents(false); v != 100 {
		t.Errorf("240 detents came to %v, want 100", v)
	}
	if v := detents(true); math.Abs(v-24) > 1 {
		t.Errorf("240 detents with Shift came to %v, want 24", v)
	}
}
