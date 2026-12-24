package rackhost

import (
	"strconv"
	"testing"
)

// clickCell is a press and release in the middle of cell i of a two by two
// grid on a gridW by gridH scene.
func clickCell(t *testing.T, r *Rack, i int, up string) {
	t.Helper()
	for _, k := range []string{"down", up} {
		x, y := (float64(i%2)+0.5)*gridW/2, (float64(i/2)+0.5)*gridH/2
		if err := r.SceneAct(gridW, gridH, 1, x, y, k, 0); err != nil {
			t.Fatal(err)
		}
	}
}

// A click on a cell focuses it, a shift click narrows FROM and TO round it,
// a double click makes it the model's own setting with the grid one cell,
// and BACK puts back what each changed, newest first.
func TestAClickOnACellPointsAtIt(t *testing.T) {
	r := newRack(t)
	set(t, r, "auto-rotate", "0", "pause-sw", "1", r.selector, "torus", "view-n", "2")
	sweepTo(t, r, "torus-R")
	// Four cells, two by two: the bottom right is cell 3.
	clickCell(t, r, 3, "up")
	if v := r.value("grid-focus"); v != "4" {
		t.Errorf("a click on cell 3 focused %q", v)
	}
	// A drag is not a click.
	for _, a := range []struct {
		kind string
		x    float64
	}{{"down", 10}, {"move", 40}, {"up", 40}} {
		if err := r.SceneAct(gridW, gridH, 1, a.x, 10, a.kind, 0); err != nil {
			t.Fatal(err)
		}
	}
	if v := r.value("grid-focus"); v != "4" {
		t.Errorf("a drag focused %q", v)
	}
	// Cell 1 of a lone sweep of four sits at a third: its neighbors are 0
	// and two thirds.
	clickCell(t, r, 1, "up-shift")
	lo := r.value("sweep-lo")
	hi := r.value("sweep-hi")
	if lf, err := strconv.ParseFloat(lo, 64); err != nil || lf != 0 {
		t.Errorf("narrowed from %s, want 0", lo)
	}
	if hf, err := strconv.ParseFloat(hi, 64); err != nil || hf < 0.66 || hf > 0.68 {
		t.Errorf("narrowed to %s, want two thirds", hi)
	}
	// A double click on cell 3, now at the narrowed span's end.
	r.grid.clicked.cell = -1
	clickCell(t, r, 3, "up")
	clickCell(t, r, 3, "up")
	if v := r.value("view-n"); v != "0" {
		t.Errorf("a double click left the grid at %q", v)
	}
	if v := r.value("torus-R"); v == "" || v[:3] != "3.3" {
		t.Errorf("a double click set R to %q, want about 3.37", v)
	}
	r.mu.Lock()
	r.gridBack()
	r.mu.Unlock()
	if v := r.value("view-n"); v != "2" {
		t.Errorf("back left the grid at %q", v)
	}
	r.mu.Lock()
	r.gridBack()
	r.mu.Unlock()
	if v := r.value("sweep-hi"); v != "1" {
		t.Errorf("back left TO at %q", v)
	}
}

// Each cell's label is in its top left corner on the scene, and out of a
// render's frames unless they are asked for there too.
func TestTheCellsLabelsAreOnTheSceneAndNotInARender(t *testing.T) {
	r := newRack(t)
	set(t, r, "auto-rotate", "0", "pause-sw", "1", r.selector, "torus", "view-n", "2")
	sweepTo(t, r, "torus-R")
	corner := func(m []byte, w int) []byte {
		var out []byte
		for y := 2; y < 14; y++ {
			out = append(out, m[3*(y*w+2):3*(y*w+40)]...)
		}
		return out
	}
	shown := corner(gridShot(t, r).Px, gridW)
	r.mu.Lock()
	r.grid.offline = true
	r.mu.Unlock()
	bare := corner(gridShot(t, r).Px, gridW)
	if string(shown) == string(bare) {
		t.Error("the label made no difference to the first cell's corner")
	}
	r.mu.Lock()
	g := r.gridNow(gridW, gridH)
	got := g.labelText(3)
	r.mu.Unlock()
	if got != "R 5" {
		t.Errorf("the last cell's label is %q", got)
	}
}
