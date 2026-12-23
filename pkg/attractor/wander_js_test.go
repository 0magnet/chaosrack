//go:build js && wasm && !canvasonly

package attractor

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/wander"
)

// Wander runs for a pin of the Mixer's, a route of the Mod matrix's or a depth
// of its own, and for nothing else.
func TestWanderStandsUntilUsed(t *testing.T) {
	oldPins, oldRoutes, oldSway, oldFrame := mixer.pin, pmod.params, synth.Sway, frameNowMs
	t.Cleanup(func() { mixer.pin, pmod.params, synth.Sway, frameNowMs = oldPins, oldRoutes, oldSway, oldFrame })
	pmod.params, synth.Sway = nil, keysynth.SwayDefaults
	w := wanderRack{player: wander.NewPlayer()}
	moves := func() bool {
		was := w.player.Now()
		for range 20 {
			frameNowMs += 1000.0 / 60
			w.frame()
		}
		return w.player.Now() != was
	}
	if w.sounds() || moves() {
		t.Error("it runs with nothing using it")
	}
	synth.Sway[1].Depth = 0.5
	if !w.sways() || !moves() {
		t.Error("it stands with a depth of its own up")
	}
	synth.Sway[1].Depth = 0
	pmod.params = map[string]paramMod{"lorenz-r": {channel: "wy", level: 0.4}}
	if !moves() {
		t.Error("it stands with a route from it")
	}
	pmod.params = nil
	if moves() {
		t.Error("it runs on after its last use")
	}
	mixer.pin[2][mixSrcIndex("wx")] = 1
	if !w.sounds() {
		t.Error("a pin of the Mixer's does not start it")
	}
}
