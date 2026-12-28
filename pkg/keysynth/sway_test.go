package keysynth

import (
	"math"
	"testing"
)

// TestRoutesRestAtTheNoteAsItIs wants every destination at voltage 0 to leave
// the note alone, but for the level, which swings under full.
func TestRoutesRestAtTheNoteAsItIs(t *testing.T) {
	for _, dest := range LFODests {
		r := SwayRoute{dest, -0.7}
		if c := r.Cents(0); c != 0 {
			t.Errorf("%s moves the pitch %v cents at rest", dest, c)
		}
		for n := 1; n <= 16; n++ {
			if f := PartialFactor(BodyString, dest, n, 0.125, 0); f != 1 {
				t.Errorf("%s has partial %d at %v at rest", dest, n, f)
			}
			if c := r.PartialCents(n, 0); c != 0 {
				t.Errorf("%s has partial %d %v cents off at rest", dest, n, c)
			}
		}
	}
	if f := (SwayRoute{LFODestIndex, 1}).Factor(0); f != 1 {
		t.Errorf("the index is at %v at rest", f)
	}
}

// TestAnLFOAndAVoltageDoTheSame holds a route's level to the LFO's own.
func TestAnLFOAndAVoltageDoTheSame(t *testing.T) {
	l := LFO{Depth: 0.6, Dest: LFODestLevel}
	for x := -1.0; x <= 1; x += 0.25 {
		if a, b := l.Gain(x), l.Route().Factor(x); math.Abs(a-b) > 1e-12 {
			t.Errorf("at %v the LFO leaves %v and a route %v", x, a, b)
		}
		if a, b := l.Gain(x), (SwayRoute{LFODestLevel, -0.6}).Factor(-x); math.Abs(a-b) > 1e-12 {
			t.Errorf("at %v turned over it leaves %v, not %v", x, b, a)
		}
	}
	for _, dest := range []string{LFODestPitch, LFODestFilter} {
		l.Dest = dest
		if a, b := l.Cents(0.3), l.Route().Cents(0.3); a != b {
			t.Errorf("%s: %v cents and %v", dest, a, b)
		}
	}
}

// TestTheStrikeMovesAsStrkDoes wants the voltage to give what turning the knob
// would.
func TestTheStrikeMovesAsStrkDoes(t *testing.T) {
	at, to := stateBase, stateBase
	to.Strk = at.Strk + swayStrike*0.5
	a, b := at.Partials(60, 24000), to.Partials(60, 24000)
	for i := range a {
		if got := a[i].Amp * PartialFactor(BodyString, LFODestStrike, a[i].N, at.Strk, 0.5); math.Abs(got-b[i].Amp) > 1e-12 {
			t.Errorf("partial %d is %v, and %v on the knob", a[i].N, got, b[i].Amp)
		}
	}
}

func TestStateCarriesTheRoutes(t *testing.T) {
	p := stateBase
	if s := p.State(); s != "" {
		t.Errorf("the panel as it opens says %q", s)
	}
	p.Sway = [3]SwayRoute{{LFODestTilt, -0.5}, {LFODestStrike, 1}, {LFODestIndex, 0.25}}
	p.LFO = LFO{Rate: 5, Depth: 0.1, Shape: "sine", Dest: LFODestRatio}
	if got := ParamsOfState(p.State()); got != p {
		t.Errorf("%q comes back as %+v", p.State(), got.Sway)
	}
	if got := ParamsOfState("syn-wxt=nothing&syn-wxd=9&syn-wyd=NaN").Sway; got[0] != (SwayRoute{LFODestFilter, 1}) || got[1].Depth != 0 {
		t.Errorf("a bad link gives %+v", got)
	}
}

// MORPH goes from end to end about the middle under a full LFO, stays within
// its ends, and pressing takes it from the one to the other.
func TestMorphIsMovedByEachRoute(t *testing.T) {
	var still [3]float64
	p := stateBase
	if p.Morphs() || p.MorphAt(1, &[3]float64{1, 1, 1}, 1) != 0 {
		t.Error("it moves as the panel opens")
	}
	p.Morph, p.LFO = 0.5, LFO{Depth: 1, Dest: LFODestMorph}
	for x, want := range map[float64]float64{-1: 0, 0: 0.5, 1: 1} {
		if got := p.MorphAt(x, &still, 0); got != want {
			t.Errorf("the LFO at %v has it at %v, want %v", x, got, want)
		}
	}
	p = stateBase
	p.Expression.Press = SwayRoute{LFODestMorph, 1}
	if !p.Morphs() || p.MorphAt(1, &still, 0) != 0 || p.MorphAt(1, &still, 1) != 1 {
		t.Error("pressing does not take it from end to end")
	}
	p = stateBase
	p.Morph, p.Sway[1] = 0.9, SwayRoute{LFODestMorph, -1}
	if a, b := p.MorphAt(0, &[3]float64{1, 0.8, 1}, 0), p.MorphAt(0, &[3]float64{0, -1, 0}, 0); math.Abs(a-0.5) > 1e-12 || b != 1 {
		t.Errorf("a voltage has it at %v and %v", a, b)
	}
}
