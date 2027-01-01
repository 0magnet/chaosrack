//go:build js && wasm && !canvasonly

package attractor

import "github.com/0magnet/chaosrack/pkg/rasterview"

// The page's half of insidecolors.go.

// colorsModelOn is the model that the rings last followed (followModelColors).
var colorsModelOn string

// colorsModel is the model that the Colors module colors. The cells of a grid have
// colors of their own and one picture, whose model keeps those it opens with.
func colorsModel() string {
	if !insides.on || grid.shown() > 1 {
		return run.selectedMode
	}
	return ColorsModel(run.selectedMode, insides.model, rutt.knob)
}

// insideColored reports whether that is the model inside.
func insideColored() bool { return insides.on && colorsModel() != run.selectedMode }

// colorsModelFollow has the rings follow it when it has become another, once a frame.
func colorsModelFollow() {
	if m := colorsModel(); m != colorsModelOn {
		followModelColors(m)
		updateGradientUI()
	}
}

// styleNow is how the model inside is colored: by the Colors module, routes and all, or
// as it opens.
func (n *insideRack) styleNow() (s traceStyle, shift float32, drift float64) {
	src, many := InsideColors(n.model)
	s = traceStyle{
		baseColor: [3]float32{1, 0, 0}, midColor: [3]float32{0, 1, 0}, topColor: [3]float32{0, 0, 1},
		gradientSource: src, gradientColors: many, gradientFreq: 1,
	}
	if insideColored() {
		defer back.frontIn()()
	} else if ruttBehindNow() {
		if _, p := ruttBehindColors(); p != nil {
			s.baseColor, s.midColor, s.topColor = p.Base, p.Mid, p.Top
			s.gradientSource, s.gradientColors, s.gradientFreq, shift = p.Source, p.Colors, p.Freq, p.Shift
		}
	}
	if insideColored() && InsideSourced(style.gradientSource, videoChannels.colors() != nil) {
		routed := pmod.applyViewModulation()
		s.baseColor, s.midColor, s.topColor = style.baseColor, style.midColor, style.topColor
		s.gradientSource, s.gradientColors = style.gradientSource, style.gradientColors
		s.gradientReverse, s.gradientFreq = style.gradientReverse, style.gradientFreq
		shift, drift = gradientShift, paletteDrift.phase
		restoreAudioModulation(routed)
	}
	s.gradientPhase, s.trailModFrac = n.rainbow, 1
	return s, shift, drift
}

// insideSheetGradientOf is what a flat picture's levels are colored by under s. SRC has no
// say, off neither, as with the spectrogram by itself.
func insideSheetGradientOf(s *traceStyle, shift float32, drift float64) rasterview.Gradient {
	return rasterview.Gradient{
		Colors: s.gradientColors, Base: s.baseColor, Mid: s.midColor, Top: s.topColor,
		Freq: s.gradientFreq, Shift: shift, Reverse: s.gradientReverse, Drift: float32(drift),
	}
}
