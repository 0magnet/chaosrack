//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"strings"
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// The page's cycles are the native rack's: the harmonics handed to the browser
// add up to its table.
func TestThePagesCyclesAreTheNativeOnes(t *testing.T) {
	ctx := js.Global().Get("Function").New(`
return { sampleRate: 48000, waves: [], createPeriodicWave(re, im) { this.waves.push([re, im]); return {}; },
  createOscillator() { return { frequency: {}, setPeriodicWave() {} }; } };`).Invoke()
	c := keyCycles{}
	c.osc(ctx, "sawtooth", 1000, 2.5, 1)
	c.osc(ctx, "sawtooth", 1000, 2.5, 1)
	if n := ctx.Get("waves").Length(); n != 1 {
		t.Fatalf("%d waves are made for two notes alike", n)
	}
	re, im := ctx.Get("waves").Index(0).Index(0), ctx.Get("waves").Index(0).Index(1)
	native := new(keysynth.WaveTables).Cycle("sawtooth", 2.5, keysynth.WaveHarmonics(1000, 48000, 1))
	for i := 0; i < 4096; i += 97 {
		x := 0.0
		for k := range re.Length() {
			sin, cos := math.Sincos(2 * math.Pi * float64(k*i) / 4096)
			x += re.Index(k).Float()*cos + im.Index(k).Float()*sin
		}
		if math.Abs(x-float64(native[i])) > 1e-4 {
			t.Fatalf("at %d the page has %.5f, natively %.5f", i, x, native[i])
		}
	}
}

// RING alone makes two oscillators and no more, and with SYNC and RING at 0
// there are none of them.
func TestTheRingIsTwoOscillators(t *testing.T) {
	k, _ := handKeys(t)
	ctx := js.Global().Get("Function").New(strings.Replace(fakeRestrikeAudioJS, "return ctx;", "ctx.createPeriodicWave = () => ({}); return ctx;", 1)).Invoke()
	k.master = ctx.Call("createGain")
	synth = keysynth.ParamsOfState("syn-str=0&syn-nse=0&syn-shape=square")
	if v := k.strike(ctx, 60, 0, 1); len(v.srcs) != 0 {
		t.Errorf("silent, a note has %d oscillators", len(v.srcs))
	}
	synth.Voicing.Ring, synth.Voicing.Sync = 1, 7
	if v := k.strike(ctx, 64, 0, 1); len(v.srcs) != 2 {
		t.Errorf("the ring has %d oscillators", len(v.srcs))
	}
}
