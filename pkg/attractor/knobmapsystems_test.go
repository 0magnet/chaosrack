package attractor

import (
	"math"
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/analysis"
	"github.com/0magnet/chaosrack/pkg/basin"
	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// Every system of the Knob Map is one of the rack's by the same name, has a place for
// X and Y each, and is chaotic at its own settings by an exponent that a run four times
// as long bears out.
func TestKnobMapSystems(t *testing.T) {
	for i, s := range knobMapSystems {
		c := knobMapCodes[i]()
		if ModelOf(s.key).Label != s.name {
			t.Errorf("%s is called %q in the Knob Map and %q in the rack", s.key, s.name, ModelOf(s.key).Label)
		}
		if n := len(c.constants); n < 2 || n > len(knobMapPlaces) || n > knobMapConstants {
			t.Errorf("%s has %d constants", s.key, n)
		}
		if (s.step == 0) != dynamics.IsMap(s.key) {
			t.Errorf("%s has steps of %v", s.key, s.step)
		}
		var exponents [2]float64
		for k, run := range []int{1, 3} {
			w := knobMapPlane{run: run, axes: [2]int{0, 1}}
			for n, p := range c.constants {
				w.constants[n] = float64(p.Def)
			}
			p := c.plane(w)
			end, exponent := p.Does(p.Axes[0].Place(w.constants[0]), p.Axes[1].Place(w.constants[1]))
			if end != basin.EndChaos {
				t.Errorf("%s does %d at its own settings, by %v", s.key, end, exponent)
			}
			exponents[k] = exponent
		}
		if short, long := exponents[0], exponents[1]; math.Abs(short-long) > 0.35*long {
			t.Errorf("%s: an exponent of %v in the middle and %v at the longest", s.key, short, long)
		}
	}
}

// The exponent is that of the Analysis module, which follows two runs of the rack's
// own flow, for a few of the systems.
func TestKnobMapIsTheRacksOwn(t *testing.T) {
	for _, key := range []string{"lorenz", "rossler", "arneodo", "colpitts", "henon", "clifford", "lozi"} {
		i := slices.IndexFunc(knobMapSystems, func(s knobMapSystem) bool { return s.key == key })
		c := knobMapCodes[i]()
		w := knobMapPlane{run: 3, axes: [2]int{0, 1}}
		for n, p := range c.constants {
			w.constants[n] = float64(p.Def)
		}
		p := c.plane(w)
		_, got := p.Does(p.Axes[0].Place(w.constants[0]), p.Axes[1].Place(w.constants[1]))
		want := analysis.LyapunovFor(key).Lambda
		t.Logf("%s: %.4f, and %.4f by the Analysis module", key, got, want)
		if math.Abs(got-want) > 0.15*want {
			t.Errorf("%s: an exponent of %v, and %v by the Analysis module", key, got, want)
		}
	}
}

// The hand sets the constants of the flow that the map is of, to the steps of their
// knobs, and chooses the flow where it is to.
func TestKnobMapHand(t *testing.T) {
	m := newKnobMap()
	stands := map[string]float64{"lorenz-r": 28, "lorenz-s": 10, "lorenz-b": 2.7}
	m.KnobsReadBy(func(id string) float64 { return stands[id] })
	m.Advance(0)
	see := func(p [3]float64) (x, y, near float64) { return p[0], p[1], 0 }
	at := func(rho, sigma float64) (x, y float64) {
		p := m.View.Of
		x, y = m.View.Spot(p.Axes[0].Place(rho), p.Axes[1].Place(sigma))
		for _, v := range m.UnderBeam().Verts[:1] {
			left := float64(v)
			right := float64(m.UnderBeam().Verts[5])
			low, high := float64(m.UnderBeam().Verts[1]), float64(m.UnderBeam().Verts[11])
			return left + (right-left)*(x+1)/2, low + (high-low)*(y+1)/2
		}
		return x, y
	}
	x, y := at(45.03, 20.01)
	if !m.Touch(see, x, y, "down") {
		t.Fatal("the map does not take the hand")
	}
	want := []KnobTouched{{"lorenz-r", 45}, {"lorenz-s", 20}}
	if got := m.KnobsTouched(); !slices.Equal(got, want) {
		t.Errorf("the hand turns %v, not %v", got, want)
	}
	if !m.Touch(nil, 0, 0, "up") || m.KnobsTouched() != nil || m.ModelTouched() != "" {
		t.Error("the hand is not let go, or has chosen a model")
	}
	m.Set("knobmap-hand", 2)
	m.Touch(see, x, y, "down")
	m.Touch(nil, 0, 0, "up")
	if got := m.ModelTouched(); got != "lorenz" {
		t.Errorf("the hand on go has chosen %q", got)
	}
	if got := m.ModelTouched(); got != "" {
		t.Errorf("and %q again", got)
	}
	m.Set("knobmap-hand", 1)
	if m.Touch(see, x, y, "down") {
		t.Error("the map takes the hand that is to turn it")
	}
	if got := m.ReadoutTexts(); got[0] != "28.0" || got[1] != "10.0" {
		t.Errorf("the displays say %v", got)
	}
}

// X and Y are never on the same constant, and the others are taken as the rack has them.
func TestKnobMapAxes(t *testing.T) {
	m := newKnobMap()
	b := 2.7
	m.KnobsReadBy(func(id string) float64 {
		if id == "lorenz-b" {
			return b
		}
		return 20
	})
	for x := range knobMapPlaces {
		for y := range knobMapPlaces {
			m.Set("knobmap-x", float32(x))
			m.Set("knobmap-y", float32(y))
			m.follow()
			if a := m.at.axes; a[0] == a[1] || max(a[0], a[1]) > 2 {
				t.Errorf("X at %d and Y at %d are on %v", x, y, a)
			}
		}
	}
	m.Set("knobmap-x", 0)
	m.Set("knobmap-y", 1)
	m.follow()
	before := m.View.Of
	m.follow()
	if m.View.Of != before {
		t.Error("the map is another without a knob turned")
	}
	b = 3
	m.follow()
	if m.View.Of == before || m.View.Of.Params[2] != 3 {
		t.Error("the map does not follow beta")
	}
}
