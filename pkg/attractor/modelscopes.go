package attractor

import "github.com/0magnet/pisano/pkg/pisano"

// The descriptors (Model) of the curves traced in time: the Turtle Path and
// the Scope group's figures. The XY scope is with the models drawn from
// sound (modelsounds.go).

// The turtle is a walk on a lattice, not a flow — nothing is integrated, so it
// is not in the flow registry and FLOW sonification has no field to run.
// It is a curve traced in time all the same, which is what gets it the
// trail, the persist painting and Model Out SCAN.
var modelTurtle = Model{
	Key: "turtle", Label: "Turtle Path", Class: ClassParametric, Opens: opens(0, 0, 0, 3, 8), Traced: true, Clocked: true, Native: NativeMoving,
	Knobs: []ModelKnob{
		// A turtle path has no continuous parameters; these are the arithmetic
		// itself, and they are pisano's flags — mod, seq, mul, cap, reps, tint,
		// trail, cycle. MOD 0 means no modulus at all: the sequence unreduced.
		// CAP 0 lets the modulus pick its own term limit.
		modelKnob("turtle-mod", "mod", 25, 0, turtleModMax, 1),
		modelDial("turtle-seq", "seq", 0, turtleSeqNames(), nil),
		modelKnob("turtle-mul", "mul", 1, 1, 12, 1),
		modelKnob("turtle-cap", "cap", 0, 0, turtleCapMost, 100),
		modelKnob("turtle-dim", "dim", 3, 2, 3, 1),
		modelDial("turtle-tint", "tint", 0, turtleTintNames(), []string{"step", "pass", "vis", "head", "turn", "term", "age"}),
		modelDial("turtle-trail", "trail", 0, turtleTrailNames(), []string{"whol", "long", "shrt", "comt"}),
		modelDial("turtle-cam", "cam", 0, turtleCamNames(), []string{"auto", "fit", "lock", "head"}),
		modelDial("turtle-view", "view", 0, turtleViewNames(), []string{"free", "end", "back", "acrs", "up"}),
		modelKnob("turtle-cycle", "cycle", 0, 0, 30, 1),
		modelDial("turtle-turn", "turn", 0, []string{"square", "arc"}, TurtleTurns),
		unswept(modelKnob("turtle-angle", "angle", turtleAngleSquare, 0, 180, 1)),
		unswept(modelDial("turtle-step", "step", 0, turtleStrides, []string{"one", "term", "spir"})),
	},
}

var modelLissajous = Model{
	Key: "lissajou", Label: "Lissajous", Class: ClassParametric, Opens: opens(-15, 30, 0, 3, 4), Traced: true, Clocked: true,
	Figure: figureLissajous,
	Shape:  shapeLissajous,
	Knobs: []ModelKnob{
		modelKnob("lissajou-a", "a", 3, 1, 20, 1),
		modelKnob("lissajou-b", "b", 2, 1, 20, 1),
		modelKnob("lissajou-c", "c", 5, 1, 20, 1),
	},
}

var modelGraphicArtist = Model{
	Key: "graphicartist", Label: "Graphic Artist", Class: ClassParametric, Opens: opens(-15, 30, 0, 3, 8), Traced: true, Clocked: true, Native: NativeMoving,
	Knobs: []ModelKnob{
		// LEVEL A/B/D + HARMONIC B/C/D (integer) + WAVEFORM A/B/C/D,
		// triangle or square (the article's S1–S4, positions of the bank).
		// Short labels (Lv/Hm + oscillator letter) so they fit to the left of the
		// centered LED without overlapping it.
		modelKnob("ga-la", "LvA", 0.55, 0, 1, 0.05),
		modelKnob("ga-lb", "LvB", 0.45, 0, 1, 0.05),
		modelKnob("ga-ld", "LvD", 0.55, 0, 1, 0.05),
		modelKnob("ga-hb", "HmB", 2, 1, 16, 0.01),
		modelKnob("ga-hc", "HmC", 12, 1, 32, 0.01),
		modelKnob("ga-hd", "HmD", 1, 0.5, 16, 0.01),
		modelDial("ga-wa", "WvA", 0, GraphicArtistWaves, nil),
		modelDial("ga-wb", "WvB", 0, GraphicArtistWaves, nil),
		modelDial("ga-wc", "WvC", 0, GraphicArtistWaves, nil),
		modelDial("ga-wd", "WvD", 0, GraphicArtistWaves, nil),
		// Whether each oscillator is synced to A, and how C is split
		// (graphicartist.go).
		modelDial("ga-yb", "SynB", 1, graphicArtistSyncNames, nil),
		modelDial("ga-yc", "SynC", 1, graphicArtistSyncNames, nil),
		modelDial("ga-yd", "SynD", 1, graphicArtistSyncNames, nil),
		modelDial("ga-ps", "Split", 0, []string{"exact ±45°", "RC networks"}, nil),
		modelKnob("ga-slb", "SlipB", gaSlipB, -1, 1, 0.01),
		modelKnob("ga-slc", "SlipC", gaSlipC, -1, 1, 0.01),
		modelKnob("ga-sld", "SlipD", gaSlipD, -1, 1, 0.01),
	},
}

var modelPong = Model{
	Key: "pong", Label: "Scope Pong", Class: ClassParametric, Opens: opens(0, 0, 0, 0, 4), Traced: true, Clocked: true, FaceOn: true,
	Knobs: []ModelKnob{
		// Game feel — ball speed, paddle size, machine skill — and the two
		// paddle pots, which Pong's motors turn: a link does not carry them.
		modelKnob("pong-speed", "speed", 1, 0.2, 3, 0.05),
		modelKnob("pong-paddle", "paddle", 0.42, 0.1, 0.9, 0.01),
		modelKnob("pong-skill", "skill", 0.7, 0, 1, 0.05),
		{ID: "pong-pad-l", Label: "left", Min: -1, Max: 1, Step: 0.01, Quiet: true, Unlinked: true},
		{ID: "pong-pad-r", Label: "right", Min: -1, Max: 1, Step: 0.01, Quiet: true, Unlinked: true},
	},
}

var modelScopeText = Model{
	Key: "scopetext", Label: "Fourier Text", Class: ClassParametric, Opens: opens(0, 0, 0, 0, 4), Traced: true, Clocked: true, FaceOn: true, Native: NativeMoving,
	Knobs: []ModelKnob{
		// How many harmonics of the beam tour survive.
		modelKnob("stext-harm", "harm", 24, 1, 64, 1),
	},
}

var modelScopeClock = Model{Key: "scopeclock", Label: "Scope Clock", Class: ClassParametric, Opens: opens(0, 0, 0, 1, 4), Traced: true, FaceOn: true, Native: NativeMoving}

var modelBounceBall = Model{
	Key: "bounceball", Label: "Bouncing Ball", Class: ClassParametric, Opens: opens(0, 0, 0, 0, 8), Traced: true, Clocked: true, FaceOn: true,
	Knobs: []ModelKnob{
		// The analog-computer demo's panel pots, and the drop height its Drop
		// switch releases from.
		modelKnob("bounce-grav", "grav", 12, 2, 30, 0.5),
		modelKnob("bounce-rest", "bounce", 0.88, 0.5, 0.99, 0.01),
		modelKnob("bounce-drift", "drift", 0.7, 0, 2, 0.05),
		modelKnob("bounce-height", "height", 0.9, 0.2, 1, 0.05),
	},
}

// turtleModMax is the MOD knob's top, kept beside the knob definition it has to
// agree with so cycling wraps where the dial does.
const turtleModMax float32 = 300

// The dials' names, for the page's panel.

func turtleCamNames() []string {
	return turtleNames(len(turtleCams), func(i int) string { return turtleCams[i].name })
}
func turtleTrailNames() []string {
	return turtleNames(len(turtleTrails), func(i int) string { return turtleTrails[i].name })
}
func turtleSeqNames() []string {
	return turtleNames(len(turtleSequences), func(i int) string { return turtleSequences[i].name })
}
func turtleTintNames() []string {
	m := pisano.TintModes()
	return turtleNames(len(m), func(i int) string { return m[i].String() })
}

func turtleNames(n int, at func(int) string) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = at(i)
	}
	return out
}
