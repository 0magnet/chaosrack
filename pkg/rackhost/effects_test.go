package rackhost

import (
	"math"
	"strings"
	"testing"
	"time"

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
	r, _ := effectsRackAndClock(t, sets...)
	return r
}

func effectsRackAndClock(t *testing.T, sets ...string) (*Rack, *clock) {
	r, c := idleRack(t, "lorenz")
	set(t, r, "gen-x-wave", "0", "gen-x-lvl", "60", "mix-sl-g1", "1", "mix-sr-g1", "1", "mix-rl-g1", "1", "mix-rl-cl", "0", "mix-rr-cr", "0", "syn-sus", "1", "syn-wave", "1")
	set(t, r, sets...)
	return r, c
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

// The wobbulator's knobs are on the Mod matrix while it is on.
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

// chainSwitches are the switches of the effects of pkg/effectchain.
func chainSwitches() (out []string) {
	for _, e := range attractor.EffectsRoutes()[1:] {
		if strings.HasPrefix(e.Switch, attractor.PictureEffectControls) {
			continue // of the picture
		}
		out = append(out, e.Switch)
	}
	return out
}

func TestTheChainsEffectsAreHeardAndDrawn(t *testing.T) {
	l, rt, rack := effectsHeard(effectsRackOf(t), 1)
	for _, id := range chainSwitches() {
		l2, r2, rack2 := effectsHeard(effectsRackOf(t, id, "1"), 1)
		if effectsDiffer(l, l2) < 0.01 || effectsDiffer(rt, r2) < 0.01 {
			t.Errorf("%s is not heard", id)
		}
		if effectsDiffer(rack, rack2) < 0.01 {
			t.Errorf("%s is not in the rack's signal", id)
		}
		if p := effectsLoudest(l2); p > 1 || p < 0.02 {
			t.Errorf("%s reaches %.3f", id, p)
		}
		l3, _, _ := effectsHeard(effectsRackOf(t, id, "1", "fx-src", "drums"), 1)
		if d := effectsDiffer(l, l3); d != 0 {
			t.Errorf("%s changes the generator by %g with SRC on the Drums", id, d)
		}
	}
}

func TestEveryEffectAtOnceIsBoundedAndGoneOnceOff(t *testing.T) {
	var on, off []string
	for _, id := range chainSwitches() {
		on, off = append(on, id, "1"), append(off, id, "0")
	}
	r := effectsRackOf(t, on...)
	if l, _, _ := effectsHeard(r, 4); effectsLoudest(l) > 1 {
		t.Errorf("all at once they reach %.2f", effectsLoudest(l))
	}
	plain := effectsRackOf(t)
	effectsHeard(plain, 4)
	set(t, r, off...)
	effectsHeard(r, 0.5)
	effectsHeard(plain, 0.5)
	l, _, _ := effectsHeard(r, 0.2)
	want, _, _ := effectsHeard(plain, 0.2)
	if d := effectsDiffer(l, want); d != 0 {
		t.Errorf("half a second after they are off the sound is %g from the plain one", d)
	}
}

// The strings are the chord held on the Keys, and still are once it is let go.
func TestTheStringsAreTunedToTheKeys(t *testing.T) {
	r := effectsRackOf(t, "fx-str-on", "1")
	was := r.sound.effects.Chain.Chord
	if err := r.NotePlay(0, 57, 100, 0.2); err != nil {
		t.Fatal(err)
	}
	effectsHeard(r, 1)
	got := r.sound.effects.Chain.Chord
	if got == was || math.Abs(got[0]-220) > 0.01 {
		t.Errorf("with A held the strings are at %.2f", got)
	}
}

// A route of the Mod matrix turns an effect's knob in the sound.
func TestARouteTurnsAnEffect(t *testing.T) {
	r, c := effectsRackAndClock(t, "fx-flt-on", "1", "wander-rate", "60")
	knobs := r.sound.effects.Chain.Knobs
	if err := r.Route("fx-flt-freq", "wx~1,1,1,1,1,1,1,1~1"); err != nil {
		t.Fatal(err)
	}
	drawn := func(frames int) {
		for range frames {
			effectsHeard(r, 0.05)
			c.t = c.t.Add(50 * time.Millisecond)
			r.mu.Lock()
			r.modulate(r.panelModel())
			r.mu.Unlock()
		}
	}
	drawn(20)
	if r.sound.effects.Chain.Knobs == knobs {
		t.Error("the route leaves the filter where it was")
	}
	if err := r.Route("fx-flt-freq", "wx~1,1,1,1,1,1,1,1~0"); err != nil {
		t.Fatal(err)
	}
	drawn(2)
	if r.sound.effects.Chain.Knobs != knobs {
		t.Error("the filter does not go back to its knob once the route is gone")
	}
}
