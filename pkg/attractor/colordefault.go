package attractor

// ModelColors are a model's colors: the SRC and MAP ring positions it comes
// up on, until someone turns a knob in the Layers · Colors module.
//
// The rack's own resting place is the trace colored by Z through the two-color
// ramp, which suits a figure in space: it says which side of the figure is
// which. Two kinds of model are not that.
//
// The embeddings are built from the sound, and in them Z is an axis already
// drawn: the signal two delays back in Takens and polar, a delayed channel or
// the TIME sweep in stereo. By Z the figure came up split into a red half and
// a blue half, or on a goniometer seen side-on, a rainbow that only repeats
// how far along the sweep each point is. Each gets a color the geometry does
// not already show:
//
//   - Takens and polar draw one channel, and color by AUDIO: the spectral
//     centroid of each stretch of the trail, so a change of timbre is a change
//     of color along it. Relative — auto-ranged against the recent sound — so
//     it says which parts were brighter than which, not how bright.
//   - Stereo draws two, and what a goniometer is for is how they relate: it
//     colors by CORRELATION, on its fixed scale, so the same color always
//     means the same thing — red the channels agreeing, gray unrelated, blue
//     out of phase (what vanishes summed to mono) — at the point of the sweep
//     where it happens. It is the one reading the figure can lose: WIDE
//     squeezes the side out of the drawing but not out of the correlation,
//     and seen side-on the L/R plane is edge on. A mono source reads +1
//     throughout, which is the truth about it.
//
// Through maps that never reach black. Heat and magma start there: audio
// through heat lost the trace whenever the level or the frequencies fell, and
// correlation through heat would draw out-of-phase material — the thing worth
// seeing — in black. TURBO for the centroid, an amount; DIVERGE for the
// correlation, which is signed: the two directions take opposite hues and the
// neutral middle none, where turbo made "unrelated" a green on the way to red
// and the hue sweep, being cyclic, made the two ends of ±1 neighbors. Chosen
// from contact sheets of every source and map on all three, and all four
// stereo AXES, with music.
//
// The Pitch Spiral goes round once an octave, and so do the hues: each note
// has its own by the NOTE source, the same as on the embeddings.
//
// The spectrogram is a magnitude painted on a plane, and opens on
// heat, the colormap the spectrogram had before its knob became the MAP ring.
type ModelColors struct{ Src, Map string }

// rackColors are where the rings rest for a model with no colors of its own.
var rackColors = ModelColors{Src: "2", Map: "2"} // Z, two-color

// ColorsModule is the Layers · Colors module's name, as the rack knows it by
// its header: the module whose knobs, once turned, are the operator's.
const ColorsModule = "layers · colors"

// ModelColorDefault is the src and map model comes up on.
func ModelColorDefault(model string) ModelColors {
	if c := ModelOf(model).Colors; c != (ModelColors{}) {
		return c
	}
	return rackColors
}

// ModelColorsNow are the src and map model comes up on: its opening ones when
// it is simply chosen, and the ones it had before there were any for a link
// that says nothing of an opening.
func ModelColorsNow(model string, opening bool) ModelColors {
	if c := ModelOf(model).Opens.Colors; opening && c != (ModelColors{}) {
		return c
	}
	return ModelColorDefault(model)
}

// ColorFollow is the rule for when a model's colors are put on the rings: on
// every change of model, until a knob in the Colors module is turned. After
// that the rings are the operator's, and no change of model moves them.
//
// Not "until the rings are moved off their default", which is what the
// spectrogram's heat used to go by: a ring turned to the very position a
// model would have put it on is still a choice, and the next model would have
// taken it away.
type ColorFollow struct{ chosen bool }

// Choose records that a knob in the Colors module was turned.
func (f *ColorFollow) Choose() { f.chosen = true }

// Chosen reports whether the rings are the operator's.
func (f *ColorFollow) Chosen() bool { return f.chosen }

// Forget hands the rings back to the models: Reset All.
func (f *ColorFollow) Forget() { f.chosen = false }

// For is what the rings are to show for model, or false when they are the
// operator's.
func (f *ColorFollow) For(model string, opening bool) (ModelColors, bool) {
	if f.chosen {
		return ModelColors{}, false
	}
	return ModelColorsNow(model, opening), true
}
