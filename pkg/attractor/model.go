package attractor

import "strconv"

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
