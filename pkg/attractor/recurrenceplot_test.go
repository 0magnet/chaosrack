package attractor

import (
	"math"
	"testing"
)

// Silence draws no recurrence, where it drew a solid white square, and a
// tone still draws its stripes.
func TestSilenceRecursNowhere(t *testing.T) {
	const sr = 48000
	r := NewRecurrence()
	need := r.AudioNeed(sr, 5)
	ring := make([]float32, need)
	if !r.FromAudio(ring, need, sr, 5) {
		t.Fatal("a window of silence was not plotted")
	}
	for i, b := range r.Matrix() {
		if b != 0 {
			t.Fatalf("silence recurs at %d", i)
		}
	}
	for i := range ring {
		ring[i] = float32(0.5 * math.Sin(2*math.Pi*196*float64(i)/sr))
	}
	r.FromAudio(ring, need, sr, 5)
	lit := 0
	for _, b := range r.Matrix() {
		if b != 0 {
			lit++
		}
	}
	if lit == 0 || lit == len(r.Matrix()) {
		t.Errorf("a tone recurs at %d of %d points", lit, len(r.Matrix()))
	}
}
