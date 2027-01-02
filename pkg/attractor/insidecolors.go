package attractor

// The Colors module and the model inside (moduleinside.go). It colors that model as it
// would by itself while the Video plane or the Video Solids shows it, or the Rutt-Etra with COLOR on model,
// whose lines then have the picture's colors.

// RuttColorNames label RuttColor's positions: what the Colors module colors with a model
// inside.
var RuttColorNames = []string{"model", "lines"}

// ColorsModel is the model that the Colors module colors, with shown on the screen and
// inside in the Video bay's picture, or "" there. knob is the Rutt-Etra's.
func ColorsModel(shown, inside string, knob func(id string) float64) string {
	if inside != "" && (shown == modelVideo.Key || shown == modelVideoCube.Key || shown == modelRuttEtra.Key && !RuttListens(knob) && knobInt(knob(RuttColor)) == 0) {
		return inside
	}
	return shown
}

// InsideSourced reports whether SRC, at src, can color the model inside. At video it takes
// the picture of another channel of the Video bay, if one is pictured: its own it cannot.
func InsideSourced(src int, pictured bool) bool {
	return SourcePictured(src) != gradientSourceCamera || pictured
}

// InsideVideo is how a picture wide by high is fitted to a model it colors, with PERIOD at
// period and SHIFT at shift: how much of it goes by in a width of the model, and what of it
// is at the model's middle.
func InsideVideo(wide, high int, period, shift float32) (scale, middle [2]float32) {
	scale = [2]float32{period, period}
	if wide > high && high > 0 {
		scale[0] *= float32(high) / float32(wide)
	} else if wide > 0 {
		scale[1] *= float32(wide) / float32(high)
	}
	return scale, [2]float32{0.5 + shift, 0.5}
}

// VideoChannelNext is the channel whose picture colors the model at channel at: the next
// one that has one, round from the last to the first, or -1.
func VideoChannelNext(at int, has func(i int) bool) int {
	for i := range VideoChannels - 1 {
		if next := (at + 1 + i) % VideoChannels; has(next) {
			return next
		}
	}
	return -1
}

// RuttLineSource is the source that colors the Rutt-Etra's lines with SRC at src: the
// picture while the Colors module colors the model inside.
func RuttLineSource(src int, insideColored bool) int {
	if insideColored {
		return gradientSourceCamera
	}
	return src
}

// ColorKeyAxes is ColorKeyFor's axes for model, its knobs at knob.
func ColorKeyAxes(model string, knob func(id string) float64) int {
	if model != "takens" {
		return knobInt(knob("stereo-axes"))
	}
	if knob("takens-dim") > 3 && knob("takens-turn") != 0 {
		return -1
	}
	return knobInt(knob("takens-axes"))
}
