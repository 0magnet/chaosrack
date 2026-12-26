package attractor

import (
	"slices"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/effectchain"
)

// Every knob and switch of the chain is on one of its modules, once.
func TestEveryKnobOfTheChainIsOnAModule(t *testing.T) {
	on := map[string]int{}
	for _, m := range chainModules {
		for d := range m.Controls {
			on[d.ID]++
		}
		for _, s := range m.Switches {
			on[s.ID]++
		}
	}
	for k, id := range chainControls {
		if id == "" || on[id] != 1 {
			t.Errorf("knob %d, %q, is on %d modules", k, id, on[id])
		}
		if !EffectsControl(id) {
			t.Errorf("%s is not the bay's", id)
		}
	}
	if len(on) != effectchain.KnobCount {
		t.Errorf("the modules have %d controls and the chain %d", len(on), effectchain.KnobCount)
	}
}

// Switched on as the rack opens, each effect is heard, and off it is not.
func TestEachEffectOfTheChainIsHeardAsItOpens(t *testing.T) {
	const rate, n = 48000.0, 48000
	for _, r := range EffectsRoutes()[1:] {
		if strings.HasPrefix(r.Switch, PictureEffectControls) {
			continue
		}
		e, s := NewEffects(), NewEffectsSound(rate)
		for c := range s.Sides.Model {
			s.Sides.Model[c] = effectsTone([]float64{61, 83, 47}[c], 0, n)
		}
		l, right := effectsTone(307, 0, n), effectsTone(500, 0, n)
		e.Set(r.Switch, 1)
		s.Run(e, e.Heard(), l, right)
		var changed, was float64
		for i, v := range effectsTone(307, 0, n) {
			if i > n/2 {
				changed += float64((l[i] - v) * (l[i] - v))
				was += float64(v * v)
			}
		}
		if changed < 0.03*was {
			t.Errorf("%s changes the sound by %.3f of its power", r.Switch, changed/was)
		}
		e.Set(r.Switch, 0)
		if e.Up() {
			t.Errorf("%s does not switch off", r.Switch)
		}
	}
}

func TestTheChainsKnobsFitTheModMatrix(t *testing.T) {
	names := map[string]bool{}
	for _, r := range EffectsRoutes() {
		for _, k := range r.Knobs {
			if name := DisplayText(k.Label); len(name) > dispFullChars || names[name] {
				t.Errorf("%s is %q on the matrix, too long or there already", k.ID, name)
			} else {
				names[name] = true
			}
			if !EffectsKnob(k.ID) {
				t.Errorf("%s cannot be turned by a route", k.ID)
			}
		}
	}
	if EffectsKnob("fx-flt-type") || !EffectsRouted("fx-flt-on") || EffectsRouted("fx-tap-stop") {
		t.Error("a selector or a switch is taken for what it is not")
	}
}

// A chord let go a key at a time is still the chord. Fewer notes held on are the
// chord after a while.
func TestAChordLetGoIsStillTheChord(t *testing.T) {
	h := heldChord{}
	for _, step := range []struct {
		held []int
		at   float64
		want []int
	}{
		{[]int{60}, 1, []int{60}},
		{[]int{60, 64, 67}, 1.1, []int{60, 64, 67}},
		{[]int{64, 67}, 2, []int{60, 64, 67}},
		{[]int{67}, 2.1, []int{60, 64, 67}},
		{nil, 2.2, []int{60, 64, 67}},
		{[]int{60, 64}, 9, []int{60, 64, 67}},
		{[]int{60, 64}, 9.5, []int{60, 64}},
		{[]int{62}, 9.6, []int{62}},
	} {
		if got := h.next(step.held, step.at); !slices.Equal(got, step.want) {
			t.Errorf("with %v held at %g the chord is %v, not %v", step.held, step.at, got, step.want)
		}
	}
}
