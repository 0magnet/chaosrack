//go:build js && wasm && !canvasonly

package attractor

import "testing"

// SPREAD takes the capture off RACK, and a station tuned after it is heard
// there all the same. A capture a hand took off stays off.
func TestAStationIsHeardWhileSpreadIsOn(t *testing.T) {
	before, on := pinsCopied(), mixSpread.on
	t.Cleanup(func() {
		mixSpread.on = on
		for row := range before {
			copy(mixer.pin[row], before[row])
		}
	})
	l, r := mixSrcIndex("cl"), mixSrcIndex("cr")
	for _, spread := range []bool{true, false} {
		mixSpread.on = spread
		mixer.pin[mixRackL][l], mixer.pin[mixRackR][r] = 0, 0
		mixSpreadHearsRadio()
		if heard := mixer.pin[mixRackL][l] == 1 && mixer.pin[mixRackR][r] == 1; heard != spread {
			t.Errorf("SPREAD %v: the station is heard: %v", spread, heard)
		}
	}
}
