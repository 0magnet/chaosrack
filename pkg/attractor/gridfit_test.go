package attractor

import (
	"math"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
)

// A list with fewer entries than cells leaves no empty row: the grid takes the
// shape of what it shows.
func TestGridShownLeavesOutEmptyCells(t *testing.T) {
	s := GridSweep{Model: "lorenz", Across: SweepSrc, Down: SweepNone, Hi: 1}
	filled := 0
	for i := range 16 {
		if !s.Empty(i, 16, 16) {
			filled++
		}
	}
	if filled < 2 || filled >= 16 {
		t.Fatalf("the list fills %d of 16 cells, which tests nothing", filled)
	}
	if n := s.Shown(16); n != filled {
		t.Errorf("%d cells are shown for %d entries", n, filled)
	}
	if n := (GridSweep{Model: "lorenz", Across: SweepStart, Down: SweepNone, Hi: 1}).Shown(9); n != 9 {
		t.Errorf("a sweep of numbers shows %d of 9 cells", n)
	}
	for n := 2; n <= 16; n++ {
		if cols, rows := GridShape(n); cols*rows < n || cols*rows-n >= max(cols, 2) {
			t.Errorf("%d cells stand %d by %d", n, cols, rows)
		}
	}
}

// The span holds every point in the pose it has, and all the way round an axis
// the figures turn about.
func TestGridSpanHoldsTheFigure(t *testing.T) {
	long := func(turning [3]bool, aspect float32) float32 {
		s := NewGridSpan(mgl32.Ident4(), [3]float32{}, turning, aspect, 0)
		s.Add(4, 0, 0)
		s.Add(0, 1, 0)
		return s.Span()
	}
	for _, c := range []struct {
		turning [3]bool
		aspect  float32
		want    float32
	}{
		{[3]bool{}, 2, 2},                   // held: four across in a cell twice as wide
		{[3]bool{}, 1, 4},                   // a square cell
		{[3]bool{false, true, false}, 2, 2}, // about its height it is never wider
		{[3]bool{false, false, true}, 2, 4}, // about the line of sight it stands up
		{[3]bool{true, true, false}, 2, 4},  // every way
	} {
		if got := long(c.turning, c.aspect); math.Abs(float64(got-c.want)) > 1e-3 {
			t.Errorf("turning %v in a cell of %v: span %v, want %v", c.turning, c.aspect, got, c.want)
		}
	}
}
