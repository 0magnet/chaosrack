//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"syscall/js"
	"testing"
)

// The page takes the same samples into the effects as the Go ones do.
func TestThePageHoldsTheEffectsInputAlike(t *testing.T) {
	in := []float64{0.25, math.NaN(), math.Inf(1), math.Inf(-1), 5000, -5000, 0}
	list := js.Global().Get("Float32Array").New(len(in))
	for i, v := range in {
		list.SetIndex(i, v)
	}
	out := js.Global().Get("Function").New("x", "o", "const y = [new Float32Array(x.length), new Float32Array(x.length)];"+
		"new ("+effectsInputCore+")(o).run(x, x, y[0], y[1]); return y;").Invoke(list, effectsInputKind.options(48000))
	for side := range 2 {
		for i, v := range in {
			if got, want := out.Index(side).Index(i).Float(), float64(effectsInput(float32(v))); got != want {
				t.Errorf("side %d takes %g as %g, want %g", side, v, got, want)
			}
		}
	}
}
