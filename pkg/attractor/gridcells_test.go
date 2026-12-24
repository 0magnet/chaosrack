package attractor

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// A cell keeps its own values apart from the rest, and gives them up one at a
// time or all together.
func TestGridCellsKeepAndGiveUpTheirValues(t *testing.T) {
	var c GridCells
	c.Set(1, "lorenz-r", 60)
	c.Set(1, "gradient-colors", 8)
	c.Set(3, "lorenz-r", 14)
	if v, ok := c.Own(1, "lorenz-r"); !ok || v != 60 {
		t.Errorf("cell B's rho is %v, %v", v, ok)
	}
	if _, ok := c.Own(0, "lorenz-r"); ok {
		t.Error("cell A has a rho nobody set")
	}
	if got := c.Letters("lorenz-r", 4); got != "BD" {
		t.Errorf("rho is set in %q, want BD", got)
	}
	was := c.Copy()
	if !c.Release(1, "lorenz-r") || c.Release(1, "lorenz-r") {
		t.Error("one value is released once")
	}
	c.Clear(3, "lorenz")
	if c.Clearable(3, "lorenz") || !c.Clearable(-1, "lorenz") {
		t.Error("clearing D left it something, or took B's color")
	}
	if got := was.Letters("lorenz-r", 4); got != "BD" {
		t.Errorf("the copy changed with it: %q", got)
	}
	// Another model's knobs are kept for when it is back.
	was.Clear(-1, "clifford")
	if !was.Clearable(1, "lorenz") || was.GridCellColored(1) {
		t.Error("clearing under another model took this one's constants, or left the colors")
	}
}

// FOCUS is on all cells unless there is a cell where it points.
func TestGridFocusStaysOnTheGrid(t *testing.T) {
	for _, want := range []struct{ focus, n, at int }{{0, 4, 0}, {4, 4, 4}, {5, 4, 0}, {1, 1, 0}, {16, 16, 16}, {-1, 4, 0}} {
		c := GridCells{Focus: want.focus}
		c.Within(want.n)
		if c.Focus != want.at {
			t.Errorf("FOCUS %d on %d cells is %d, want %d", want.focus, want.n, c.Focus, want.at)
		}
	}
	if got := GridFocusNames(4); !slices.Equal(got, []string{"all", "A", "B", "C", "D"}) {
		t.Errorf("FOCUS's positions are %v", got)
	}
}

// A link carries the cells shown and brings back the same ones.
func TestGridCellsGoThroughALink(t *testing.T) {
	var c GridCells
	c.Set(1, "lorenz-r", 45.5)
	c.Set(2, "gradient-colors", 8)
	c.Set(2, "ck-color-base-hue", 120)
	c.Set(9, "lorenz-r", 3)
	c.Set(1, "clifford-a", 1)
	text := c.Link("lorenz", 4, nil)
	if text != "B:r:45.5;C:.gc:8,.sh:120" {
		t.Errorf("the link says %q", text)
	}
	if c.Link("lorenz", 1, nil) != "" {
		t.Error("a grid of one cell has cells in its link")
	}
	var back GridCells
	back.LinkRead("lorenz", text)
	if again := back.Link("lorenz", 4, nil); again != text {
		t.Errorf("it came back as %q", again)
	}
	// Out of range, unknown and broken parts do no harm.
	var odd GridCells
	odd.LinkRead("lorenz", "B:r:9999,zz:1,r:NaN;Z:r:2;b:r:2;;C:.gc:77;D")
	if got := odd.Link("lorenz", 16, nil); got != "B:r:60" {
		t.Errorf("a broken link gave %q, want rho at its end", got)
	}
}

// Every knob a cell can have goes through a link, whatever the model.
func TestEveryCellKnobGoesThroughALink(t *testing.T) {
	for m := range modeInfo {
		for _, p := range GridCellKnobs(m) {
			var c, back GridCells
			c.Set(0, p.ID, float64(p.Max))
			back.LinkRead(m, c.Link(m, 4, nil))
			if v, ok := back.Own(0, p.ID); !ok || math.Abs(v-float64(p.Max)) > 1e-3*math.Max(1, math.Abs(v)) {
				t.Errorf("%s %s came back as %v, %v, want %v", m, p.ID, v, ok, p.Max)
			}
		}
	}
}

// A link from when cells were LINKED or not looks as it did: each cell's color
// source and map were its own, and the link has those of the one in focus.
func TestAnOldGridLinkKeepsItsColors(t *testing.T) {
	if _, ok := GridCellsOld("lorenz&vw=2&gc=8"); ok {
		t.Error("a linked grid has cells of its own")
	}
	if _, ok := GridCellsOld("lorenz&vl=0&gc=8"); ok {
		t.Error("a grid of one has cells of its own")
	}
	cells, ok := GridCellsOld("lorenz&vw=2&vl=0&vf=1&gc=8")
	if !ok || cells.Focus != 0 {
		t.Fatalf("FOCUS is on %d, %v, want all", cells.Focus, ok)
	}
	if got := cells.Label(GridSweep{Model: "lorenz"}, 0, 4, 2); got != "" {
		t.Errorf("a cell of an old link is labeled %q", got)
	}
	// 8 is what the shared ring holds after such a link, so B follows it and
	// the others are the two-color they were.
	for i, want := range []float64{2, 8, 2, 2} {
		v, own := cells.Own(i, gridCellMap)
		if !own {
			v = 8
		}
		if v != want {
			t.Errorf("cell %s's map is %v, want %v", GridCellName(i), v, want)
		}
	}
}

// What is set by hand stands in a cell's label in place of what the sweep has.
func TestACellsLabelSaysWhatItIsAt(t *testing.T) {
	var c GridCells
	c.Set(1, "lorenz-r", 14)
	s := GridSweep{Model: "lorenz", Across: "lorenz-r", Lo: 0, Hi: 1}
	if got := c.Label(s, 0, 4, 4); got != "ρ 1" {
		t.Errorf("the swept cell says %q", got)
	}
	if got := c.Label(s, 1, 4, 4); got != "ρ 14" {
		t.Errorf("the cell set by hand says %q", got)
	}
}

// A flow's constants can be swept, after what the dials offered before, so
// that an old link's position is still the same thing.
func TestAFlowSweepsItsConstantsLast(t *testing.T) {
	ids, _ := GridSweepTargets("lorenz", true)
	i := slices.Index(ids, "lorenz-r")
	if i < 0 || slices.Index(ids, SweepStart) > i || slices.Index(ids, "ck-color-top-hue") > i {
		t.Errorf("the dial offers %v", ids)
	}
	if v, ok := SweepValue("lorenz", "lorenz-r", 1, false); !ok || v != 60 {
		t.Errorf("rho at the end of its sweep is %v, %v", v, ok)
	}
	for _, id := range ids {
		if strings.HasSuffix(id, dynamics.IntegratorSuffix) {
			t.Error("the integrator, which every cell has together, is swept")
		}
	}
}

// A scene's cells are read whole, and what is not a cell or a model is named.
func TestGridCellsNamedRefusesWhatItDoesNotKnow(t *testing.T) {
	cells, err := GridCellsNamed("lorenz", "B:.m:rossler,c:9;C:r:45")
	if err != nil {
		t.Fatal(err)
	}
	if cells.Model(1, "lorenz") != "rossler" || cells.Model(2, "lorenz") != "lorenz" {
		t.Errorf("B draws %s and C %s", cells.Model(1, "lorenz"), cells.Model(2, "lorenz"))
	}
	if v, ok := cells.Own(2, "lorenz-r"); !ok || v != 45 {
		t.Errorf("C's r is %v, %v", v, ok)
	}
	if c, err := GridCellsNamed("lorenz", ""); err != nil || c.ApartCount("lorenz", GridMax) != 0 {
		t.Errorf("no cells came out as %d, %v", c.ApartCount("lorenz", GridMax), err)
	}
	for _, bad := range []string{"Q:.m:rossler", "B:.m:nothing", "rossler"} {
		if _, err := GridCellsNamed("lorenz", bad); err == nil {
			t.Errorf("%q was taken", bad)
		}
	}
}

// A camera fitted to FlowFit stands where a flow is as large as render has it.
func TestFlowFitStandsWhereRenderDoes(t *testing.T) {
	stand := func(model string, zoom float64) float64 {
		return float64(zoomedDist(float32(3*FlowFit(model, zoom)), float32(zoom)))
	}
	for _, model := range []string{"lorenz", "aizawa", "threescroll"} {
		near, far := stand(model, 40), stand(model, 0)
		if near <= 0 || near >= far {
			t.Errorf("%s: zoomed in the camera stands at %.1f, and at %.1f not zoomed", model, near, far)
		}
	}
	// The Lorenz reaches about 30 from its middle.
	if far := stand("lorenz", 0); far < 70 || far > 110 {
		t.Errorf("the Lorenz is looked at from %.1f, want about 90", far)
	}
	if got := FlowFit("torus", 0); got != 0 {
		t.Errorf("a model that is no flow is fitted at %v", got)
	}
}
