package rackhost

import "testing"

// The color key is on the scene and on the GPU's frame for a trace SRC colors,
// and on neither for a display with colors of its own.
func TestTheColorKeyIsOnTheScene(t *testing.T) {
	r := newRack(t)
	set(t, r, r.selector, "lorenz", "auto-rotate", "0", "pause-sw", "1", "gradient-source", "0", "gradient-colors", "4")
	cells := func() int {
		t.Helper()
		f, err := r.SceneFrame(640, 400)
		if err != nil {
			t.Fatal(err)
		}
		return len(f.Cells)
	}
	before := cells()
	set(t, r, "color-key-sw", "1")
	if n := cells(); n != before+1 {
		t.Errorf("%d cells with the key on, %d without", n, before)
	}
	pic := r.colorKeyPicture(640, 400)
	if pic == nil {
		t.Fatal("no key")
	}
	if pic != r.colorKeyPicture(640, 400) && r.number("rainbow-freq") == 0 {
		t.Error("an unchanged key is drawn again")
	}
	if a, b := pic.RGBAAt(10, 20), pic.RGBAAt(80, 20); a == b || a.A != 255 {
		t.Errorf("the bar is %v and %v", a, b)
	}
	for _, key := range []string{"spectrogram", "rta", "recurrence", "terminal"} {
		set(t, r, r.selector, key)
		scenePicture(t, r, 640, 400)
		if r.colorKeyPicture(640, 400) != nil {
			t.Errorf("%s has a color key", key)
		}
	}
}
