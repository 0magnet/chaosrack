package attractor

import "testing"

// A slider's zero read back a rounding off splits no face.
func TestAKisOfAlmostZeroSplitsNoFace(t *testing.T) {
	at := func(kis float64) int {
		s, _ := PolySolid(3, 3, 0, 0, kis)
		return len(s.Verts)
	}
	if at(1e-15) != at(0) || at(0.25) == at(0) {
		t.Errorf("%d corners at 1e-15 and %d at 0.25, %d at 0", at(1e-15), at(0.25), at(0))
	}
}
