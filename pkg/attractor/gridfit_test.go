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

// A sweep of a loop's layers gives the stage to those that hold something, a
// single one all of it.
func TestLoopSweepFillsTheStage(t *testing.T) {
	for _, loops := range [][]int{{2}, {0, 1}, {0, 2, 3}, {0, 1, 2, 3}} {
		s := GridSweep{Model: "takens", Across: SweepLoop, Hi: 1, Loops: loops}
		n := s.Shown(4)
		if n != len(loops) {
			t.Fatalf("%v: %d cells", loops, n)
		}
		cols, _ := GridShapeFor(n, false)
		for i, want := range loops {
			if got, ok := s.LoopLayer(i, 4, cols); !ok || got != want {
				t.Errorf("%v: cell %d shows layer %d, %v", loops, i, got, ok)
			}
			if tint := s.Tint(i, 4, cols, false); tint == nil || *tint != LoopTints[want] {
				t.Errorf("%v: cell %d is in the color %v", loops, i, tint)
			}
		}
		if n < 4 && !s.Empty(n, 4, cols) {
			t.Errorf("%v: cell %d is not empty", loops, n)
		}
	}
	four := GridSweep{Model: "takens", Across: SweepLoop, Hi: 1, Loops: []int{0, 1, 2, 3}}
	for _, c := range [][4]int{{1920, 1080, 2, 2}, {1920, 360, 4, 1}, {390, 844, 2, 2}, {200, 900, 1, 4}} {
		if cols, rows := four.Shape(4, c[0], c[1]); cols != c[2] || rows != c[3] {
			t.Errorf("four cells on %d by %d stand %d by %d", c[0], c[1], cols, rows)
		}
	}
	none := GridSweep{Model: "takens", Across: SweepLoop, Hi: 1}
	if n := none.Shown(4); n != 1 {
		t.Errorf("no layer: %d cells", n)
	}
	if none.Empty(0, 4, 1) || none.Tint(0, 4, 1, false) != nil {
		t.Error("no layer: the cell is not the model as it is")
	}
	if one := (GridSweep{Model: "takens", Across: SweepLoop, Hi: 1, Loops: []int{0}}); one.SheetAs(4, 2) == none.SheetAs(4, 2) {
		t.Error("a layer more does not fit the cells again")
	}
}

// An outline's span is what measuring it afresh gives, and it is measured again
// only when that would come out otherwise.
func TestOutlineSpanIsMeasuredWhenItChanges(t *testing.T) {
	outline := [][3]float64{{4, 0, 0}, {0, 1, 0}, {-1, -2, 3}}
	var kept OutlineSpan
	var last *GridSpan
	for i, c := range []struct {
		outline [][3]float64
		orient  mgl32.Mat4
		angle   [3]float32
		turning [3]bool
		aspect  float32
		again   bool
	}{
		{outline, mgl32.Ident4(), [3]float32{0.3, 1, 0}, [3]bool{false, true, false}, 2, true},
		{outline, mgl32.Ident4(), [3]float32{0.3, 2, 0}, [3]bool{false, true, false}, 2, false}, // only turned on
		{outline, mgl32.Ident4(), [3]float32{0.4, 2, 0}, [3]bool{false, true, false}, 2, true},
		{outline, mgl32.Ident4(), [3]float32{0.4, 2, 0}, [3]bool{}, 2, true},
		{outline, mgl32.Ident4(), [3]float32{0.4, 2.1, 0}, [3]bool{}, 2, true},
		{outline, mgl32.Ident4(), [3]float32{0.4, 2.1, 0}, [3]bool{}, 1.5, true},
		{outline, mgl32.HomogRotate3DX(1), [3]float32{0.4, 2.1, 0}, [3]bool{}, 1.5, true},
		{[][3]float64{{5, 0, 0}, {0, 1, 0}, {-1, -2, 3}}, mgl32.HomogRotate3DX(1), [3]float32{0.4, 2.1, 0}, [3]bool{}, 1.5, true},
	} {
		got := kept.Of(c.outline, c.orient, c.angle, c.turning, c.aspect, 0.4)
		if again := got != last; again != c.again {
			t.Errorf("step %d: measured again is %v, want %v", i, again, c.again)
		}
		last = got
		want := NewGridSpan(c.orient, c.angle, c.turning, c.aspect, 0.4)
		for _, p := range c.outline {
			want.Add(float32(p[0]), float32(p[1]), float32(p[2]))
		}
		if got.Span() != want.Span() {
			t.Errorf("step %d: span %v, want %v", i, got.Span(), want.Span())
		}
	}
}
