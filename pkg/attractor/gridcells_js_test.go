//go:build js && wasm && !canvasonly

package attractor

import (
	"slices"
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// cellsOf puts the page on a grid of four cells of mode, with none of them set.
func cellsOf(t *testing.T, mode string) *GridCells {
	t.Helper()
	saveSweepState(t)
	savedMode, savedN, savedHand := run.selectedMode, grid.countF, grid.hand
	t.Cleanup(func() { run.selectedMode, grid.countF, grid.hand = savedMode, savedN, savedHand })
	run.selectedMode, grid.countF, grid.hand = mode, 2, gridHand{}
	return &grid.hand.cells
}

// What is set by hand for a cell is in force for its pass, over the sweep's,
// and what every cell has comes back after it.
func TestACellsOwnValueBeatsTheSweepForItsPass(t *testing.T) {
	c := cellsOf(t, "lorenz")
	savedR := dynamics.LorenzR
	savedSrc, savedMap := style.gradientSource, style.gradientColors
	t.Cleanup(func() {
		dynamics.LorenzR, style.gradientSource, style.gradientColors = savedR, savedSrc, savedMap
	})
	dynamics.LorenzR, style.gradientSource, style.gradientColors = 28, 2, 2
	sweepTo(t, "lorenz", "lorenz-r")
	c.Set(1, "lorenz-r", 14)
	c.Set(1, gridCellMap, 8)
	for i := range 4 {
		restore := applySweep("lorenz", i, 4)
		swept := dynamics.LorenzR
		undo := grid.cellApply("lorenz", i)
		if i == 1 {
			if dynamics.LorenzR != 14 || style.gradientColors != 8 {
				t.Errorf("cell B is drawn at rho %v in map %d, want 14 in 8", dynamics.LorenzR, style.gradientColors)
			}
		} else if dynamics.LorenzR != swept || style.gradientColors != 2 {
			t.Errorf("cell %s took cell B's settings", GridCellName(i))
		}
		undo()
		restore()
	}
	if dynamics.LorenzR != 28 || style.gradientColors != 2 {
		t.Errorf("the shared settings came back as rho %v, map %d", dynamics.LorenzR, style.gradientColors)
	}
}

// A dial stands at three positions far apart in three cells.
func TestADialAtThreePositions(t *testing.T) {
	c := cellsOf(t, "padic")
	p := paramValue("padic", "padic-levels")
	was := *p
	t.Cleanup(func() { *p = was })
	for i, v := range map[int]float64{0: 1, 1: 4, 3: 8} {
		c.Set(i, "padic-levels", v)
	}
	*p = 6
	var got []float32
	for i := range 4 {
		undo := grid.cellApply("padic", i)
		got = append(got, *p)
		undo()
	}
	if !slices.Equal(got, []float32{1, 4, 6, 8}) || *p != 6 {
		t.Errorf("the cells are drawn at %v and the knob left at %v", got, *p)
	}
}

// Only the cells whose constants differ run a path of their own, after those
// that share one.
func TestOnlyTheCellsThatDifferRunAPath(t *testing.T) {
	c := cellsOf(t, "lorenz")
	if _, count := grid.cellPaths("lorenz", 4); count != 0 {
		t.Errorf("%d cells run paths of their own with nothing set", count)
	}
	c.Set(1, "lorenz-r", 60)
	c.Set(2, gridCellMap, 8)
	own, count := grid.cellPaths("lorenz", 4)
	if count != 1 || !own[1] {
		t.Errorf("%d cells run paths, B %v; want B alone", count, own[1])
	}
	if order, unseen := gridPassOrder(own, [GridMax]bool{}, 4); !slices.Equal(order, []int{0, 2, 3, 1}) || unseen {
		t.Errorf("they are drawn in order %v, the shared one unseen %v", order, unseen)
	}
	sweepTo(t, "lorenz", "lorenz-s")
	own, count = grid.cellPaths("lorenz", 4)
	if _, unseen := gridPassOrder(own, [GridMax]bool{}, 4); count != 4 || !unseen {
		t.Errorf("under a sweep of a constant %d of 4 run paths, the shared one unseen %v", count, unseen)
	}
}

// A cell with a model of its own is drawn last, from buffers of its own, with
// its knobs on that model, and Model Out plays it while it is in focus.
func TestACellDrawsAModelOfItsOwn(t *testing.T) {
	c := cellsOf(t, "lorenz")
	if _, count, _ := grid.cellsApart("lorenz", 4); count != 0 {
		t.Errorf("%d cells have models of their own with none given", count)
	}
	c.ModelSet(1, "rossler", "lorenz", ModelColors{}, false)
	c.ModelSet(2, "mira", "lorenz", ModelColors{}, false)
	c.Set(0, "lorenz-r", 60)
	own, _ := grid.cellPaths("lorenz", 4)
	apart, count, pathed := grid.cellsApart("lorenz", 4)
	if count != 2 || !apart[1] || !apart[2] || pathed != 2 || own[1] || own[2] {
		t.Fatalf("%d cells apart %v, %d of them paths, and %v run the rack's", count, apart, pathed, own)
	}
	if order, unseen := gridPassOrder(own, apart, 4); !slices.Equal(order, []int{3, 0, 1, 2}) || unseen {
		t.Errorf("they are drawn in order %v, the shared one unseen %v", order, unseen)
	}
	p := paramValue("rossler", "rossler-c")
	was := *p
	c.Set(1, "rossler-c", 9)
	undo := grid.cellApply("lorenz", 1)
	at := *p
	undo()
	if at != 9 || *p != was {
		t.Errorf("Rössler's c is %v in the cell's pass and %v after it", at, *p)
	}
	c.Focus = 2
	if grid.panelMode() != "rossler" || grid.modelHeard() != "rossler" || !grid.cellHolds("rossler-c") || grid.cellHolds("lorenz-r") {
		t.Errorf("in focus the panel shows %s and Model Out plays %s", grid.panelMode(), grid.modelHeard())
	}
	c.Focus = 0
	if grid.panelMode() != "lorenz" || grid.modelHeard() != "lorenz" {
		t.Errorf("with FOCUS on all the panel shows %s", grid.panelMode())
	}
}

// A path's ring keeps the newest points in the order they were run, however
// many a frame adds.
func TestAGridRingKeepsTheNewestPoints(t *testing.T) {
	var r gridRing
	r.reset(5)
	for i := range 8 {
		r.put([3]float32{float32(i)})
	}
	if r.filled != 5 || r.fresh != 5 || r.head != 3 {
		t.Fatalf("%d points kept, %d new, the next in slot %d", r.filled, r.fresh, r.head)
	}
	for k := range 5 {
		if got := r.pts[(r.head+k)%5][0]; got != float32(k+3) {
			t.Errorf("point %d from the oldest is %v, want %d", k, got, k+3)
		}
	}
	r.fit = GridPathFit{Scale: 2}
	r.bake(3, 5)
	if r.verts[0] != 10 || r.verts[5*4] != r.verts[0] || r.verts[4*4+3] != 1 {
		t.Errorf("slot 0 is drawn at %v, the seam at %v, the last slot's share is %v", r.verts[0], r.verts[20], r.verts[19])
	}
}

// A scene sets the cells with FOCUS on all of them, and a text it cannot read
// leaves them as they were.
func TestTheCellsAreSetByNameOnThePage(t *testing.T) {
	c := cellsOf(t, "lorenz")
	if p := grid.cellsNamed("B:.m:rossler"); p != "" {
		t.Fatal(p)
	}
	if got := c.Model(1, "lorenz"); got != "rossler" {
		t.Errorf("cell B draws %s", got)
	}
	if p := grid.cellsNamed("B:.m:nothing"); p == "" || c.Model(1, "lorenz") != "rossler" {
		t.Errorf("a model there is none of was answered %q, and cell B draws %s", p, c.Model(1, "lorenz"))
	}
}

// A refit moves the camera and leaves the zoom, so the Zoom knob keeps what it
// says: written 0, it refused the 0 a scene set and the zoom stayed.
func TestARefitLeavesTheZoomKnob(t *testing.T) {
	knob, was, viewWas, modeWas := js.Global().Get("Object").New(), camPanel.cameraControl, view, run.selectedMode
	defer func() { camPanel.cameraControl, view, run.selectedMode = was, viewWas, modeWas }()
	view = newViewState()
	knob.Set("value", "42")
	camPanel.cameraControl, view.ctl.zoom, run.selectedMode = knob, 42, "lattice"
	view.autoFitCamera()
	if got := knob.Get("value").String(); got != "42" || view.ctl.zoom != 42 {
		t.Errorf("after a refit the knob says %s and the zoom is %v, want 42 on both", got, view.ctl.zoom)
	}
}
