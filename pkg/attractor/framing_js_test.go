//go:build js && wasm && !canvasonly

package attractor

import "testing"

// boxDrawn has the last figure drawn be a box that reaches far.
func boxDrawn(far float32) {
	gpu.verts, gpu.stride = nil, 3
	for i := range 8 {
		for a := range 3 {
			if i>>a&1 == 0 {
				gpu.verts = append(gpu.verts, -far)
			} else {
				gpu.verts = append(gpu.verts, far)
			}
		}
	}
}

// A figure is fitted once, whatever becomes of it, until the view is framed
// anew.
func TestTheViewIsFramedOnce(t *testing.T) {
	was := struct {
		gpu     renderer
		view    *viewState
		mode    string
		framing viewFraming
	}{gpu, view, run.selectedMode, framing}
	defer func() {
		gpu, view, run.selectedMode, framing = was.gpu, was.view, was.mode, was.framing
		opening.of, grid.snug.of = "", ""
	}()
	view = newViewState()
	gpu.width, gpu.height = 1920, 1080
	run.selectedMode = "gyroid"
	framing.anew()
	fitted := func(far float32) (snug, fit float32) {
		boxDrawn(far)
		grid.frameFit("gyroid", 0, nil)
		return view.snug, view.fitExtent
	}
	snug, fit := fitted(1)
	if snug <= 0 {
		t.Fatal("the figure was not fitted")
	}
	for _, far := range []float32{0.4, 3, 1.1} {
		if s, f := fitted(far); s != snug || f != fit {
			t.Errorf("a figure that reaches %v moved the camera from %v to %v", far, snug, s)
		}
	}
	framing.anewWhole()
	if s, _ := fitted(3); s < 2*snug {
		t.Errorf("framed anew, a figure three times as large is seen from %v, was %v", s, snug)
	}
}
