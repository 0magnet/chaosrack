package rasterview

import (
	"slices"
	"testing"
)

// The brighter lines are drawn last, and one dark at both ends not at all.
func TestLitOrder(t *testing.T) {
	lights := []float32{1, 1, 0, 0, 0.3, 0.3}
	got := litOrder([]uint16{0, 1, 1, 2, 2, 3, 3, 4, 4, 5}, lights)
	if want := []uint16{3, 4, 4, 5, 0, 1, 1, 2}; !slices.Equal(got, want) {
		t.Errorf("drawn in the order %v, want %v", got, want)
	}
}
