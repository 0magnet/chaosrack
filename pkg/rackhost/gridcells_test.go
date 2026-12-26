package rackhost

import (
	"bytes"
	"math"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// panelAt is what the panel shows control id at.
func panelAt(t *testing.T, r *Rack, id string) string {
	t.Helper()
	ctls, err := r.Controls()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range ctls {
		if c.ID == id {
			return c.Value
		}
	}
	t.Fatalf("no control %s", id)
	return ""
}

// cellBytes is cell i of a two by two grid's picture m.
func cellBytes(m []byte, i int) []byte {
	var out []byte
	for y := gridH / 2 * (i / 2); y < gridH/2*(i/2+1); y++ {
		at := 3 * (y*gridW + gridW/2*(i%2))
		out = append(out, m[at:at+3*gridW/2]...)
	}
	return out
}

// With FOCUS on a cell the knobs are that cell's: the others and what they
// share stay, the panel shows whose value it is, and reset, clear and BACK do
// what they say.
func TestAKnobTurnedInFocusIsTheCellsAlone(t *testing.T) {
	r := newRack(t)
	set(t, r, "auto-rotate", "0", "pause-sw", "1", r.selector, "torus", "view-n", "2")
	before := gridShot(t, r).Px
	set(t, r, "grid-focus", "2", "torus-R", "0.8", "gradient-colors", "4")
	if v := panelAt(t, r, "torus-R"); v != "0.8" {
		t.Errorf("the knob shows %s in focus", v)
	}
	set(t, r, "grid-focus", "0")
	after := gridShot(t, r).Px
	if v := panelAt(t, r, "torus-R"); v == "0.8" {
		t.Error("the shared knob was turned too")
	}
	if bytes.Equal(cellBytes(before, 1), cellBytes(after, 1)) {
		t.Error("cell B is drawn as before")
	}
	r.mu.Lock()
	if got := r.grid.hand.cells.Letters("torus-R", 4); got != "B" {
		t.Errorf("R is set in %q, want B", got)
	}
	r.mu.Unlock()
	set(t, r, "grid-focus", "2")
	r.mu.Lock()
	r.cellRelease("gradient-colors")
	r.mu.Unlock()
	if v, all := panelAt(t, r, "gradient-colors"), r.value("gradient-colors"); v != all {
		t.Errorf("reset, the ring shows %s, want the shared %s", v, all)
	}
	set(t, r, "cell-clear", "1")
	if v := panelAt(t, r, "torus-R"); v == "0.8" {
		t.Error("C left R set")
	}
	set(t, r, "grid-back", "1")
	if v := panelAt(t, r, "torus-R"); v != "0.8" {
		t.Errorf("BACK put R back to %s", v)
	}
}

// A sweep shows in a focused cell's knob, and a value set there beats it.
func TestAHandSetCellBeatsTheSweep(t *testing.T) {
	r := newRack(t)
	set(t, r, r.selector, "torus", "view-n", "2")
	sweepTo(t, r, "torus-R")
	set(t, r, "grid-focus", "4")
	r.mu.Lock()
	most, shown := r.ctls[r.byID["torus-R"]].Max, r.shownAt("torus-R")
	r.mu.Unlock()
	if math.Abs(shown-most) > 1e-3 {
		t.Errorf("the last cell's R shows %v, want the end of the sweep, %v", shown, most)
	}
	set(t, r, "torus-R", "0.7")
	r.mu.Lock()
	defer r.mu.Unlock()
	g := r.gridNow(gridW, gridH)
	if v := r.cellValues("torus", 3, g)["torus-R"]; v != 0.7 {
		t.Errorf("cell D is drawn at %v", v)
	}
	if got := g.labelText(3); !strings.Contains(got, "0.7") {
		t.Errorf("cell D's label says %q", got)
	}
}

// A flow's constant set in a cell gives it a path of its own, framed like the
// shared one, and no other.
func TestAFlowRunsAPathOfItsOwnInACell(t *testing.T) {
	r := newRack(t)
	set(t, r, "auto-rotate", "0", r.selector, "lorenz", "view-n", "2", "grid-focus", "3", "lorenz-r", "60")
	for range 3 {
		gridShot(t, r)
	}
	h := &r.grid.hand
	p := &h.paths[2]
	if h.paths[1].key != "" || p.key != "lorenz" || len(p.trail.pts) == 0 {
		t.Fatalf("cell C's path has %d points, cell B's is of %q", len(p.trail.pts), h.paths[1].key)
	}
	if !(p.framing.Fit.Scale < 0.9) {
		t.Errorf("the larger figure is drawn at %v", p.framing.Fit.Scale)
	}
	r.mu.Lock()
	shared := r.knob("lorenz-r")
	r.mu.Unlock()
	if shared != 28 {
		t.Errorf("the shared rho is %v", shared)
	}
	set(t, r, "grid-focus", "0", r.selector, "clifford", "clifford-a", "1")
	set(t, r, r.selector, "lorenz")
	if _, ok := h.cells.Own(2, "lorenz-r"); !ok {
		t.Error("cell C's rho was not kept for the model")
	}
}

// A route pushes a cell's knob about the cell's own value.
func TestARoutePushesACellAboutItsOwnValue(t *testing.T) {
	r := newRack(t)
	set(t, r, r.selector, "torus")
	r.mu.Lock()
	defer r.mu.Unlock()
	base := r.knob("torus-R")
	r.mod.over = map[string]float64{"torus-R": base + 0.1}
	r.cellOver = map[string]float64{"torus-R": 0.7}
	if v := r.number("torus-R"); math.Abs(v-0.8) > 1e-9 {
		t.Errorf("the cell is drawn at %v, want 0.8", v)
	}
}

// The cells come out of a link, and a link from before looks as it did.
func TestTheCellsComeOutOfALink(t *testing.T) {
	r := newRack(t)
	load := func(link string) {
		t.Helper()
		_, skipped, _, err := r.LinkLoad(link, false)
		if err != nil || len(skipped) > 0 {
			t.Fatalf("%s: %v, skipped %v", link, err, skipped)
		}
	}
	load("lorenz&vw=2&cs=B:r:60;C:.gc:8&fc=2")
	c := &r.grid.hand.cells
	if v := panelAt(t, r, "lorenz-r"); v != "60" || r.value("lorenz-r") != "28" || c.Letters("gradient-colors", 4) != "C" {
		t.Errorf("B's rho shows %s, the shared one is %s, MAP is set in %q", v, r.value("lorenz-r"), c.Letters("gradient-colors", 4))
	}
	load("lorenz&vw=2")
	if r.value("grid-focus") != "0" || c.Clearable(-1, "lorenz") {
		t.Error("a link without cells left some")
	}
	load("lorenz&vw=2&vl=0&vf=1&gc=8")
	if v := r.value("grid-focus"); v != "0" {
		t.Errorf("the old link's FOCUS came to %s", v)
	}
	if v, _ := c.Own(0, "gradient-colors"); v != 2 {
		t.Errorf("the old link's cell A is in map %v, want 2", v)
	}
	if v := panelAt(t, r, "gradient-colors"); v != "8" {
		t.Errorf("the old link's cell B is in map %s, want 8", v)
	}
}

// A scene from before FOCUS had a position for all cells still sets them.
func TestOldGridControlsAreStillTaken(t *testing.T) {
	r := newRack(t)
	set(t, r, "view-n", "2", "link-sw", "0", "focus-n", "1", "gradient-colors", "4")
	if v, _ := r.grid.hand.cells.Own(1, "gradient-colors"); v != 4 || r.value("grid-focus") != "2" {
		t.Errorf("cell B is in map %v with FOCUS at %s", v, r.value("grid-focus"))
	}
	set(t, r, "link-sw", "1")
	if v := r.value("grid-focus"); v != "0" {
		t.Errorf("LINK left FOCUS at %s", v)
	}
}

// The scene has an outline round the cell in focus, and a take has not.
func TestTheCellInFocusHasAnOutline(t *testing.T) {
	r := newRack(t)
	set(t, r, r.selector, "torus", "view-n", "2")
	if len(r.focusMarks(gridW, gridH)) != 0 {
		t.Error("an outline with FOCUS on all")
	}
	set(t, r, "grid-focus", "4")
	marks := r.focusMarks(gridW, gridH)
	if len(marks) != 5 || marks[4].text != "D" || marks[0].y < gridH/2 || marks[0].x < gridW/2 {
		t.Errorf("the outline of cell D is %+v", marks)
	}
	if n := len(r.gridLabelMarks(gridW, gridH, true)); n != 0 {
		t.Errorf("a take has %d marks", n)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, sig := r.cellMarks(4); !strings.Contains(sig, "torus-R") {
		t.Errorf("the panel marks %q", sig)
	}
}

// A scene gives every cell its own model at once, before or after the grid is
// made, and a model or a cell there is none of is refused.
func TestTheCellsAreSetByName(t *testing.T) {
	r := newRack(t)
	set(t, r, "auto-rotate", "0", "pause-sw", "1", "grid-lbl", "0", r.selector, "torus",
		attractor.GridCellsControl, "B:.m:hopf,rings:8;D:.m:polyhedron,.gc:4", "view-n", "2")
	gridShot(t, r)
	r.mu.Lock()
	for i, want := range []string{"torus", "hopf", "torus", "polyhedron"} {
		if got := r.grid.hand.cells.Model(i, "torus"); got != want {
			t.Errorf("cell %d draws %s, want %s", i, got, want)
		}
	}
	if v, ok := r.grid.hand.cells.Own(1, "hopf-rings"); !ok || v != 8 {
		t.Errorf("cell B has %v rings, %v", v, ok)
	}
	r.mu.Unlock()
	for _, bad := range []string{"B:.m:nothing", "Z:.m:hopf", "hopf"} {
		if err := r.Set(attractor.GridCellsControl, bad); err == nil {
			t.Errorf("%q was taken", bad)
		}
	}
	set(t, r, attractor.GridCellsControl, "")
	r.mu.Lock()
	defer r.mu.Unlock()
	if n := r.grid.hand.cells.ApartCount("torus", 4); n != 0 {
		t.Errorf("cleared, %d cells still have a model of their own", n)
	}
}
