package rackhost

import (
	"strconv"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// The next button on the scene turns a map sweep's pages and comes back to
// the first, and the page is left when something else is swept.
func TestTheNextButtonTurnsTheMapsPages(t *testing.T) {
	r := newRack(t)
	set(t, r, "auto-rotate", "0", r.selector, "lorenz", "view-n", "2") // four cells
	sweepTo(t, r, "#map")
	const w, h = 640, 400
	page := func() string {
		if _, err := r.Scene(w, h, 1); err != nil {
			t.Fatal(err)
		}
		r.mu.Lock()
		defer r.mu.Unlock()
		return r.value("grid-page")
	}
	press := func() {
		t.Helper()
		r.mu.Lock()
		_, box, ok := r.gridNow(w, h).gridPager(w, h)
		r.mu.Unlock()
		if !ok {
			t.Fatal("no next button on a sweep of more maps than cells")
		}
		x, y := float64(box.Min.X+box.Dx()/2), float64(box.Min.Y+box.Dy()/2)
		for _, kind := range []string{"down", "up"} {
			if err := r.SceneAct(w, h, 1, x, y, kind, 0); err != nil {
				t.Fatal(err)
			}
		}
	}
	page()
	for _, want := range []string{"1", "2", "0", "1"} {
		press()
		if got := page(); got != want {
			t.Fatalf("the button turned to page %s, want %s", got, want)
		}
	}
	sweepTo(t, r, "#src")
	if got := page(); got != "0" {
		t.Errorf("a new sweep opens on page %s", got)
	}
	set(t, r, "view-n", "4") // sixteen cells hold them all
	r.mu.Lock()
	_, _, ok := r.gridNow(w, h).gridPager(w, h)
	r.mu.Unlock()
	if ok {
		t.Error("a next button with nothing on a next page")
	}
}

// Cells past the end of the list are left out, and on the last page of
// several they are left dark.
func TestCellsPastTheListAreEmpty(t *testing.T) {
	maps := len(attractor.SweepColorMaps)
	r := newRack(t)
	set(t, r, "auto-rotate", "0", r.selector, "lorenz", "view-n", "4", "grid-lbl", "0")
	sweepTo(t, r, "#map")
	for i, c := range cells(t, gridShot(t, r), maps) {
		if !drawn(c) {
			t.Errorf("cell %d of the %d with a map is dark", i, maps)
		}
	}
	set(t, r, "view-n", "2")
	sweepTo(t, r, "#map")
	set(t, r, "grid-page", strconv.Itoa((maps-1)/4))
	r.mu.Lock()
	g := r.gridNow(640, 400)
	r.mu.Unlock()
	if g.shown != 4 {
		t.Errorf("the last page is %d cells, want 4 as the others", g.shown)
	}
}

// A shape swept to its largest stays inside its cell: nothing is drawn along
// a cell's edge.
func TestSweptShapesStayInsideTheirCells(t *testing.T) {
	for _, sweep := range [][2]string{{"torus", "torus-R"}, {"torus", "torus-r"}, {"gyroid", "gyroid-cells"}, {"algebraic", "algebraic-size"}} {
		t.Run(sweep[1], func(t *testing.T) {
			r := newRack(t)
			set(t, r, "auto-rotate", "0", r.selector, sweep[0], "view-n", "4", "grid-lbl", "0")
			sweepTo(t, r, sweep[1])
			const w, h = 640, 400
			m, err := r.Scene(w, h, 1)
			if err != nil {
				t.Fatal(err)
			}
			r.mu.Lock()
			g := r.gridNow(w, h)
			r.mu.Unlock()
			for i, at := range gridCells(g, w, h) {
				for x := at.Min.X; x < at.Max.X; x++ {
					for _, y := range []int{at.Min.Y, at.Max.Y - 1} {
						if p := m.Px[3*(y*w+x):]; !isBack(p[:3]) {
							t.Fatalf("cell %d is cut off at its top or bottom", i)
						}
					}
				}
			}
		})
	}
}

// Each numeric color setting swept changes the color from cell to cell.
func TestNumericColorSweepsColorTheCells(t *testing.T) {
	for _, sweep := range []struct {
		id   string
		cmap int
	}{{"rainbow-freq", 4}, {"rainbow-freq", 8}, {"palette-shift", 8}, {"ck-color-base-hue", 2}, {"ck-color-mid-hue", 3}, {"ck-color-top-hue", 2}} {
		for _, model := range []string{"torus", "lorenz"} {
			r := newRack(t)
			set(t, r, "auto-rotate", "0", "pause-sw", "1", r.selector, model, "view-n", "3", "grid-lbl", "0", "gradient-colors", strconv.Itoa(sweep.cmap))
			sweepTo(t, r, sweep.id)
			cs := cells(t, gridShot(t, r), 9)
			if !drawn(cs[0]) || string(cs[0]) == string(cs[1]) || string(cs[1]) == string(cs[2]) {
				t.Errorf("%s, %s on map %d: neighbor cells are colored alike", model, sweep.id, sweep.cmap)
			}
		}
	}
}

// Shift moves the colors of every map, as on the page.
func TestPaletteShiftMovesEveryMap(t *testing.T) {
	for _, cmap := range []int{2, 3, 4, 8} {
		r := newRack(t)
		set(t, r, "auto-rotate", "0", "pause-sw", "1", r.selector, "torus", "gradient-colors", strconv.Itoa(cmap))
		before := string(gridShot(t, r).Px)
		set(t, r, "palette-shift", "0.4")
		if string(gridShot(t, r).Px) == before {
			t.Errorf("map %d: shift leaves the picture as it is", cmap)
		}
	}
}

// A figure that runs on past its first fit is still held by its cell.
func TestARunningFigureStaysInsideItsCell(t *testing.T) {
	for _, model := range []string{"hopalong", "sprott"} {
		r := newRack(t)
		// Its own clock: a slow machine would have a flow get to one of the far loops
		// that the fit leaves out (attractor.OpeningReach).
		now := time.Now()
		r.sound.mu.Lock()
		r.sound.now = func() time.Time { return now }
		r.sound.mu.Unlock()
		r.scene.mu.Lock()
		r.scene.last = now
		r.scene.mu.Unlock()
		set(t, r, "auto-rotate", "0", r.selector, model, "view-n", "4", "grid-lbl", "0")
		const w, h = 640, 400
		for range 12 {
			now = now.Add(time.Second / 60)
			if _, err := r.Scene(w, h, 1); err != nil {
				t.Fatal(err)
			}
		}
		m, err := r.Scene(w, h, 1)
		if err != nil {
			t.Fatal(err)
		}
		r.mu.Lock()
		at := gridCells(r.gridNow(w, h), w, h)[0]
		r.mu.Unlock()
		for x := at.Min.X; x < at.Max.X; x++ {
			for _, y := range []int{at.Min.Y, at.Max.Y - 1} {
				if p := m.Px[3*(y*w+x):]; !isBack(p[:3]) {
					t.Fatalf("%s is cut off at its cell's top or bottom", model)
				}
			}
		}
	}
}

// A sound model's surface swept is each cell's own, not the last cell's in
// all of them.
func TestASweptSurfaceIsEachCellsOwn(t *testing.T) {
	r := newRack(t)
	set(t, r, "auto-rotate", "0", r.selector, "harmony", "view-n", "2", "grid-lbl", "0")
	sweepTo(t, r, "harmony-fat")
	m, err := r.Scene(641, 401, 1)
	if err != nil {
		t.Fatal(err)
	}
	cs := cells(t, m, 4)
	if len(cs[0]) != len(cs[3]) {
		t.Fatal("the cells are of different sizes, which this cannot compare")
	}
	if !drawn(cs[0]) || string(cs[0]) == string(cs[3]) {
		t.Error("the thinnest torus is drawn as the fattest")
	}
}
