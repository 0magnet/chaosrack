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

	Skin    bool // SKIN can paint it
	Solid   bool // a mesh of lines, which Model Out has only a beam's sound for
	Traced  bool // a parametric figure a beam can trace (hasBeam)
	FaceOn  bool // a plane figure that comes up face-on and still; every map is one
	Plane   bool // a texture on a quad (isTexturePlane)
	Clocked bool // an animation, which plays at the Speed control's rate; every flow runs on it
	Sound   bool // its picture is the sound, so the audio rack offers it
	Window  bool // its trail is a window of the live audio (isAudioEmbedding)
	Silent  bool // its picture is one with nothing to hear too

	// Native is how the native rack draws it. A new one with Lines, Figure or a
	// flow's equations needs nothing here.
	Native NativeDraw
	// Picture is how the model pages picture it, for a model whose picture is of a
	// knob turning. The ones that need more are in uitool's portraittable.go.
	Picture ModelPicture

	// Knobs are its parameters, in the panel's order. A flow's and a map's are
	// pkg/dynamics's, and Custom's whatever its equations name.
	Knobs []ModelKnob
	// Lines draws it, a wireframe, at its knobs' values, which come in the order
	// of Knobs. draft asks for a coarse drawing, while a knob is moving. The page
	// draws a model that has this and no generator of its own from it (lineModel).
	Lines func(k []float64, draft bool) geom.Lines
	// Skinned is its surface for SKIN to paint, for a model with Skin whose surface
	// its knobs alone make.
	Skinned func(k []float64) geom.Skin
	// Heard makes what draws it instead while its knobs have the sound or the
	// keys shape it, for a model with Lines that has such knobs.
	Heard func() HeardLines
	// Figure is a rack's figure of a model without Lines, for one that is not the
	// same at every setting: knob is a control's value, and roll the torus tube's
	// phase. False when the knobs make none.
	Figure func(knob func(id string) float64, roll float64) (Figure, bool)

	// SoundFigure makes its figure, for one drawn from the sound that remembers
	// what it has heard.
	SoundFigure func() SoundFigure
	// Readouts are the labels of what the figure counts, beside the picture and
	// not in it (ReadoutFigure).
	Readouts []string

	// Equation is what the Equation module says of it at its knobs' values, four
	// lines of a label and a text. Extent is how far either side of the center it
	// is drawn, and is there when the second line is a function the Custom model
	// can draw.
	Equation func(k []float64) [4][2]string
	Extent   func(k []float64) float64
	// Shape is it as x, y and z of u and v at its knobs' values, for the Custom
	// model to draw, or false where it is no such formula.
	Shape func(k []float64) (ShapeEquation, bool)

	// Opens is how it looks when it is simply chosen.
	Opens ModelOpening
	// Needs is what its opening view says to do while there is no sound for it
	// to draw, where that is not plain.
	Needs string
	// NeedsRack is that it draws nothing without a sound on RACK, so it says
	// when the Keys do not reach that (QuietNeeds).
	NeedsRack bool
	// Colors are the colors a link without any shows it in, the rack's own when
	// unset. Opens has the ones it is chosen in.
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

// NativeDraw is a way the native rack draws a model.
type NativeDraw int

const (
	// NativeStill is a figure made when a knob turns, or a flow's trail.
	NativeStill NativeDraw = iota
	// NativeMoving is a figure made anew each frame and framed to its full
	// scale, from the signal, the camera or its own run.
	NativeMoving
	// NativeAnalyzer is a picture of the signal laid flat over the scene.
	NativeAnalyzer
	// NativeTerminal is a terminal's screen, laid flat the same way.
	NativeTerminal
	// NativePicture is the camera's picture on a plane, which BEHIND is seen
	// behind.
	NativePicture
)

// ModelPicture is a model's picture on the model pages: its pose, turned about x,
// y and z in radians, and the knob its loop swings from From to To and back.
type ModelPicture struct {
	Pose     [3]float64
	Knob     string
	From, To float64
}
