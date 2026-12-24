package attractor

import (
	"slices"

	"github.com/0magnet/chaosrack/pkg/colorspace"
	"github.com/0magnet/chaosrack/pkg/looper"
)

// The Looper's layers as figures: a grid sweep whose cells each draw one
// layer's own sound, on both racks.

// SweepLoop is the sweep over the Looper's layers.
const SweepLoop = "#loop"

// loopSweepModels are the models a sweep of the layers can draw: those made
// of a stretch of sound and nothing else.
var loopSweepModels = slices.DeleteFunc(append([]string{"takens", "stereo", "polar"}, SoundFigures...),
	func(key string) bool { return key == "coupled" })

// LoopSweepable reports whether model can draw the Looper's layers.
func LoopSweepable(model string) bool { return slices.Contains(loopSweepModels, model) }

// LoopWaits reports whether model could draw the loop if it were played: it
// is stopped, as a link leaves it.
func LoopWaits(model string, s looper.State) bool {
	return s == looper.Stopped && LoopSweepable(model)
}

// LoopHint is what the native rack writes on the scene then.
const LoopHint = "LOOP, or the [ key, plays the loop"

// GridTint is the colors a cell is drawn in for the panel's: one, Base, or a
// palette of three.
type GridTint struct {
	Colors         int
	Base, Mid, Top [3]float32
}

// Ink is the one color the cell's label is written in.
func (t GridTint) Ink() [3]float32 {
	if t.Colors == 1 {
		return t.Base
	}
	return t.Mid
}

// LoopTints are the layers' colors: the Looper module's in the middle
// (panel.css, .loop-layer-1 to 4), and a color to each side of it.
var LoopTints = [looper.LayersMost]GridTint{
	loopTint("#00a8b8", "#26ff74", "#a8ff5a"),
	loopTint("#ff2f55", "#ff8a26", "#ffe066"),
	loopTint("#5b3dff", "#4a9bff", "#5af5ff"),
	loopTint("#9a3dff", "#ff5fd0", "#ffb98a"),
}

func loopTint(base, mid, top string) GridTint {
	return GridTint{Colors: 3, Base: colorspace.ParseHex(base), Mid: colorspace.ParseHex(mid), Top: colorspace.ParseHex(top)}
}

// LoopLayer is the layer cell i of n shows, cols across, or ok false where
// the sweep is of something else.
func (s GridSweep) LoopLayer(i, n, cols int) (layer int, ok bool) {
	if n <= 1 {
		return 0, false
	}
	for _, p := range s.Cell(i, n, cols) {
		if p.ID == SweepLoop && !p.Past {
			return p.Entry, true
		}
	}
	return 0, false
}

// Shape is the columns and rows of n cells on a stage w by h. The layers of a
// loop, four at most, stand in one line where that leaves each much more room:
// over a panel that takes the lower part of the window, for one.
func (s GridSweep) Shape(n, w, h int) (cols, rows int) {
	cols, rows = GridShapeFor(n, h > w)
	if s.Across != SweepLoop || s.Down != SweepNone {
		return cols, rows
	}
	room := func(c, r int) float64 { return min(float64(w)/float64(c), float64(h)/float64(r)) }
	for _, to := range [][2]int{{n, 1}, {1, n}} {
		if room(to[0], to[1]) > 1.25*room(cols, rows) {
			cols, rows = to[0], to[1]
		}
	}
	return cols, rows
}

// Tint is the colors cell i of n is drawn in, or nil for the panel's
// coloring: a layer's own, or while overlay has the cells over one another,
// one for each after the first. A sweep of the coloring keeps its colors.
func (s GridSweep) Tint(i, n, cols int, overlay bool) *GridTint {
	if SweepColors(s.Across) || SweepColors(s.Down) {
		return nil
	}
	if layer, ok := s.LoopLayer(i, n, cols); ok {
		return &LoopTints[layer]
	}
	if !overlay || i <= 0 || i > len(GridOverlayTints) {
		return nil
	}
	return &GridTint{Colors: 1, Base: GridOverlayTints[i-1]}
}
