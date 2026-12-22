package attractor

import (
	"strconv"

	"github.com/0magnet/chaosrack/pkg/geom"
)

// Model describes one model: everything the page, the native rack and the
// tools need to know about it that is not drawing code. The tables the rest of
// the package reads (modeInfo, modeGroups, builtinEquations and the like) are
// made from these, so a model is described here and nowhere else. AGENTS.md
// has the steps for adding one.
//
// Where a model stands in the selector is its place in modelGroups.
type Model struct {
	Key   string // the mode key: links, the selector and the manual use it
	Label string
	Class ModeClass

	Skin    bool // the spectrogram skin can be painted onto it
	Solid   bool // a mesh of lines, which Model Out has only a beam's sound for
	Traced  bool // a parametric figure a beam can trace (hasBeam)
	FaceOn  bool // a plane figure that comes up face-on and still; every map is one
	Plane   bool // a texture on a quad (isTexturePlane)
	Clocked bool // an animation, which plays at the Speed control's rate; every flow runs on it
	Sound   bool // its picture is the sound, so the audio rack offers it
	Window  bool // its trail is a window of the live audio (isAudioEmbedding)

	// Knobs are its parameters, in the panel's order. A flow's and a map's are
	// pkg/dynamics's, and Custom's whatever its equations name.
	Knobs []ModelKnob
	// Lines draws it, a wireframe, at its knobs' values, which come in the order
	// of Knobs. draft asks for a coarse drawing, while a knob is moving. The page
	// draws a model that has this and no generator of its own from it (lineModel).
	Lines func(k []float64, draft bool) geom.Lines
	// Figure is a rack's figure of a model without Lines, for one that is not the
	// same at every setting: knob is a control's value, and roll the torus tube's
	// phase. False when the knobs make none.
	Figure func(knob func(id string) float64, roll float64) (Figure, bool)

	// Equation is what the Equation module says of it at its knobs' values, four
	// lines of a label and a text. Extent is how far either side of the center it
	// is drawn, and is there when the second line is a function the Custom model
	// can draw.
	Equation func(k []float64) [4][2]string
	Extent   func(k []float64) float64

	// Colors are the colors it comes up on, the rack's own when unset.
	Colors ModelColors
	// Equations are a flow's, in the form the Custom model parses.
	Equations builtinEq
}

// modelColors are the colors source src and map m make.
func modelColors(src, m int) ModelColors {
	return ModelColors{Src: strconv.Itoa(src), Map: strconv.Itoa(m)}
}

// modelGroup is one heading of the selector and the models under it.
type modelGroup struct {
	Label  string
	Models []Model
}

// modelsByKey are the models of modelGroups by key.
var modelsByKey = func() map[string]*Model {
	out := map[string]*Model{}
	for _, g := range modelGroups {
		for i := range g.Models {
			out[g.Models[i].Key] = &g.Models[i]
		}
	}
	return out
}()

// modelUnknown is what an unregistered key describes.
var modelUnknown Model

// ModelOf is model key's descriptor, an empty one for a key that names none.
func ModelOf(key string) *Model {
	if m, ok := modelsByKey[key]; ok {
		return m
	}
	return &modelUnknown
}

// knobValues are the model's knobs as knob gives them, in Knobs' order. A
// rack whose catalog predates the model reads every one of them as 0, which
// a knob that does not reach 0 tells apart, and gets the defaults.
func (m *Model) knobValues(knob func(id string) float64) []float64 {
	out := make([]float64, len(m.Knobs))
	unset, missing := true, false
	for i, k := range m.Knobs {
		out[i] = knob(k.ID)
		unset = unset && out[i] == 0
		missing = missing || k.Min > 0
	}
	if unset && missing {
		for i, k := range m.Knobs {
			out[i] = float64(k.Def)
		}
	}
	return out
}
