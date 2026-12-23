//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"testing"
)

// The bridge goes round without a jump, and says when there is nothing to hear.
func TestBridgeLoopHasNoSeam(t *testing.T) {
	x := make([]float32, bridgeSamples)
	if bridgeLoop(x) {
		t.Error("silence taken for a sound")
	}
	const step = 2 * math.Pi * 441.3 / 48000
	for i := range x {
		x[i] = float32(0.3 * math.Sin(step*float64(i)))
	}
	if !bridgeLoop(x) {
		t.Error("a tone taken for silence")
	}
	x = x[:bridgeSamples-bridgeSeam]
	for i := range x {
		if d := math.Abs(float64(x[(i+1)%len(x)] - x[i])); d > 0.3*step*1.5 {
			t.Fatalf("a jump of %.3f after sample %d", d, i)
		}
	}
}
