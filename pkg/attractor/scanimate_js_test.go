//go:build js && wasm && !canvasonly

package attractor

import "testing"

func TestTheScanimateListensWithItsWaveOnSound(t *testing.T) {
	wave := scanimates.knobs[ScanimateWave]
	defer func(v float32) { *wave = v }(*wave)
	for at, want := range []bool{false, false, false, true} {
		*wave = float32(at)
		if got := modelListens(modelScanimate.Key); got != want {
			t.Errorf("at %d it listens: %v", at, got)
		}
	}
}
