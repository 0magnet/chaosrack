package rackhost

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// effectsHeard is what the speakers play over secs seconds, and what the
// rack's signal has then.
func effectsHeard(r *Rack, secs float64) (left, right, rackL []float32) {
	for range int(secs * sampleRate / 512) {
		l, rt := make([]float32, 512), make([]float32, 512)
		r.Fill(l, rt)
		left, right = append(left, l...), append(right, rt...)
	}
	rackL, _ = r.sound.rack.window(sampleRate / 10)
	return left, right, rackL
}

func effectsLoudest(x []float32) (p float64) {
	for _, v := range x {
		p = max(p, math.Abs(float64(v)))
	}
	return p
}

func effectsDiffer(a, b []float32) (d float64) {
	for i := range a {
		d = max(d, math.Abs(float64(a[i]-b[i])))
	}
	return d
}

// effectsRackOf is a rack with GEN 1 and the Keys sounding, and the controls
// of sets.
func effectsRackOf(t *testing.T, sets ...string) *Rack {
	r, _ := idleRack(t, "xy")
	set(t, r, "gen-x-wave", "0", "gen-x-lvl", "60", "mix-sl-g1", "1", "mix-sr-g1", "1", "mix-rl-g1", "1", "mix-rl-cl", "0", "mix-rr-cr", "0", "syn-sus", "1", "syn-wave", "1")
	set(t, r, sets...)
	return r
}

func TestAtRestTheEffectsBayChangesNothing(t *testing.T) {
	l, rt, rack := effectsHeard(effectsRackOf(t), 0.5)
	for _, sets := range [][]string{{"fx-driv", "1", "fx-echo", "1"}, {"fx-on", "1", "fx-driv", "1", "fx-wet", "0"}, {"fx-on", "1", "fx-driv", "1", "fx-src", "radio"}, {"fvf-gain", "3"}} {
		l2, r2, rack2 := effectsHeard(effectsRackOf(t, sets...), 0.5)
		if effectsDiffer(l, l2) != 0 || effectsDiffer(rt, r2) != 0 || effectsDiffer(rack, rack2) != 0 {
			t.Errorf("%q changes the sound", sets)
		}
	}
}

func TestTheEffectsAreHeardAndDrawn(t *testing.T) {
	_, _, rack := effectsHeard(effectsRackOf(t), 0.5)
	l, rt, _ := effectsHeard(effectsRackOf(t), 0.5)
	for _, sets := range [][]string{{"fx-on", "1", "fx-driv", "0.6"}, {"fx-on", "1", "fx-fold", "0.6"}, {"fx-on", "1", "fx-vowl", "1"}, {"fx-on", "1", "fx-echo", "0.6", "fx-etim", "0.1"}, {"fx-on", "1", "fx-verb", "0.6"}, {attractor.WobbulatorSwitch, "1"}} {
		l2, r2, rack2 := effectsHeard(effectsRackOf(t, sets...), 0.5)
		if effectsDiffer(l, l2) < 0.01 || effectsDiffer(rt, r2) < 0.01 {
			t.Errorf("%q is not heard", sets)
		}
		if effectsDiffer(rack, rack2) < 0.01 {
			t.Errorf("%q is not in the rack's signal", sets)
		}
		if p := effectsLoudest(l2); p > 1 {
			t.Errorf("%q reaches %.2f", sets, p)
		}
	}
}

// SRC on the Keys leaves the generator as it was.
func TestTheEffectsAreOnTheirSourceAlone(t *testing.T) {
	quiet, _, _ := effectsHeard(effectsRackOf(t), 0.5)
	set1 := []string{"fx-on", "1", "fx-src", "keys", "fx-driv", "0.8"}
	still, _, _ := effectsHeard(effectsRackOf(t, set1...), 0.5)
	if d := effectsDiffer(quiet, still); d != 0 {
		t.Errorf("the generator is changed by %g with SRC on the Keys", d)
	}
	keyed := func(sets ...string) []float32 {
		r := effectsRackOf(t, sets...)
		if err := r.NotePlay(0, 60, 100, 0.4); err != nil {
			t.Fatal(err)
		}
		l, _, _ := effectsHeard(r, 0.5)
		return l
	}
	if d := effectsDiffer(keyed(), keyed(set1...)); d < 0.01 {
		t.Errorf("the Keys are changed by only %g", d)
	}
}

// The highest settings do not build up.
func TestTheEffectsDoNotRunAway(t *testing.T) {
	r := effectsRackOf(t, "fx-on", "1", "fx-driv", "1", "fx-fold", "1", "fx-vowl", "1", "fx-echo", "1", "fx-efbk", "0.95", "fx-verb", "1", attractor.WobbulatorSwitch, "1")
	effectsHeard(r, 5)
	early, _, _ := effectsHeard(r, 2)
	effectsHeard(r, 10)
	late, _, _ := effectsHeard(r, 2)
	if a, b := effectsLoudest(early), effectsLoudest(late); b > 1.2*a || b > 1 {
		t.Errorf("%.3f after 5 s, %.3f after 17", a, b)
	}
	set(t, r, "gen-x-wave", "off")
	if !r.sound.effects.ringing() {
		t.Error("the echo is not waited for once the generator is off")
	}
}

// ROUT has no server to ask here.
func TestRoutStaysDown(t *testing.T) {
	r := newRack(t)
	set(t, r, attractor.WobbulatorRoute, "1")
	if r.value(attractor.WobbulatorRoute) != "0" {
		t.Error("ROUT stayed up")
	}
}

// The wobbulator's knobs are on the Mod matrix while FX is on.
func TestTheWobbulatorIsOnTheModMatrix(t *testing.T) {
	r := newRack(t)
	set(t, r, r.selector, "lorenz")
	if r.modRow("fvf-gain") >= 0 {
		t.Error("the wobbulator has rows with FX off")
	}
	set(t, r, attractor.WobbulatorSwitch, "1")
	found := false
	for _, d := range r.mod.dests {
		found = found || d.id == "fvf-gain"
	}
	if !found {
		t.Error("the wobbulator has no rows with FX on")
	}
}
