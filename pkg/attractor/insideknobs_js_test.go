//go:build js && wasm && !canvasonly

package attractor

import "testing"

// A knob of the model inside has a position where the rack's of that model has one.
func TestTheKnobsInsideHaveThePositionsOfTheModels(t *testing.T) {
	for _, m := range InsideModels("") {
		for _, k := range InsideKnobs(m) {
			if of := InsideKnobOf(k.ID); bankHidden(of) == InsideKnobPlaced(k.ID) {
				t.Errorf("%s of %s: hidden in the bank %v, placed inside %v", of, m, bankHidden(of), InsideKnobPlaced(k.ID))
			}
		}
	}
}
