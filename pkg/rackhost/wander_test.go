package rackhost

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/wander"
)

// wanderTake is what the source makes in sec seconds of the rack's sound.
func wanderTake(r *Rack, sec float64) (out [3][]float32) {
	s := r.sound
	l, rt := make([]float32, loopBlock), make([]float32, loopBlock)
	for range int(sec * sampleRate / loopBlock) {
		s.mu.Lock()
		s.render(l, rt)
		s.mu.Unlock()
		for c := range out {
			out[c] = append(out[c], s.wander.made[c]...)
		}
	}
	return out
}

// Nothing uses the voltages of a rack nobody has touched, so the source does
// not run. It moves by a pin of the Mixer's, or by a route to the notes.
func TestWanderStandsUntilUsed(t *testing.T) {
	r := newRack(t)
	start := r.sound.wander.Now()
	loopRun(r.sound, 0.5)
	r.mu.Lock()
	r.wanderLook()
	r.mu.Unlock()
	if r.sound.wander.on || r.sound.wander.Now() != start {
		t.Error("the source runs with nothing using it")
	}
	for _, kv := range [][2]string{{"mix-rl-wx", "1"}, {"mix-sl-wz", "-0.5"}, {"mix-ma-wy", "1"}, {"syn-wyd", "0.3"}} {
		r := newRack(t)
		set(t, r, kv[0], kv[1])
		loopRun(r.sound, 0.5)
		if !r.sound.wander.on || r.sound.wander.Now() == start {
			t.Errorf("the source stands with %s at %s", kv[0], kv[1])
		}
	}
}

// The same settings give the same take after RESTART and in another rack,
// and a link sets them.
func TestWanderTakeRepeats(t *testing.T) {
	const link = "#lorenz&wnf=chua&wnr=60&wnl=2&yxt=indx&yxd=0.4&yzt=pitch&mx=rl.wx"
	r := newRack(t)
	if _, skipped, _, err := r.LinkLoad(link, false); err != nil || len(skipped) > 0 {
		t.Fatalf("skipped %v, %v", skipped, err)
	}
	for id, want := range map[string]string{wander.ControlFlow: "chua", wander.ControlRate: "60", wander.ControlLoop: "2", "syn-wxt": keysynth.LFODestIndex, "syn-wxd": "0.4", "mix-rl-wx": "1"} {
		if got := r.value(id); got != want {
			t.Errorf("the link set %s to %q, want %q", id, got, want)
		}
	}
	first := wanderTake(r, 1)
	set(t, r, wander.ControlRestart, "1")
	again := wanderTake(r, 1)
	other := newRack(t)
	if _, _, _, err := other.LinkLoad(link, false); err != nil {
		t.Fatal(err)
	}
	third := wanderTake(other, 1)
	for c := range first {
		const glide = 0.06 * sampleRate // the outputs come over to the start without a step
		if !slices.Equal(first[c][glide:], again[c][glide:]) {
			t.Errorf("output %d differs after RESTART", c)
		}
		if !slices.Equal(first[c], third[c]) {
			t.Errorf("output %d differs in another rack", c)
		}
	}
	if v := r.value(wander.ControlRestart); v != "0" {
		t.Errorf("RESTART stays at %q", v)
	}
}

// A link from before Wander leaves its routes at nothing.
func TestAnOldLinkMovesNothingByWander(t *testing.T) {
	r := newRack(t)
	set(t, r, "syn-wxd", "1", "mix-rl-wx", "1", wander.ControlFlow, "chua")
	if _, _, _, err := r.LinkLoad("#lorenz&ylt=filter&yld=0.5", false); err != nil {
		t.Fatal(err)
	}
	if r.sound.keys.p.Swayed() || r.sound.wanderSounds() || r.value(wander.ControlFlow) != wander.Flows[0].Key {
		t.Error("an old link leaves Wander in use")
	}
}

// FREEZE holds the voltages, and a route of the Mod matrix moves its knob by
// them.
func TestWanderMovesARoutedKnob(t *testing.T) {
	r := newRack(t)
	now := time.Unix(1000, 0)
	r.sound.now = func() time.Time { return now }
	if err := r.ModelSelect("lorenz"); err != nil {
		t.Fatal(err)
	}
	set(t, r, wander.ControlRate, "40")
	if err := r.Route("lorenz-r", "wx~1,1,1,1,1,1,1,1~0.4"); err != nil {
		t.Fatal(err)
	}
	look := func() float64 {
		now = now.Add(20 * time.Millisecond)
		r.mu.Lock()
		defer r.mu.Unlock()
		r.modulate("lorenz")
		return r.number("lorenz-r")
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	for range 100 {
		v := look()
		lo, hi = min(lo, v), max(hi, v)
	}
	if hi-lo < 1 {
		t.Errorf("the routed knob went from %.2f to %.2f only", lo, hi)
	}
	set(t, r, wander.ControlFreeze, "1")
	held := r.sound.wander.Now()
	for range 20 {
		look()
	}
	if r.sound.wander.Now() != held {
		t.Error("the source moves under FREEZE")
	}
}
