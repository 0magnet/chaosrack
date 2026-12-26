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
	if got := s.CellLabel(0, 4, 2); got != "map 2-color · src X" {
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
	got, _ := s.Promote(3, 4, 2)
	if got["torus-R"] != "5" || got["gradient-colors"] != "3" || len(got) != 2 {
		t.Errorf("the last cell promotes to %v", got)
	}
	s = GridSweep{Model: "lorenz", Across: SweepStart, Lo: 0, Hi: 1}
	if got, _ := s.Promote(1, 2, 2); len(got) != 0 {
		t.Errorf("a start sweep has no knob, yet promotes %v", got)
	}
	s = GridSweep{Model: "torus", Across: "palette-shift", Lo: 0, Hi: 1}
	if got, _ := s.Promote(0, 3, 3); got["palette-shift"] != "-1" {
		t.Errorf("the first cell of a shift sweep promotes %v", got)
	}
}

// A sweep over a list shows it in order, one entry a cell, none twice and
// none left out over its pages, and leaves the cells past its end empty.
func TestAListSweepShowsEveryEntryOnceInOrder(t *testing.T) {
	lists := map[string][]int{SweepSrc: SweepColorSources("stereo"), SweepMap: SweepColorMaps}
	for id, list := range lists {
		for _, down := range []bool{false, true} {
			for _, n := range GridCounts[1:] {
				cols, _ := GridShape(n)
				s := GridSweep{Model: "stereo", Lo: 0, Hi: 1}
				if down {
					s.Down = id
				} else {
					s.Across = id
				}
				var got []int
				for s.Page = range s.Pages(n, cols) {
					for i := range n {
						c := s.Cell(i, n, cols)
						p := c[0]
						if down {
							p = c[1]
						}
						if p.Past != s.Empty(i, n, cols) {
							t.Fatalf("%s in %d cells: cell %d empty is %v, past the end %v", id, n, i, s.Empty(i, n, cols), p.Past)
						}
						if !p.Past {
							got = append(got, p.Entry)
						}
					}
				}
				if !slices.Equal(got, list) {
					t.Errorf("%s in %d cells, down %v: %v, want %v", id, n, down, got, list)
				}
			}
		}
	}
}

// With both colorings swept, the pages show every pairing of the two once.
func TestTwoListsPageThroughEveryPairing(t *testing.T) {
	for _, n := range []int{4, 6, 9, 16} {
		cols, _ := GridShape(n)
		s := GridSweep{Model: "takens", Across: SweepMap, Down: SweepSrc, Lo: 0, Hi: 1}
		seen := map[[2]int]int{}
		for s.Page = range s.Pages(n, cols) {
			for i := range n {
				if c := s.Cell(i, n, cols); !s.Empty(i, n, cols) {
					seen[[2]int{c[0].Entry, c[1].Entry}]++
				}
			}
		}
		if want := len(SweepColorMaps) * len(SweepColorSources("takens")); len(seen) != want {
			t.Errorf("%d cells: %d pairings, want %d", n, len(seen), want)
		}
		for p, times := range seen {
			if times != 1 {
				t.Errorf("%d cells: %v shown %d times", n, p, times)
			}
		}
	}
}

// FROM and TO take a stretch of the list, backwards when TO is below FROM;
// the page wraps; the drift carries the entries round without repeating one.
func TestAListSweepsSpanPageAndDrift(t *testing.T) {
	entries := func(s GridSweep, n, cols int) (out []int) {
		for i := range n {
			if !s.Empty(i, n, cols) {
				out = append(out, s.Cell(i, n, cols)[0].Entry)
			}
		}
		return out
	}
	s := GridSweep{Model: "lorenz", Across: SweepMap, Lo: 1, Hi: 0}
	if got := entries(s, 4, 2); !slices.Equal(got, []int{11, 10, 9, 8}) {
		t.Errorf("backwards: %v", got)
	}
	s.Lo, s.Hi = 0, 1
	if got := s.PageText(4, 2); got != "next → 1/3" {
		t.Errorf("the button says %q", got)
	}
	if got := s.PageText(16, 4); got != "" {
		t.Errorf("one page, and the button says %q", got)
	}
	s.Page = 4
	if got := entries(s, 4, 2); !slices.Equal(got, []int{6, 7, 8, 9}) {
		t.Errorf("page 5 of 3: %v, want the second", got)
	}
	s.Page = 0
	for s.Offset = 0; s.Offset < 2; s.Offset += 0.13 {
		got := entries(s, 12, 4)
		slices.Sort(got)
		if !slices.Equal(got, SweepColorMaps) {
			t.Errorf("drifted %v: %v", s.Offset, got)
		}
	}
	s.Offset = 0
	lo, hi, ok := s.Narrow(2, 12, 4)
	s.Lo, s.Hi = lo, hi
	if got := entries(s, 12, 4); !ok || !slices.Equal(got, []int{3, 4, 5}) {
		t.Errorf("narrowed round the third map: %v", got)
	}
}

// The maps a sweep steps through are the ones the MAP dial has, a kind at a
// time, each named.
func TestTheSweptMapsAreEveryMapByKind(t *testing.T) {
	want := []int{2, 3, 4, 5, 6, 7, 8, 9, 10, 11}
	if !slices.Equal(SweepColorMaps, want) {
		t.Errorf("maps %v, want %v", SweepColorMaps, want)
	}
	for _, m := range want {
		if SweepColorMapNames[m] == "" {
			t.Errorf("map %d has no name", m)
		}
	}
}

// A source sweep offers a figure the axes it spreads along and no other, and
// no source twice; every one has a name.
func TestSourceSweepsOfferOnlyWhatColorsTheModel(t *testing.T) {
	for _, key := range CatalogKeys() {
		srcs := SweepColorSources(key)
		seen := map[int]bool{}
		for _, s := range srcs {
			if seen[s] || SweepColorSourceNames[s] == "" {
				t.Errorf("%s: source %d is there twice, or has no name", key, s)
			}
			seen[s] = true
		}
		fig, ok := StaticFigure(key, 4000)
		if !ok || len(srcs) == 0 || len(fig.Points) == 0 {
			continue
		}
		lo, hi := fig.Points[0], fig.Points[0]
		for _, p := range fig.Points {
			for a := range 3 {
				lo[a], hi[a] = min(lo[a], p[a]), max(hi[a], p[a])
			}
		}
		widest := max(hi[0]-lo[0], hi[1]-lo[1], hi[2]-lo[2])
		for a := range 3 {
			if key == "quasicrystal" && a == 2 {
				continue // flat but for ROOF and the last of its forms
			}
			if spread := hi[a]-lo[a] > 1e-3*widest; spread != seen[a] {
				t.Errorf("%s: spreads along axis %d: %v, offered: %v", key, a, spread, seen[a])
			}
		}
	}
}

// The numeric color settings are swept over their knobs' ranges on every
// model, and come after every target a link may already hold a position for.
func TestNumericColorSettingsAreSwept(t *testing.T) {
	ids, ring := GridSweepTargets("lorenz", true)
	if want := []string{"", SweepSrc, SweepMap, SweepStart}; !slices.Equal(ids[:4], want) || len(ids) != len(ring) {
		t.Errorf("lorenz offers %v", ids)
	}
	for _, p := range GridColorParams {
		if !slices.Contains(ids, p.ID) || !SweepColors(p.ID) {
			t.Errorf("%s is not a color sweep", p.ID)
		}
	}
	s := GridSweep{Model: "lorenz", Across: "ck-color-base-hue", Lo: 0, Hi: 1}
	if got := s.CellLabel(1, 3, 3); got != "start hue 180" {
		t.Errorf("the middle of a hue sweep reads %q", got)
	}
	if !SweepLogFits("lorenz", "rainbow-freq") || SweepLogFits("lorenz", "palette-shift") {
		t.Error("the period can be swept in ratios, the shift cannot")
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
