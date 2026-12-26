//go:build js && wasm && !canvasonly

package audiosrc

import (
	"math"
	"syscall/js"
	"testing"
)

// The page's limiter gives the samples the native one does.
func TestTheWorkletIsTheLimiter(t *testing.T) {
	run := js.Global().Get("Function").New("src", "n", "at", `
		let made;
		new Function("AudioWorkletProcessor", "registerProcessor", "sampleRate", src)(class {}, (_, c) => { made = c; }, 48000);
		const p = new made(), out = [];
		for (let from = 0; from < n; from += 128) {
			const l = new Float32Array(128), r = new Float32Array(128);
			for (let i = 0; i < 128; i++) { l[i] = at(from + i); r[i] = l[i] / 2; }
			const o = [new Float32Array(128), new Float32Array(128)];
			p.process([[l, r]], [o]);
			out.push(...o[0]);
		}
		return out;`)
	const n = 128 * 400
	l, r := limiterChord(n, 1.7)
	l[5000], r[5000], l[9000], r[9000] = float32(math.Inf(1)), float32(math.Inf(1)), float32(math.NaN()), float32(math.NaN())
	at := js.FuncOf(func(_ js.Value, a []js.Value) any { return limiterAt(l, a[0].Int()) })
	defer at.Release()
	got := run.Invoke(LimiterWorklet, n, at)
	var m Limiter
	m.Limit(l, r, 48000)
	for i := range l {
		if d := math.Abs(got.Index(i).Float() - float64(l[i])); !(d <= 1e-6) {
			t.Fatalf("sample %d is %v on the page, %v natively", i, got.Index(i).Float(), l[i])
		}
	}
}

func limiterAt(l []float32, i int) float64 { return float64(l[i]) }
