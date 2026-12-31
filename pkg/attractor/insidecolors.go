package attractor

// The Colors module and the model inside (moduleinside.go). It colors that model as it
// would by itself while the Video plane or the Video Cube shows it, or the Rutt-Etra with COLOR on model,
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

// InsideSourced reports whether SRC, at src, can color the model inside. It cannot at
// video, which is the picture of that model.
func InsideSourced(src int) bool { return src != gradientSourceCamera }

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
