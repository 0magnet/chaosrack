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
	if on[EffectsTape] != 1 || len(on) != effectchain.KnobCount+1 {
		t.Errorf("the modules have %d controls, one of them the tape's, and the chain %d", len(on), effectchain.KnobCount)
	}
}

// Turned on as the rack opens, each effect is heard, and off it is not.
func TestEachEffectOfTheChainIsHeardAsItOpens(t *testing.T) {
	for _, r := range EffectsRoutes()[1:] {
		if strings.HasPrefix(r.Switch, PictureEffectControls) || r.On != "" || r.pictureRests() || r.reveals() {
			continue
		}
		b := newEffectsBay()
		b.set(r.Switch, "1")
		b.run(48, 307, 500)
		if _, changed := b.run(48, 307, 500); changed[0] < 0.05 {
			t.Errorf("%s changes a sound of 0.3 by %.3f at the most", r.Switch, changed[0])
		}
		b.set(r.Switch, "0")
		if b.Up() {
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
