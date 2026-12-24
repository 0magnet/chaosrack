//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

func TestTheToneWorkletSoundsAsTheNativeRack(t *testing.T) {
	const rate, block, level = 48000.0, 128, 0.2
	core := js.Global().Get("Function").New("o", "return new ("+keysToneCore+")(o)").Invoke(keysToneOptions(rate))
	native := keysynth.NewToneSound(rate)
	floats := js.Global().Get("Float32Array")
	outL, outR := floats.New(block), floats.New(block)
	levels := make([]float64, block)
	for i := range levels {
		levels[i] = level
	}
	settings := []keysynth.Voicing{{}, {Drive: 0.7}, {Drive: 0.2, Fold: 0.9}, {Fold: 0.4}, {}, {Fold: 1, Vowel: 0.6}, {Vowel: 1, Mouth: 0.7}, {}}
	n := 0
	for i := range 1600 {
		p := settings[i/200]
		l, r := make([]float32, block), make([]float32, block)
		for j := range l {
			at := float64(n) / rate
			l[j], r[j] = float32(0.2*math.Sin(2*math.Pi*440*at)), float32(0.1*math.Sin(2*math.Pi*330*at))
			n++
		}
		inL, inR := float32ArrayOf(l), float32ArrayOf(r)
		native.Run(p, levels, l, r)
		core.Set("to", keysToneTargets(p, level, rate))
		core.Call("run", inL, inR, outL, outR)
		for j := range l {
			gotL, gotR := outL.Index(j).Float(), outR.Index(j).Float()
			if math.Abs(gotL-float64(l[j])) > 1e-5 || math.Abs(gotR-float64(r[j])) > 1e-5 {
				t.Fatalf("sample %d is %g and %g, natively %g and %g", i*block+j, gotL, gotR, l[j], r[j])
			}
		}
	}
}

// Every knob of the Voice module's is one a saved preset holds.
func TestPresetsHoldTheVoiceModule(t *testing.T) {
	held := map[string]bool{}
	for _, c := range synthCells() {
		if k, ok := c.(synthKnob); ok {
			held[k.id] = true
		}
	}
	for _, id := range []string{"syn-glid", "syn-tch", "syn-atd", "syn-sync", "syn-driv", "syn-fold", "syn-ring", "syn-vowl", "syn-mout"} {
		if !held[id] || !keysynth.UserPresetHolds(id) {
			t.Errorf("a saved preset does not hold %s", id)
		}
	}
}
