//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// The page's reverb is the native rack's, sample for sample, on both sides,
// also of a sound that is stereo from its middle on, and it falls silent.
func TestTheWorkletIsTheReverb(t *testing.T) {
	const rate, size, n = 48000, 0.5, 128 * 180
	run := js.Global().Get("Function").New("src", "o", "n", `
		let made;
		new Function("AudioWorkletProcessor", "registerProcessor", "sampleRate", src)(
			class { constructor() { this.port = { postMessage() {} }; } }, (_, c) => { made = c; }, 48000);
		const p = new made({ processorOptions: o }), out = [[], []];
		for (let from = 0; from < n; from += 128) {
			const l = new Float32Array(128), r = new Float32Array(128);
			if (from === 0) l[0] = 1;
			if (from === 1280) r[0] = 1;
			const y = [new Float32Array(128), new Float32Array(128)];
			p.process([from === 0 ? [l] : from === 1280 ? [l, r] : []], [y]);
			out[0].push(...y[0]); out[1].push(...y[1]);
		}
		for (let i = 0; i < 2000; i++) p.process([[]], [[new Float32Array(128), new Float32Array(128)]]);
		return [out[0], out[1], p.still];`)
	got := run.Invoke(reverbWorklet, reverbOptions(rate, size), n)
	want := keysynth.ReverbImpulse(rate, size)
	for i := range want[:n] {
		right := float64(want[i])
		if i >= 1280 {
			right += float64(want[i-1280])
		}
		if d := math.Abs(got.Index(0).Index(i).Float() - float64(want[i])); d > 1e-6 {
			t.Fatalf("sample %d is %v off on the left", i, d)
		}
		if d := math.Abs(got.Index(1).Index(i).Float() - right); d > 1e-6 {
			t.Fatalf("sample %d is %v off on the right", i, d)
		}
	}
	if still := got.Index(2).Int(); still < 60 {
		t.Errorf("it is still ringing five seconds on, at %d", still)
	}
}
