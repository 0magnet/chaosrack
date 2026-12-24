//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"math/rand/v2"
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// The page's guard is the native one, whose test proves its ceiling: the same
// samples come of the same knobs, turned at random, and of what is no number.
func TestTheFeedWorkletSoundsAsTheNativeRack(t *testing.T) {
	const rate, block = 48000.0, 128
	core := js.Global().Get("Function").New("o", "return new ("+keysFeedCore+")(o)").Invoke(keysFeedOptions(rate))
	native := keysynth.NewFeedSound(rate)
	floats := js.Global().Get("Float32Array")
	outL, outR := floats.New(block), floats.New(block)
	rnd := rand.New(rand.NewPCG(5, 5)) //nolint:gosec // a test's knobs
	n := 0
	var on bool
	var amount float64
	var p keysynth.Voicing
	for i := range 1500 {
		if i%100 == 0 {
			p = keysynth.Voicing{Drive: rnd.Float64(), Fold: rnd.Float64(), Vowel: rnd.Float64(), Mouth: rnd.Float64()}
			on, amount = i%500 != 400, rnd.Float64()
			core.Set("to", keysFeedTargets(on, amount, p, rate))
		}
		x, y := make([]float32, block), make([]float32, block)
		l, r := make([]float32, block), make([]float32, block)
		for j := range x {
			x[j], y[j] = float32(3*math.Sin(float64(n)*0.05)), float32(rnd.Float64()-0.5)
			if n%5000 == 0 {
				x[j], y[j] = float32(math.NaN()), float32(math.Inf(1))
			}
			n++
		}
		inL, inR := float32ArrayOf(x), float32ArrayOf(y)
		native.Run(on, amount, p, x, y, l, r)
		core.Call("run", inL, inR, outL, outR)
		for j := range l {
			gotL, gotR := outL.Index(j).Float(), outR.Index(j).Float()
			if !(math.Abs(gotL-float64(l[j])) < 1e-4 && math.Abs(gotR-float64(r[j])) < 1e-4) {
				t.Fatalf("sample %d is %g and %g, natively %g and %g", i*block+j, gotL, gotR, l[j], r[j])
			}
		}
	}
}
