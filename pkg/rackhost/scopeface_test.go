package rackhost

import "testing"

// The ruled face stands behind Lissajous, stays square to the screen as the figure
// turns, and is there for another model only while a phosphor is chosen.
func TestTheGraticuleStandsBehindAScopeTrace(t *testing.T) {
	r := newRack(t)
	set(t, r, "pause-sw", "1", "auto-rotate", "0", r.selector, "lissajou")
	lines := func() (n int) {
		f, err := r.SceneFrame(320, 240)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range f.Cells {
			n += len(c.Lines.Segments) + len(c.Lines.Models)
		}
		return n
	}
	with := lines()
	ruled := scenePicture(t, r, 320, 240)
	set(t, r, "scope-grat", "0")
	if without := lines(); with <= without {
		t.Errorf("the GPU is given %d with the graticule and %d without", with, without)
	}
	bare := scenePicture(t, r, 320, 240)
	if a, b := tubeLit(ruled, 40), tubeLit(bare, 40); a < b+500 {
		t.Errorf("%d places lit with the graticule and %d without", a, b)
	}
	set(t, r, "scope-grat", "1", r.selector, "lorenz")
	if r.scopeFaceShown("lorenz") {
		t.Error("a flow has the graticule with no phosphor chosen")
	}
	set(t, r, "phosphor", "1")
	if !r.scopeFaceShown("lorenz") {
		t.Error("a flow on a phosphor has no graticule")
	}
}
