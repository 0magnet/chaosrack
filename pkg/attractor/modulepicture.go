package attractor

// The Video bay's modules for the effects of pkg/videochain on its picture
// (pictureeffects.go). Each effect begins a column with its switch.

var modulePicture = RackModule{
	Title: "Picture", Section: secVideo, Page: "play", InAudioRack: true, ID: "picture-module", Doc: "picture",
	Cells: []ControlDesc{
		{ID: "vfx-mir-fold", Label: "fold", Min: 1, Max: 12, Step: 1, Def: 6, PermaKey: "xmf"},
		{ID: "vfx-mir-angl", Label: "angl", Min: -180, Max: 180, Step: 1, Signed: true, PermaKey: "xma"},
		{ID: "vfx-key-hue", Label: "hue", Max: 360, Step: 1, Def: 120, PermaKey: "xkh"},
		{ID: "vfx-key-wide", Label: "wide", Max: 1, Step: 0.01, Def: 0.4, PermaKey: "xkw"},
		{ID: "vfx-col-hue", Label: "hue", Min: -180, Max: 180, Step: 1, Def: 90, Signed: true, PermaKey: "xch"},
		{ID: "vfx-col-splt", Label: "splt", Max: 1, Step: 0.01, Def: 0.2, PermaKey: "xcs"},
		{ID: "vfx-edg-gain", Label: "gain", Max: 8, Step: 0.1, Def: 2, PermaKey: "xeg"},
		{ID: "vfx-edg-mix", Label: "mix", Max: 1, Step: 0.01, PermaKey: "xem"},
	},
	Switches: []ModuleSwitch{
		{ID: "vfx-mir-on", Label: "Mirr", LinkKey: "xmo", Cell: 1},
		{ID: "vfx-key-on", Label: "Key", LinkKey: "xko", Cell: 4},
		{ID: "vfx-col-on", Label: "Colr", LinkKey: "xco", Cell: 7},
		{ID: "vfx-edg-on", Label: "Edge", LinkKey: "xeo", Cell: 10},
	},
}

var moduleFeedback = RackModule{
	Title: "Feedback", Section: secVideo, Page: "play", InAudioRack: true, ID: "feedback-module", Doc: "feedback",
	Cells: []ControlDesc{
		{ID: "vfx-fbk-gain", Label: "gain", Max: 0.98, Step: 0.01, Def: 0.93, PermaKey: "xfg"},
		{ID: "vfx-fbk-hue", Label: "hue", Min: -360, Max: 360, Step: 5, Signed: true, PermaKey: "xfh"},
		{ID: "vfx-fbk-zoom", Label: "zoom", Min: -3, Max: 3, Step: 0.05, Def: 1, Signed: true, PermaKey: "xfz"},
		{ID: "vfx-fbk-turn", Label: "turn", Min: -180, Max: 180, Step: 1, Def: 15, Signed: true, PermaKey: "xft"},
		{ID: "vfx-fbk-side", Label: "side", Min: -1, Max: 1, Step: 0.01, Signed: true, PermaKey: "xfs"},
		{ID: "vfx-trl-time", Label: "time", Min: 0.05, Max: 5, Step: 0.05, Def: 0.6, PermaKey: "xtt"},
		{ID: "vfx-trl-hue", Label: "hue", Min: -360, Max: 360, Step: 5, Signed: true, PermaKey: "xth"},
	},
	Switches: []ModuleSwitch{
		{ID: "vfx-fbk-on", Label: "Fdbk", LinkKey: "xfo", Cell: 1},
		{ID: "vfx-trl-on", Label: "Trls", LinkKey: "xto", Cell: 7},
	},
}
