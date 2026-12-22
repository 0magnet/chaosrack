package attractor

import "github.com/0magnet/chaosrack/pkg/colormap"

// The descriptors (Model) of the models drawn from the sound, or from what
// the camera sees: the XY scope and the Embeddings, Audio and Video groups.

var modelXY = Model{Key: "xy", Label: "XY Scope", Class: ClassAudio, Sound: true}

// colorsCentroid is the embeddings' coloring by the spectral centroid,
// through turbo. ModelColors says why.
var colorsCentroid = modelColors(gradientSourceAudio, colormap.First+3)

// takens draws a TRAIL through the normal 3D pipeline (persist, gradient,
// beam-dwell, Model Out SCAN), so it's Parametric, not Audio — the audio
// stream is just its parameter source.
var modelTakens = Model{Key: "takens", Label: "Takens Embedding", Class: ClassParametric, Sound: true, Window: true, Colors: colorsCentroid}

// stereo is the same kind of thing as takens and Parametric for the same
// reason: a trail through the normal 3D pipeline whose coordinates happen
// to come from the audio. What differs is where the axes come from — two
// recorded channels rather than one channel's own past.
var modelStereo = Model{
	Key: "stereo", Label: "Stereo Embedding", Class: ClassParametric, Sound: true, Window: true,
	Colors: modelColors(gradientSourceCorr, colormap.Diverging),
}

// polar is the takens trail again with the bounding changed: the delay
// vector's LENGTH goes through a curve that cannot exceed 1 while its
// direction is left exactly as it was, so the figure lives in a sphere
// rather than in the cube that bounding each coordinate separately
// produces. Parametric for the same reason the other two are.
var modelPolar = Model{Key: "polar", Label: "Polar Embedding", Class: ClassParametric, Sound: true, Window: true, Colors: colorsCentroid}

// colorsHeat are the spectrogram's: a magnitude painted on a plane, on heat,
// the colormap it had before its knob became the MAP ring.
var colorsHeat = ModelColors{Src: rackColors.Src, Map: modelColors(0, colormap.First).Map}

var modelSpectrogram = Model{Key: "spectrogram", Label: "Spectrogram", Class: ClassAudio, Sound: true, Plane: true, Colors: colorsHeat}

var modelFVF = Model{Key: "fvf", Label: "FVF Wobbulator", Class: ClassAudio, Sound: true, Plane: true, Colors: colorsHeat}

// recurrence is Audio for the same reason the spectrogram is: it is a
// texture drawn on a plane, with no trail to persist, gradient or scan.
var modelRecurrence = Model{Key: "recurrence", Label: "Recurrence Plot", Class: ClassAudio, Sound: true, Plane: true}

// The RTA is Audio for the recurrence plot's reason: it is a picture drawn
// on the screen rather than a trajectory, with no trail to persist, gradient
// or scan. It draws with its own program, as the xy scope does.
var modelRTA = Model{Key: "rta", Label: "RTA — Octave Bands", Class: ClassAudio, Sound: true}

// The transfer function is the same kind of thing: curves drawn on the
// screen with their own program, not a trajectory through the trail pipeline.
var modelTransfer = Model{Key: "xfer", Label: "Transfer Function", Class: ClassAudio, Sound: true}

// The waterfall is Parametric rather than Audio: it is a genuine 3-D surface
// and rides the same vertex pipeline the attractors do, so it gets the
// camera, the drag-to-rotate and the gradient. It is the one analyzer here
// that could not be a flat panel.
var modelWaterfall = Model{Key: "waterfall", Label: "Waterfall — Spectral Decay", Class: ClassParametric, Sound: true, Window: true}

// The spectrum on a helix, an octave to the turn (pitchspiral.go). It comes
// up on the note source and the hue sweep.
var modelPitchSpiral = Model{
	Key: "pitchspiral", Label: "Pitch Spiral", Class: ClassAudio, Sound: true, Window: true,
	Colors: modelColors(gradientSourceNote, 4),
}

// A full-screen fragment shader, its own format, ISF or Shadertoy's
// (shader_js.go). A picture drawn over the screen from the sound, as the
// RTA is, with no trail, so Audio.
var modelShader = Model{Key: "shader", Label: "Shader", Class: ClassAudio, Sound: true}

// The camera scanned into lines pushed out by its brightness, after the
// Rutt/Etra Scan Processor (ruttetra.go). Lines remade each frame from
// the picture, drawn as a wireframe is, so Geometry.
var modelRuttEtra = Model{Key: "ruttetra", Label: "Rutt-Etra", Class: ClassGeometry}
