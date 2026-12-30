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

// On a phosphor a flow is a short beam, whose afterglow is the trail, and the face is as
// high as the flow reaches along an axis.
func TestAFlowOnAPhosphorIsABeam(t *testing.T) {
	r := newRack(t)
	set(t, r, "auto-rotate", "0", r.selector, "lorenz", "trail-slider", "10000")
	drawn := func() int {
		f, err := r.SceneFrame(960, 490)
		if err != nil {
			t.Fatal(err)
		}
		return len(f.Cells[0].Lines.Segments)
	}
	set(t, r, "scope-grat", "0")
	drawn()
	whole := drawn()
	set(t, r, "phosphor", "1")
	drawn()
	if beam := drawn(); beam == 0 || beam > whole/4 {
		t.Errorf("the beam is %d long and the trail %d", beam, whole)
	}
	set(t, r, "scope-grat", "1")
	f, err := r.SceneFrame(960, 490)
	if err != nil {
		t.Fatal(err)
	}
	top := float32(490)
	for i, seg := 0, f.Cells[0].Lines.Segments; i < len(seg); i += 5 {
		top = min(top, seg[i+1])
	}
	fr := &r.scene.framing
	if want := 245 * (1 - fr.reach/(0.41421356*fr.eye(0))); float64(top) > want+3 || float64(top) < want-40 {
		t.Errorf("the top of the picture is at %.0f, and the face's belongs at %.0f", top, want)
	}
}
