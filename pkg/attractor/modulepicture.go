package attractor

// The Video bay's module for the effects of pkg/videochain on its picture
// (pictureeffects.go): an effect to a column, and the feedback in the last row.

var modulePicture = RackModule{
	Title: "Picture", Section: secVideo, Page: "play", InAudioRack: true, ID: "picture-module", Doc: "picture", Standard: true,
	Cells: []ControlDesc{
		offUnder(ControlDesc{ID: "vfx-mir-fold", Label: "mirror", Route: "fold", Min: 1, Max: 12, Step: 1, Def: 6, PermaKey: "xmf"}),
		{ID: "vfx-mir-angl", Label: "angle", Route: "angl", Min: -180, Max: 180, Step: 1, Signed: true, PermaKey: "xma"},
		offAt(ControlDesc{ID: "vfx-fbk-gain", Label: "feedback", Route: "gain", Max: 0.98, Step: 0.01, Def: 0.93, PermaKey: "xfg"}, 0),

		offUnder(ControlDesc{ID: "vfx-key-wide", Label: "key", Route: "wide", Max: 1, Step: 0.01, Def: 0.4, PermaKey: "xkw"}),
		{ID: "vfx-key-hue", Label: "hue", Max: 360, Step: 1, Def: 120, PermaKey: "xkh"},
		{ID: "vfx-fbk-zoom", Label: "zoom", Min: -3, Max: 3, Step: 0.05, Def: 1, Signed: true, PermaKey: "xfz"},

		offUnder(ControlDesc{ID: "vfx-col-splt", Label: "color", Route: "splt", Max: 1, Step: 0.01, Def: 0.2, PermaKey: "xcs"}),
		{ID: "vfx-col-hue", Label: "hue", Min: -180, Max: 180, Step: 1, Def: 90, Signed: true, PermaKey: "xch"},
		{ID: "vfx-fbk-turn", Label: "turn", Min: -180, Max: 180, Step: 1, Def: 15, Signed: true, PermaKey: "xft"},

		offUnder(ControlDesc{ID: "vfx-edg-gain", Label: "edges", Route: "gain", Max: 8, Step: 0.1, Def: 2, PermaKey: "xeg"}),
		{ID: "vfx-edg-mix", Label: "mix", Max: 1, Step: 0.01, PermaKey: "xem"},
		{ID: "vfx-fbk-side", Label: "side", Min: -1, Max: 1, Step: 0.01, Signed: true, PermaKey: "xfs"},

		offUnder(ControlDesc{ID: "vfx-trl-time", Label: "trails", Route: "time", Min: 0.05, Max: 5, Step: 0.05, Def: 0.6, PermaKey: "xtt"}),
		{ID: "vfx-trl-hue", Label: "hue", Min: -360, Max: 360, Step: 5, Signed: true, PermaKey: "xth"},
		{ID: "vfx-fbk-hue", Label: "hue", Min: -360, Max: 360, Step: 5, Signed: true, PermaKey: "xfh"},
	},
	Switches: []ModuleSwitch{
		{ID: "vfx-mir-on", LinkKey: "xmo", Unseen: true, Doc: "effect-names"},
		{ID: "vfx-key-on", LinkKey: "xko", Unseen: true, Doc: "effect-names"},
		{ID: "vfx-col-on", LinkKey: "xco", Unseen: true, Doc: "effect-names"},
		{ID: "vfx-edg-on", LinkKey: "xeo", Unseen: true, Doc: "effect-names"},
		{ID: "vfx-fbk-on", LinkKey: "xfo", Unseen: true, Doc: "effect-names"},
		{ID: "vfx-trl-on", LinkKey: "xto", Unseen: true, Doc: "effect-names"},
	},
}
