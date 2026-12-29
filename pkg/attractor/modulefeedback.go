package attractor

// The Feedback module: what the row FEEDBACK of the Picture module has no room for, of
// the controls of a camera that looks at its own monitor (pkg/videochain).

var moduleFeedback = RackModule{
	Title: "Feedback", Section: secInside, Page: "play", InAudioRack: true, ID: "feedback-module", Doc: "feedback", Standard: true,
	Cells: []ControlDesc{
		{ID: "vfx-fbk-foc", Label: "focus", Route: "foc", Max: 1, Step: 0.01, PermaKey: "xff"},
		{ID: "vfx-fbk-neg", Label: "negative", Route: "neg", Max: 1, Step: 0.01, PermaKey: "xfn"},
		{ID: "vfx-fbk-up", Label: "up", Min: -1, Max: 1, Step: 0.01, Signed: true, PermaKey: "xfu"},
	},
}
