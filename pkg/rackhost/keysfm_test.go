package rackhost

import (
	"math"
	"testing"
)

// TestTheEPianoHasNoOffset holds the FM layer to swinging about nothing. The
// e-piano's was off by 0.06 of full.
func TestTheEPianoHasNoOffset(t *testing.T) {
	r := newRack(t)
	set(t, r, "syn-preset", "epiano")
	p := r.sound.keys.p
	for _, midi := range []int{36, 57, 81} {
		v := startKey(&p, midi, 0, nil)
		sum, n := 0.0, sampleRate/2
		for j := range n {
			x, _ := v.next(j)
			if j >= sampleRate/10 {
				sum += x
			}
		}
		if dc := sum / float64(n-sampleRate/10); math.Abs(dc) > 0.004 {
			t.Errorf("note %d is off by %.4f", midi, dc)
		}
	}
}
