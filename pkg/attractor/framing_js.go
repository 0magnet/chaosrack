//go:build js && wasm && !canvasonly

package attractor

import (
	"fmt"
	"math"
)

// viewFraming is when the camera is fitted: once, when a model is chosen, a link
// is opened or the view is reset. From then on it stays where it is, whatever a
// knob, a route, a scene or a sound does to the figure.
type viewFraming struct {
	// owed has the next frame drawn fit the view, and whole has it measure how
	// far the figure reaches too, which choosing a model does by itself. linked
	// has it do so for a link whose figure is much larger than the default one.
	owed, whole, linked bool
}

var framing viewFraming

// anew has the model framed again as it is drawn next.
func (f *viewFraming) anew() {
	f.owed = true
	mutations.FitForget()
	sim.centerHeld = false
	opening.of, grid.snug.of = "", ""
	custom.surfFit = 0
	bif.fitDone, sect.fit = false, false
	wfall.armFit()
	pspiral.armFit()
	quadEmb.armFit()
	surfacesFit()
	lat.armFit()
	rutt.armFit()
	cloudModelsFit()
	scanimates.fitted = false
	armAudioFits()
}

// anewWhole is anew for a model that is not being chosen.
func (f *viewFraming) anewWhole() {
	f.anew()
	f.whole = true
}

// anewLinked is anew for what a link or a patch has just set.
func (f *viewFraming) anewLinked() {
	f.anew()
	f.linked = true
}

// drawn is a frame of mode drawn, before the view is fitted to it.
func (f *viewFraming) drawn(mode string) {
	switch {
	case isTexturePlane(mode):
	case f.whole:
		view.autoFitCamera()
	case f.linked && isAttractorMode(mode):
		if reach := vertsExtent(); fitOutgrown(reach, view.fitExtent, view.ctl.zoom) {
			view.fitTo(reach)
		}
	}
	f.whole, f.linked = false, false
}

// report is what the camera is fitted to: how far off it stands and what it turns
// about, after "settled" once it holds.
func (f *viewFraming) report() string {
	about := view.middle
	for a := range about {
		// The middle of the figure as its model has it, to four places.
		about[a] = float32(math.Round(float64(about[a]+sim.centerOffset[a])*1e4)/1e4) + 0
	}
	at := fmt.Sprint(run.selectedMode, " fit ", view.fitExtent, " distance ", view.initDist, " snug ", view.snug, " about ", about)
	if !f.owed && (sim.centerReady || sim.centerHeld) {
		return "settled " + at
	}
	return at
}

// figureReach is how far the figure on screen reaches, as the camera is
// fitted to it.
func figureReach() float32 {
	if reach := soundReach(run.selectedMode); reach > 0 {
		return reach
	}
	if m := lineModels[run.selectedMode]; m != nil {
		return m.reach()
	}
	return vertsExtent()
}

// vertsExtent is how far the figure last uploaded reaches from the origin,
// in any coordinate.
func vertsExtent() float32 {
	maxAbs := float32(0)
	for _, v := range gpu.verts {
		if v < 0 {
			v = -v
		}
		maxAbs = max(maxAbs, v)
	}
	return maxAbs
}
