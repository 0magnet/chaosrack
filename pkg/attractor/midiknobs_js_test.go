//go:build js && wasm && !canvasonly

package attractor

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/led"
)

// The knobs a controller turns in every rack are the page's, in its order.
func TestMIDIModelKnobsAreThePages(t *testing.T) {
	for mode, params := range attractorParams {
		n := 0
		for _, p := range params {
			if led.StepDecimals(p.Step) == 0 {
				continue
			}
			k, ok := MIDIModelKnob(mode, n)
			if want := (MIDIKnob{p.ID, p.Min, p.Max, p.Step}); !ok || k != want {
				t.Errorf("%s: CC %d turns %v, want %v", mode, n+1, k, want)
			}
			n++
		}
		if k, ok := MIDIModelKnob(mode, n); ok {
			t.Errorf("%s has %v too many", mode, k)
		}
	}
}
