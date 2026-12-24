package attractor

import (
	"github.com/0magnet/chaosrack/pkg/acoustics"
	"github.com/0magnet/chaosrack/pkg/colormap"
	"github.com/0magnet/chaosrack/pkg/harmony"
	"github.com/0magnet/chaosrack/pkg/quad"
	"github.com/0magnet/chaosrack/pkg/takens"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The descriptors (Model) of the models drawn from the sound, or from what
// the camera sees: the XY scope and the Embeddings, Audio and Video groups.

var modelXY = Model{
	Key: "xy", Label: "XY Scope", NeedsRack: true, Class: ClassAudio, Sound: true, Native: NativeMoving,
	Knobs: []ModelKnob{
		modelDial("xy-basis", "axes", 0, xyBasisNames, xyBasisRing),
		modelKnob("xy-gain", "gain", 1, 0.1, 8, 0.1),
		modelKnob("xy-win", "win", 43, 2, xyWinMax, 1),
		modelKnob("xy-persist", "glow", 0, 0, 0.98, 0.02),
		modelKnob("xy-lag", "lag", 2.67, 0.1, 25, 0.1),
		modelKnob("xy-smooth", "smth", 4, 1, 16, 1),
	},
}

// colorsCentroid is the embeddings' coloring by the spectral centroid,
// through turbo. ModelColors says why.
var colorsCentroid = modelColors(gradientSourceAudio, colormap.First+3)

// takens draws a TRAIL through the normal 3D pipeline (persist, gradient,
// beam-dwell, Model Out SCAN), so it's Parametric, not Audio — the audio
// stream is just its parameter source.
var modelTakens = Model{
	Key: "takens", Label: "Takens Embedding", NeedsRack: true, Class: ClassParametric, Sound: true, Window: true, Colors: colorsCentroid, Opens: opensAlong, Native: NativeMoving,
	Knobs: []ModelKnob{
		modelDial("takens-chan", "src", 0, tapChanNames, tapChanRing),
		knobTakensTau,
		modelKnob("takens-win", "win", 85, 5, 500, 5),
		modelKnob("takens-gain", "gain", 10, 0.5, 50, 0.5),
		knobTakensSmooth,
		// Unswept: it would move the positions old links hold for the colorings.
		{ID: "takens-dim", Label: "dim", Def: 3, Min: 3, Max: takens.DimMax, Step: 1, Unswept: true},
		modelDial("takens-axes", "axes", 0, takens.AxesNames, nil),
		// Unswept: a turning goes on from the last frame, so a cell's value
		// does not decide its picture.
		{ID: "takens-turn", Label: "turn", Min: -90, Max: 90, Step: 1, Unswept: true},
	},
}

// stereo is the same kind of thing as takens and Parametric for the same
// reason: a trail through the normal 3D pipeline whose coordinates happen
// to come from the audio. What differs is where the axes come from — two
// recorded channels rather than one channel's own past.
var modelStereo = Model{
	Key: "stereo", Label: "Stereo Embedding", NeedsRack: true, Class: ClassParametric, Sound: true, Window: true, Opens: opensAlong, Native: NativeMoving,
	Colors: modelColors(gradientSourceCorr, colormap.Diverging),
	Knobs: []ModelKnob{
		modelDial("stereo-axes", "axes", 0, stereoAxisNames, stereoAxisRing),
		modelKnob("stereo-tau", "τ", takens.TauDef, 1, takens.TauMax, 1),
		modelKnob("stereo-win", "win", 85, 5, stereoWinMax, 5),
		modelKnob("stereo-gain", "gain", 10, 0.5, 50, 0.5),
		modelKnob("stereo-align", "algn", 0, -stereoAlignMax, stereoAlignMax, 1),
		modelKnob("stereo-width", "wide", 1, 0, 3, 0.05),
		modelKnob("stereo-vg", "vg", 1, 0.1, 8, 0.1),
		modelKnob("stereo-span", "span", 1, 0.25, 8, 0.25),
		modelDial("stereo-trig", "trig", stereoTrigOff, stereoTrigNames, stereoTrigRing),
		modelKnob("stereo-lvl", "lvl", 0, -1, 1, 0.01),
		modelDial("stereo-tsrc", "tsrc", trigSrcMid, trigSrcNames, trigSrcRing),
		modelDial("stereo-tcpl", "tcpl", trigCplDC, trigCplNames, trigCplRing),
		modelKnob("stereo-hyst", "hyst", 0.02, 0, 0.5, 0.01),
		modelDial("stereo-trun", "run", trigRunAuto, trigRunNames, trigRunRing),
		modelKnob("stereo-hold", "hold", 0, 0, 500, 5),
		modelKnob("stereo-tpos", "tpos", 0, 0, 1, 0.05),
		modelDial("stereo-grat", "grid", gratOff, gratNames, gratRing),
		knobTakensSmooth,
	},
}

// polar is the takens trail again with the bounding changed: the delay
// vector's LENGTH goes through a curve that cannot exceed 1 while its
// direction is left exactly as it was, so the figure lives in a sphere
// rather than in the cube that bounding each coordinate separately
// produces. Parametric for the same reason the other two are.
var modelPolar = Model{
	Key: "polar", Label: "Polar Embedding", NeedsRack: true, Class: ClassParametric, Sound: true, Window: true, Colors: colorsCentroid, Opens: opensAlong, Native: NativeMoving,
	Knobs: []ModelKnob{
		modelDial("polar-chan", "src", 0, tapChanNames, tapChanRing),
		modelDial("polar-map", "map", 0, polarMapNames, polarMapRing),
		modelKnob("polar-drive", "drv", 2, 0.2, 10, 0.1),
		// τ is takens-tau, not a polar copy of it: the polar figure IS the takens
		// delay embedding with the delay wrapped onto an angle, so a τ that
		// differed between them would be two names for one quantity.
		knobTakensTau,
		modelKnob("polar-win", "win", 85, 5, 500, 5),
		modelKnob("polar-gain", "gain", 10, 0.5, 50, 0.5),
		knobTakensSmooth,
	},
}

// quad is a trail as the other embeddings are, through four dimensions: the
// rack's two sides and the Mixer's two mod sends (pkg/quad). The trail source
// is where a point is in the fourth, so its color says what no axis can.
var modelQuad = Model{
	Key: "quad", Label: "Quad Embedding", Class: ClassParametric, Sound: true, Window: true, Native: NativeMoving,
	Colors: modelColors(3, 4),
	Knobs: []ModelKnob{
		modelKnob("quad-win", "win", 8, 1, quad.TurnsMax, 1),
		modelKnob("quad-lag", "lag", 90, 10, 180, 5),
		modelKnob("quad-round", "rnd", 0.9, 0, 1, 0.05),
		modelKnob("quad-xw", "xw", 0, -180, 180, 1),
		modelKnob("quad-yw", "yw", 0, -180, 180, 1),
		modelKnob("quad-zw", "zw", 0, -180, 180, 1),
		// Unswept: a turning goes on from the last frame, so a cell's value
		// does not decide its picture.
		{ID: "quad-turn", Label: "turn", Min: -90, Max: 90, Step: 1, Unswept: true},
		modelKnob("quad-view", "view", 0.6, 0, quad.ViewMax, 0.05),
		modelDial("quad-lock", "lock", 1, []string{"off", "on"}, nil),
		knobTakensSmooth,
	},
}

// soundtube is a coil round the quad's path (pkg/soundtube), colored across
// the figure by the panel's map.
var modelSoundTube = Model{
	Key: "soundtube", Label: "Sound Tube", Class: ClassParametric, Sound: true, Window: true, Traced: true, Colors: modelColors(3, 4), Native: NativeMoving,
	Opens: opens(20, -45, 0, 3, 4),
	Knobs: []ModelKnob{
		{ID: "soundtube-win", Label: "win", Def: 4, Min: 1, Max: 24, Step: 0.5, Unswept: true},
		{ID: "soundtube-round", Label: "rnd", Def: 0.9, Max: 1, Step: 0.05, Unswept: true},
		{ID: "soundtube-thick", Label: "thick", Def: 0.9, Min: 0.1, Max: 3, Step: 0.1, Unswept: true},
		{ID: "soundtube-loud", Label: "loud", Def: 0.8, Max: 1, Step: 0.05, Unswept: true},
		{ID: "soundtube-turn", Label: "turn", Def: 0, Min: -90, Max: 90, Step: 1, Unswept: true},
		lookDial("soundtube-look"),
	},
}

// harmony is the notes where related ones are neighbors (pkg/harmony), each in
// its own hue, which the beam's place along the colors is.
var modelHarmony = Model{
	Key: "harmony", Label: "Harmony Torus", Class: ClassParametric, Sound: true, Window: true, Traced: true, Native: NativeMoving,
	Colors: modelColors(3, 4), Opens: ModelOpening{Pose: [3]float64{31.5, 0, 0}, Links: true},
	Knobs: []ModelKnob{
		// Unswept: the path and the turning go on from the last frame.
		{ID: "harmony-path", Label: "path", Def: 6, Max: 24, Step: 1, Unswept: true},
		{ID: "harmony-follow", Label: "foll", Max: 1, Step: 0.05, Unswept: true},
		modelKnob("harmony-fat", "fat", 0.52, 0.2, 0.8, 0.02),
		modelDial("harmony-names", "name", 0, []string{"off", "on"}, nil),
		lookDial("harmony-look"),
		unswept(modelDial("harmony-chord", "chord", 0, []string{"off", "triad", "7th"}, nil)),
		unswept(modelDial("harmony-key", "key", 0, harmony.NoteNames(), nil)),
		unswept(modelDial("harmony-scale", "scale", 0, []string{"major", "minor"}, nil)),
		unswept(modelDial("harmony-play", "play", 0, []string{"off", "on"}, nil)),
	},
}

// songsphere is the Polar embedding's direction wound on a planet that keeps the
// chords before (pkg/harmony). The same keep going between frames.
var modelSongSphere = Model{
	Key: "songsphere", Label: "Song Sphere", Class: ClassParametric, Sound: true, Window: true, Traced: true, Native: NativeMoving,
	Colors: modelColors(3, 4), Opens: ModelOpening{Pose: [3]float64{12, 0, 0}, Links: true},
	Knobs: []ModelKnob{
		{ID: "songsphere-lag", Label: "lag", Def: 90, Min: 10, Max: 170, Step: 5, Unswept: true},
		{ID: "songsphere-wide", Label: "wide", Def: 3.5, Min: 1, Max: 12, Step: 0.5, Unswept: true},
		{ID: "songsphere-fade", Label: "fade", Def: 60, Min: 5, Max: 600, Step: 5, Unswept: true},
		{ID: "songsphere-keep", Label: "keep", Def: 12, Max: 16, Step: 1, Unswept: true},
		{ID: "songsphere-apart", Label: "apart", Def: 30, Max: 60, Step: 5, Unswept: true},
		{ID: "songsphere-follow", Label: "foll", Max: 1, Step: 0.05, Unswept: true},
		lookDial("songsphere-look"),
	},
}

// colorsHeat are the spectrogram's: a magnitude painted on a plane, on heat,
// the colormap it had before its knob became the MAP ring.
var colorsHeat = ModelColors{Src: rackColors.Src, Map: modelColors(0, colormap.First).Map}

var modelSpectrogram = Model{
	Key: "spectrogram", Label: "Spectrogram", NeedsRack: true, Class: ClassAudio, Sound: true, Plane: true, Colors: colorsHeat, Native: NativeAnalyzer,
	Knobs: []ModelKnob{
		// WFN, not "win". The three delay embeddings label a window LENGTH in
		// milliseconds "win", and this is a window FUNCTION — and the two can be on
		// screen at once, because the Spectro group keeps these controls while the
		// spectrogram is being used as a backdrop behind another model. One label
		// meaning two things three inches apart is a label doing harm.
		//
		// The knob's id stays spect-win, so permalinks and patch routings written
		// before the rename still land on it: the id is the wire and the label is what
		// is painted on the panel beside it.
		//
		// The magnitude pair runs over the logarithmic limits, -80 to 80, because that
		// is the scale the spectrogram is in unless it is told otherwise. In linear
		// mode the original allows up to 1000, but its own scale toggle lands at 0..50
		// and 1000 is only reachable by holding a key; a knob that could reach it would
		// give up all its useful resolution to do so. Negative values are clamped away
		// in linear mode, where a magnitude cannot be one.
		//
		// The transform sizes are abbreviated past 512, where the digits stop fitting.
		modelDial("spect-dft", "dft", 4, spectDFTNames(), []string{"64", "128", "256", "512", "1k", "2k", "4k", "8k"}),
		modelKnob("spect-ovl", "ovlp", 50, 5, 95, 5),
		modelDial("spect-win", "wfn", 0, spectWinNames, []string{"hann", "hamm", "bart", "rect"}),
		modelDial("spect-chan", "chan", 0, spectChanNames, nil),
		modelDial("spect-scale", "scale", 0, spectScaleNames, []string{"log", "lin"}),
		modelKnob("spect-min", "min", 0, -80, 80, 1),
		modelKnob("spect-max", "max", 45, -80, 80, 1),
		modelDial("spect-axis", "axis", 0, spectAxisNames, []string{"hz", "note"}),
	},
}

var modelFVF = Model{
	Key: "fvf", Label: "FVF Wobbulator", NeedsRack: true, Class: ClassAudio, Sound: true, Plane: true, Colors: colorsHeat, Native: NativeAnalyzer,
	Knobs: []ModelKnob{
		modelKnob("fvf-gain", "gain", 1, 0.01, 20, 0.01),
		modelKnob("fvf-offset", "offset", 0, 0, 4000, 10),
		modelKnob("fvf-fmin", "fmin", 30, 10, 2000, 10),
		modelKnob("fvf-fmax", "fmax", 6000, 500, 12000, 50),
		modelKnob("fvf-duty", "duty", 0.12, 0.01, 0.5, 0.01),
		modelKnob("fvf-mix", "mix", 1, 0, 1, 0.01),
		modelKnob("fvf-glide", "glide", 0.25, 0.01, 1, 0.01),
	},
}

// recurrence is Audio for the same reason the spectrogram is: it is a
// texture drawn on a plane, with no trail to persist, gradient or scan.
var modelRecurrence = Model{
	Key: "recurrence", Label: "Recurrence Plot", NeedsRack: true, Class: ClassAudio, Sound: true, Plane: true, Native: NativeAnalyzer,
	Knobs: []ModelKnob{
		// What the plot is a plot OF — the raw audio, the delay embedding of
		// that same audio, or the running attractor's own trajectory. A setting
		// rather than a quantity: "traj" is not the third of anything.
		modelDial("rec-src", "src", rpSrcAudio, []string{"audio", "embed", "traj"}, nil),
		modelKnob("rec-win", "win", 100, 20, 2000, 20),
		modelKnob("rec-eps", "ε", 0.05, 0.005, 0.5, 0.005),
		modelKnob("rec-dim", "m", 3, 1, rpMaxDim, 1),
		// The Takens mode's τ, under the same DOM id on purpose — see the SRC
		// note in recurrence_js.go.
		knobTakensTau,
	},
}

// The RTA is Audio for the recurrence plot's reason: it is a picture drawn
// on the screen rather than a trajectory, with no trail to persist, gradient
// or scan. It draws with its own program, as the xy scope does.
var modelRTA = Model{
	Key: "rta", Label: "RTA — Octave Bands", NeedsRack: true, Class: ClassAudio, Sound: true, Native: NativeAnalyzer,
	Knobs: []ModelKnob{
		modelDial("rta-frac", "band", 1, acoustics.RTAFractionNames, acoustics.RTAFractionRing),
		modelDial("rta-chan", "src", 0, tapChanNames, tapChanRing),
		modelKnob("rta-top", "top", 0, -60, 20, 1),
		modelKnob("rta-range", "rnge", 70, 20, 120, 5),
		modelKnob("rta-avg", "avg", 3, 0, 10, 1),
		modelKnob("rta-hold", "hold", 1, 0, 40, 1),
	},
}

// The transfer function is the same kind of thing: curves drawn on the
// screen with their own program, not a trajectory through the trail pipeline.
var modelTransfer = Model{
	Key: "xfer", Label: "Transfer Function", Needs: "Play a sound: this compares its left and right channels", Class: ClassAudio, Sound: true, Native: NativeAnalyzer,
	Knobs: []ModelKnob{
		// Which channel is the reference — what went out — and which is what
		// came back. A swap rather than a rewire, because half the time the
		// cabling makes it the other way round.
		modelDial("xf-swap", "ref", 0, refChanNames, refChanRing),
		modelDial("xf-frac", "band", 2, acoustics.RTAFractionNames, acoustics.RTAFractionRing),
		modelKnob("xf-avg", "avg", 24, acoustics.TransferMinAvg, 128, 1),
		modelKnob("xf-range", "rnge", 40, 6, 60, 2),
		modelKnob("xf-coh", "coh", 5, 0, 10, 1),
		// Which of the three curves the display draws.
		modelDial("xf-show", "show", 0, xfShowNames, xfShowRing),
	},
}

// The waterfall is Parametric rather than Audio: it is a genuine 3-D surface
// and rides the same vertex pipeline the attractors do, so it gets the
// camera, the drag-to-rotate and the gradient. It is the one analyzer here
// that could not be a flat panel.
var modelWaterfall = Model{
	Key: "waterfall", Label: "Waterfall — Spectral Decay", Needs: "Play a sound with SRC on live, or run a sweep, to see it decay", Class: ClassParametric, Sound: true, Window: true, Native: NativeMoving,
	Knobs: []ModelKnob{
		// Which surface: the cumulative spectral decay of a measured impulse, which
		// holds still between sweeps, or a live stack of spectra of whatever is
		// playing, which is the other thing the word waterfall means.
		modelDial("wfall-src", "src", 0, []string{"decay from a sweep", "live spectra"}, []string{"dcay", "live"}),
		// Which channel the live surface analyses. The decay surface has no such
		// choice — it needs both, and REF says which of the two is the reference.
		modelDial("wfall-chan", "chan", 0, tapChanNames, tapChanRing),
		modelKnob("wfall-lines", "line", 16, 4, 64, 1),
		modelKnob("wfall-step", "step", 5, 1, 100, 1),
		modelDial("wfall-fft", "fft", 1, wfallFFTLabels, wfallFFTRing),
		modelKnob("wfall-top", "top", 0, -60, 20, 1),
		modelKnob("wfall-range", "rnge", 40, 10, 80, 5),
		modelKnob("wfall-depth", "dpth", 1, 0.2, 3, 0.1),
		modelDial("wfall-swap", "ref", 0, refChanNames, refChanRing),
	},
}

// The spectrum on a helix, an octave to the turn (pitchspiral.go). It comes
// up on the note source and the hue sweep.
var modelPitchSpiral = Model{
	Key: "pitchspiral", Label: "Pitch Spiral", Class: ClassAudio, Sound: true, Window: true, Native: NativeMoving,
	Colors: modelColors(gradientSourceNote, 4),
	Knobs: []ModelKnob{
		modelDial("pitchspiral-chan", "src", 0, tapChanNames, tapChanRing),
		modelKnob("pitchspiral-top", "top", -10, -60, 20, 1),
		modelKnob("pitchspiral-range", "rnge", 40, 10, 100, 5),
		// Unswept: an average goes on from the last frame, so a cell's value
		// does not decide its picture.
		{ID: "pitchspiral-avg", Label: "avg", Def: 2, Max: 10, Step: 1, Unswept: true},
		modelKnob("pitchspiral-link", "link", 4, 0, SpiralLinkMax, 1),
		modelKnob("pitchspiral-rise", "rise", 0.22, 0, 0.5, 0.01),
	},
}

// A full-screen fragment shader, its own format, ISF or Shadertoy's
// (shader_js.go). A picture drawn over the screen from the sound, as the
// RTA is, with no trail, so Audio.
var modelShader = Model{Key: "shader", Label: "Shader", Class: ClassAudio, Sound: true, Knobs: shaderKnobs()}

// The camera scanned into lines pushed out by its brightness, after the
// Rutt/Etra Scan Processor (ruttetra.go). Lines remade each frame from
// the picture, drawn as a wireframe is, so Geometry.
var modelRuttEtra = Model{
	Key: "ruttetra", Label: "Rutt-Etra", Class: ClassGeometry, Opens: ModelOpening{Pose: [3]float64{-40, 0, 0}, Still: true, Colors: modelColors(1, 8)}, Native: NativeMoving,
	Knobs: []ModelKnob{
		modelKnob(RuttLines, "line", ruttLinesDef, videoin.RuttEtraLinesMin, videoin.RuttEtraLinesMax, 1),
		modelKnob(RuttDisplace, "disp", ruttDispDef, 0, 2, 0.05),
		modelKnob(RuttThresh, "thr", ruttThreshDef, 0, 1, 0.01),
		modelKnob(RuttContrast, "cont", ruttContrastDef, 0.2, 4, 0.05),
		modelDial(RuttColor, "col", 0, RuttColorNames, nil),
		// Unswept: a cell is the scan of one source at its own knobs.
		{ID: RuttSource, Label: "src", Max: 1, Step: 1, Names: RuttSourceNames, Unswept: true},
		{ID: RuttWindow, Label: "win", Def: ruttWindowDef, Min: 4, Max: 150, Step: 1, Unswept: true},
		{ID: RuttStep, Label: "step", Def: ruttStepDef, Min: 10, Max: 250, Step: 5, Unswept: true},
	},
}

// knobTakensTau and knobTakensSmooth are the embeddings' τ and beam
// smoothing, one control each on every model that has them.
var (
	knobTakensTau    = modelKnob("takens-tau", "τ", takens.TauDef, 1, takens.TauMax, 1)
	knobTakensSmooth = modelKnob("takens-smooth", "smth", 4, 1, 16, 1)
)

// refChanNames and refChanRing are a REF switch's positions.
var (
	refChanNames = []string{"left is reference", "right is reference"}
	refChanRing  = []string{"L", "R"}
)

// shaderKnobs are the Shader model's, all read anew every frame. Those a
// shader's own controls and script turn are not in a link.
func shaderKnobs() []ModelKnob {
	out := []ModelKnob{
		modelDial("shader-pick", "shdr", 0, ShaderPickNames(), nil),
		modelKnob("shader-mix", "mix", 1, 0, 1, 0.01),
		modelKnob("shader-speed", "spd", 1, 0, 4, 0.05),
	}
	for i, id := range ShaderKnobs {
		k := modelKnob(id, string(rune('a'+i)), 0.5, 0, 1, 0.005)
		k.Unlinked = true
		out = append(out, k)
	}
	for i := range out {
		out[i].Quiet = true
	}
	return out
}

// polarMapNames are the dial's positions by name — the tooltip on each detent.
var polarMapNames = []string{"tanh", "algebraic", "logarithmic (dB)", "direction only"}

// polarMapRing is what fits AROUND the dial: five runes at most, and for a
// named setting the ring IS the readout (the LED is hidden), so these have to
// be told apart at a glance. "unit" for the direction-only map because that is
// what it draws — the unit sphere — and "sphr" would describe all three.
var polarMapRing = []string{"tanh", "soft", "dB", "unit"}

// xyBasisNames are the dial's positions by name, and xyBasisRing what fits
// around it — the same arrangement as the Stereo Embedding's axes knob, and
// the same reason: for a named setting the ring IS the readout, because seven
// segments cannot spell a word.
var (
	xyBasisNames = []string{"L, R", "mid, side"}
	xyBasisRing  = []string{"LR", "MS"}
)

// xyWinMax is the WIN knob's ceiling, in milliseconds. The window is a SNAPSHOT
// — TimeDomainStereo fills it from the source's ring — so it cannot exceed what
// the ring holds without coming back silently wrapped, which is the trap
// audiosrc.DefaultRingSize is named and exported to describe. 250 ms is 12000
// samples at 48 kHz, comfortably inside the 16384-sample ring, and it is also
// past the point where a phase display is a filled blob whatever the source is
// doing — the Stereo Embedding's WIN tops out here for both of the same reasons.
const xyWinMax = 250
