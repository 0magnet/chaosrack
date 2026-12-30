package rackhost

import (
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// Two points taken on a figure are a measurement written over it, and do not turn it.
func TestMeasureTakesPointsOnTheFigure(t *testing.T) {
	r := presetRack(t, mapStore{})
	set(t, r, r.selector, "chestahedron")
	set(t, r, "auto-rotate", "0")
	set(t, r, attractor.MeasureControl, "1")
	const w, h = 400, 300
	if _, err := r.Scene(w, h, 1); err != nil {
		t.Fatal(err)
	}
	m := &r.measured
	if m.w == 0 {
		t.Fatal("the figure drawn is not one to measure")
	}
	angle := r.scene.angle
	r.measureAt(w, h, 0, 0)
	for _, p := range [][3]float64{m.fig.Points[m.fig.Edges[0]], m.fig.Points[m.fig.Edges[1]]} {
		x, y, ok := m.see(w, h)(p)
		if !ok {
			t.Fatal("a corner is not in view")
		}
		r.SceneHover(w, h, x, y)
		if err := r.SceneAct(w, h, 1, x, y, "down", 0); err != nil {
			t.Fatal(err)
		}
		if err := r.SceneAct(w, h, 1, x+40, y+40, "move", 0); err != nil {
			t.Fatal(err)
		}
		if err := r.SceneAct(w, h, 1, x+40, y+40, "up", 0); err != nil {
			t.Fatal(err)
		}
	}
	if r.scene.angle != angle {
		t.Error("taking a point turned the view")
	}
	if !m.Unit() {
		t.Fatal("two points made no measurement")
	}
	if r.measurePicture(w, h) == nil {
		t.Error("the measurement is not drawn")
	}
	itemKey := func(title string) {
		it := r.pic.Items[bankItem(t, r, title)]
		if err := r.Act(0, it.X+it.W/2, it.Y+it.H/2, "click", 0); err != nil {
			t.Fatal(err)
		}
	}
	itemKey("1 — 1: forget")
	if m.Unit() {
		t.Error("1 keeps the unit")
	}
	itemKey("U — U: unit")
	if !m.Unit() {
		t.Error("U makes no unit of the last distance")
	}
	itemKey("C — C: clear — every")
	set(t, r, attractor.MeasureControl, "0")
	if m.Unit() || r.measurePicture(w, h) != nil {
		t.Error("C and off leave something on the figure")
	}
}

// bankItem is the item of the bank on show whose title goes on with title after its
// address.
func bankItem(t *testing.T, r *Rack, title string) int {
	t.Helper()
	for i := r.outside; i < len(r.pic.Items); i++ {
		if it := r.pic.Items[i]; it != nil && strings.Contains(it.Title, " · "+title) {
			return i
		}
	}
	t.Fatalf("the bank has nothing titled %q", title)
	return -1
}
