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

// loopSweepLayers is what a sweep of the layers steps through.
var loopSweepLayers = func() (l []int) {
	for i := range looper.LayersMost {
		l = append(l, i)
	}
	return l
}()

// loopSweepModels are the models a sweep of the layers can draw: those made
// of a stretch of sound and nothing else.
var loopSweepModels = append([]string{"takens", "stereo", "polar"}, SoundFigures...)

// LoopSweepable reports whether model can draw the Looper's layers.
func LoopSweepable(model string) bool { return slices.Contains(loopSweepModels, model) }

// LoopTints are the layers' colors, the Looper module's (panel.css,
// .loop-layer-1 to 4).
var LoopTints = [looper.LayersMost][3]float32{
	colorspace.ParseHex("#26ff74"), colorspace.ParseHex("#ff8a26"), colorspace.ParseHex("#4a9bff"), colorspace.ParseHex("#ff5fd0"),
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

// Tint is the one color cell i of n is drawn in, or nil for the panel's
// coloring: a layer's own, or while overlay has the cells over one another,
// one for each after the first. A sweep of the coloring keeps its colors.
func (s GridSweep) Tint(i, n, cols int, overlay bool) *[3]float32 {
	if SweepColors(s.Across) || SweepColors(s.Down) {
		return nil
	}
	if layer, ok := s.LoopLayer(i, n, cols); ok {
		return &LoopTints[layer]
	}
	if !overlay || i <= 0 || i > len(GridOverlayTints) {
		return nil
	}
	return &GridOverlayTints[i-1]
}
