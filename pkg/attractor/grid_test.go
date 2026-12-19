package attractor

import (
	"math"
	"slices"
	"strconv"
	"testing"
)

// Every count the dial offers has a shape that holds it with no row left
// empty, the counts by value keep their old positions, and the ring turns
// through them smallest first.
func TestGridShapesHoldEveryCount(t *testing.T) {
	if !slices.Equal(GridCounts[:5], []int{1, 2, 4, 9, 16}) {
		t.Errorf("the first five values are %v: a link's view-n would change size", GridCounts[:5])
	}
	if len(GridCountOrder) != len(GridCounts) || len(GridCountRing) != len(GridCounts) {
		t.Fatalf("%d counts, %d in the order, %d on the ring", len(GridCounts), len(GridCountOrder), len(GridCountRing))
	}
	last := 0
	for k, v := range GridCountOrder {
		n := GridCounts[v]
		if n <= last {
			t.Errorf("the dial turns from %d to %d", last, n)
		}
		last = n
		if GridCountRing[k] != strconv.Itoa(n) {
			t.Errorf("ring position %d says %q for %d cells", k, GridCountRing[k], n)
		}
	}
	want := map[int][2]int{1: {1, 1}, 2: {2, 1}, 3: {3, 1}, 4: {2, 2}, 6: {3, 2}, 8: {4, 2}, 9: {3, 3}, 12: {4, 3}, 16: {4, 4}}
	for _, n := range GridCounts {
		for _, tall := range []bool{false, true} {
			cols, rows := GridShapeFor(n, tall)
			w := want[n]
			if tall {
				w[0], w[1] = w[1], w[0]
			}
			if cols != w[0] || rows != w[1] {
				t.Errorf("%d cells, tall %v: %dx%d, want %dx%d", n, tall, cols, rows, w[0], w[1])
			}
			if cols*rows < n || cols*(rows-1) >= n {
				t.Errorf("%d cells in %dx%d: does not hold them, or a row is empty", n, cols, rows)
			}
		}
	}
}

// The cell under a point is the one whose rect holds it; a gutter is none.
func TestGridCellAtFindsTheCellUnderThePoint(t *testing.T) {
	xs, _ := GridEdges(100, 3, 2)
	var cells [][4]int
	for _, x := range xs {
		cells = append(cells, [4]int{x[0], 0, x[1], 50})
	}
	for _, c := range []struct{ x, y, want int }{{0, 0, 0}, {40, 10, 1}, {99, 49, 2}, {32, 10, -1}, {50, 50, -1}} {
		if got := GridCellAt(cells, c.x, c.y); got != c.want {
			t.Errorf("(%d, %d) is in cell %d, want %d", c.x, c.y, got, c.want)
		}
	}
}

// A cell's label is its value in the parameter's units, across first, and
// the coloring's name for a coloring sweep.
func TestGridCellLabelSaysTheCellsValues(t *testing.T) {
	s := GridSweep{Model: "torus", Across: "torus-R", Lo: 0, Hi: 1}
	if got := s.CellLabel(0, 4, 2); got != "R 0.1" {
		t.Errorf("first cell of R: %q", got)
	}
	if got := s.CellLabel(3, 4, 2); got != "R 5" {
		t.Errorf("last cell of R: %q", got)
	}
	s.Down = "torus-stacks"
	if got := s.CellLabel(3, 4, 2); got != "R 5 · stacks 100" {
		t.Errorf("two axes, last cell: %q", got)
	}
	if got := s.CellLabel(1, 4, 2); got != "R 5 · stacks 3" {
		t.Errorf("two axes, top right: %q", got)
	}
	s = GridSweep{Model: "torus", Across: SweepMap, Down: SweepSrc, Lo: 0, Hi: 1}
	if got := s.CellLabel(0, 4, 2); got != "map 2-color · src audio" {
		t.Errorf("colorings: %q", got)
	}
	s = GridSweep{Model: "lorenz", Across: SweepStart, Lo: 0, Hi: 1}
	if got := s.CellLabel(0, 2, 2); got != "ε 0" {
		t.Errorf("a start sweep's first cell: %q", got)
	}
	if got := s.CellLabel(1, 2, 2); got != "ε 1.0e-01" {
		t.Errorf("a start sweep's last cell: %q", got)
	}
	if got := (GridSweep{Model: "torus"}).CellLabel(0, 4, 2); got != "" {
		t.Errorf("nothing swept, yet the label is %q", got)
	}
}

func TestSweepValueTextKeepsThreeOrFourFigures(t *testing.T) {
	for _, c := range []struct {
		v    float32
		want string
	}{{0.1432, "0.143"}, {5.7, "5.7"}, {5.0, "5"}, {23.44, "23.4"}, {240, "240"}, {-0.5, "-0.5"}, {0, "0"}, {-0.0001, "0"}} {
		if got := SweepValueText(c.v); got != c.want {
			t.Errorf("%v reads %q, want %q", c.v, got, c.want)
		}
	}
}

// Geometric spacing puts the middle cell at the range's geometric mean, and
// SweepT takes a value back to its place either way.
func TestSweepValueIsEvenOrGeometric(t *testing.T) {
	v, _ := SweepValue("takens", "takens-tau", 0.5, false)
	if math.Abs(float64(v)-256.5) > 1e-3 {
		t.Errorf("τ half way, evenly: %v", v)
	}
	v, _ = SweepValue("takens", "takens-tau", 0.5, true)
	if math.Abs(float64(v)-math.Sqrt(512)) > 1e-3 {
		t.Errorf("τ half way, in ratios: %v, want %v", v, math.Sqrt(512))
	}
	if !SweepLogFits("takens", "takens-tau") || SweepLogFits("torus", "torus-roll") {
		t.Error("log fits a range above zero and no other")
	}
	// A range through zero stays even with log on.
	a, _ := SweepValue("torus", "torus-roll", 0.5, true)
	if a != 0 {
		t.Errorf("roll half way with log on: %v", a)
	}
	for _, log := range []bool{false, true} {
		for _, tt := range []float32{0, 0.25, 0.5, 1} {
			v, _ := SweepValue("takens", "takens-tau", tt, log)
			back, ok := SweepT("takens", "takens-tau", v, log)
			if !ok || math.Abs(float64(back-tt)) > 1e-4 {
				t.Errorf("log %v: %v → %v → %v", log, tt, v, back)
			}
		}
	}
}

// A shift click narrows the span to the cell's neighbors' values; at an end
// the cell itself is the end; a backwards sheet stays backwards.
func TestGridNarrowZoomsIntoTheCell(t *testing.T) {
	s := GridSweep{Model: "torus", Across: "torus-R", Lo: 0, Hi: 1}
	near := func(a, b float32) bool { return math.Abs(float64(a-b)) < 1e-5 }
	lo, hi, ok := s.Narrow(2, 9, 3) // a lone sweep of nine: cell 2 is at 0.25
	if !ok || !near(lo, 0.125) || !near(hi, 0.375) {
		t.Errorf("cell 2 of 9: %v..%v %v", lo, hi, ok)
	}
	lo, hi, _ = s.Narrow(0, 9, 3)
	if !near(lo, 0) || !near(hi, 0.125) {
		t.Errorf("the first cell: %v..%v", lo, hi)
	}
	s.Down = "torus-r" // two axes: the column's neighbors
	lo, hi, _ = s.Narrow(4, 9, 3)
	if !near(lo, 0) || !near(hi, 1) {
		t.Errorf("the middle of a 3x3: %v..%v", lo, hi)
	}
	s = GridSweep{Model: "torus", Across: "torus-R", Lo: 0.8, Hi: 0.4}
	lo, hi, _ = s.Narrow(1, 3, 3)
	if !near(lo, 0.8) || !near(hi, 0.4) {
		t.Errorf("a backwards sheet's middle: %v..%v", lo, hi)
	}
	lo, hi, _ = s.Narrow(0, 3, 3)
	if !(lo > hi) || !near(lo, 1) || !near(hi, 0.6) {
		t.Errorf("a backwards sheet's first cell: %v..%v", lo, hi)
	}
	if _, _, ok := (GridSweep{Model: "torus"}).Narrow(0, 4, 2); ok {
		t.Error("nothing swept, yet the span narrowed")
	}
}

// A double click puts the cell's values on the knobs: the parameter's own
// value, or the coloring's select value.
func TestGridPromoteGivesTheCellsKnobs(t *testing.T) {
	s := GridSweep{Model: "torus", Across: "torus-R", Down: SweepMap, Lo: 0, Hi: 1}
	got := s.Promote(3, 4, 2)
	if got["torus-R"] != "5" || got["gradient-colors"] != "10" || len(got) != 2 {
		t.Errorf("the last cell promotes to %v", got)
	}
	s = GridSweep{Model: "lorenz", Across: SweepStart, Lo: 0, Hi: 1}
	if got := s.Promote(1, 2, 2); len(got) != 0 {
		t.Errorf("a start sweep has no knob, yet promotes %v", got)
	}
}

// The drift carries each cell along and folds it back at each end: no cell
// leaves the span and none jumps, and a round trip brings it home.
func TestGridDriftFoldsAtTheEnds(t *testing.T) {
	for _, c := range []struct{ frac, off, want float32 }{
		{0, 0, 0}, {0.5, 0, 0.5}, {0.25, 0.5, 0.75}, {0.75, 0.5, 0.75}, {1, 0.5, 0.5}, {0.5, 2, 0.5}, {0.25, -0.5, 0.25},
	} {
		if got := SweepDriftFrac(c.frac, c.off); math.Abs(float64(got-c.want)) > 1e-5 {
			t.Errorf("%v carried %v: %v, want %v", c.frac, c.off, got, c.want)
		}
	}
	off, prev := float32(0), SweepDriftFrac(0.3, 0)
	for range 400 {
		off = SweepDriftStep(off, 0.37, 1.0/60)
		got := SweepDriftFrac(0.3, off)
		if got < 0 || got > 1 || math.Abs(float64(got-prev)) > 0.37/60+1e-4 {
			t.Fatalf("the cell went from %v to %v", prev, got)
		}
		prev = got
	}
	if off < 0 || off >= 2 {
		t.Errorf("the offset ran to %v", off)
	}
	// A start sweep does not drift.
	s := GridSweep{Model: "lorenz", Across: SweepStart, Lo: 0, Hi: 1, Offset: 0.3}
	if a, _ := s.CellT(1, 2, 2); a != 1 {
		t.Errorf("a start sweep's last cell drifted to %v", a)
	}
}
