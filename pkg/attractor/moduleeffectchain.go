package attractor

// The Effects bay's modules for the effects of pkg/effectchain (effectchain.go).
// Cells go down the columns: in Sweep, Crush and Picture an effect is a row.
// Each begins with its kind or amount, which is named after it and has its off.

var moduleSweep = RackModule{
	Title: "Sweep", Section: secEffects, Page: "effects", Dragged: true, ID: "sweep-module", Doc: "sweep", Standard: true,
	Cells: []ControlDesc{
		offFirst(ControlDesc{ID: "fx-flt-type", Label: "filter", IsSelect: true, SelectDef: "0", PermaKey: "zft", Options: chainPlaces("low", "band", "high")}),
		offUnder(ControlDesc{ID: "fx-phs-dpth", Label: "phaser", Route: "dpth", Max: 1, Step: 0.01, Def: 0.7, PermaKey: "zpd"}),
		offUnder(ControlDesc{ID: "fx-flg-dpth", Label: "flanger", Route: "dpth", Max: 1, Step: 0.01, Def: 0.7, PermaKey: "zld"}),

		{ID: "fx-flt-freq", Label: "freq", Min: 50, Max: 8000, Step: 10, Def: 900, PermaKey: "zff"},
		{ID: "fx-phs-freq", Label: "freq", Min: 100, Max: 4000, Step: 10, Def: 800, PermaKey: "zpf"},
		{ID: "fx-flg-time", Label: "time", Min: 0.5, Max: 10, Step: 0.1, Def: 3, PermaKey: "zlt"},

		{ID: "fx-flt-reso", Label: "reso", Max: 1, Step: 0.01, Def: 0.6, PermaKey: "zfq"},
		{ID: "fx-phs-fbk", Label: "feedback", Route: "fbk", Max: 0.9, Step: 0.01, Def: 0.5, PermaKey: "zpk"},
		{ID: "fx-flg-fbk", Label: "feedback", Route: "fbk", Max: 0.9, Step: 0.01, Def: 0.5, PermaKey: "zlk"},

		{ID: "fx-flt-rate", Label: "rate", Min: 0.05, Max: 10, Step: 0.05, Def: 0.3, PermaKey: "zfr"},
		{ID: "fx-phs-rate", Label: "rate", Min: 0.05, Max: 10, Step: 0.05, Def: 0.4, PermaKey: "zpr"},
		{ID: "fx-flg-rate", Label: "rate", Min: 0.05, Max: 10, Step: 0.05, Def: 0.2, PermaKey: "zlr"},

		{ID: "fx-flt-dpth", Label: "depth", Route: "dpth", Max: 1, Step: 0.01, Def: 0.6, PermaKey: "zfd"},
		{ID: "fx-phs-wide", Label: "wide", Max: 1, Step: 0.01, Def: 0.3, PermaKey: "zpw"},
		{ID: "fx-flg-wide", Label: "wide", Max: 1, Step: 0.01, Def: 0.3, PermaKey: "zlw"},
	},
	Switches: []ModuleSwitch{
		{ID: "fx-flt-on", LinkKey: "zfo", Unseen: true, Doc: "effect-names"},
		{ID: "fx-phs-on", LinkKey: "zpo", Unseen: true, Doc: "effect-names"},
		{ID: "fx-flg-on", LinkKey: "zlo", Unseen: true, Doc: "effect-names"},
	},
}

var moduleCrush = RackModule{
	Title: "Crush", Section: secEffects, Page: "effects", Dragged: true, ID: "crush-module", Doc: "crush", Standard: true,
	Cells: []ControlDesc{
		offUnder(ControlDesc{ID: "fx-cru-bits", Label: "crush", Route: "bits", Min: 1, Max: 12, Step: 1, Def: 4, PermaKey: "zcb"}),
		withOnNearest(offAt(ControlDesc{ID: "fx-shf-hz", Label: "shift", Route: "hz", Min: -1000, Max: 1000, Step: 1, Def: 150, Signed: true, PermaKey: "zsh"}, 0), "0.01"),
		offUnder(ControlDesc{ID: "fx-stu-reps", Label: "stutter", Route: "reps", Min: 2, Max: 16, Step: 1, Def: 4, PermaKey: "zun"}),

		{ID: "fx-cru-rate", Label: "rate", Min: 200, Max: 24000, Step: 100, Def: 6000, PermaKey: "zcr"},
		{ID: "fx-shf-fbk", Label: "feedback", Route: "fbk", Max: 0.9, Step: 0.01, PermaKey: "zsk"},
		{ID: "fx-stu-time", Label: "time", Min: 0.02, Max: 0.5, Step: 0.01, Def: 0.12, PermaKey: "zut"},
	},
	Switches: []ModuleSwitch{
		{ID: "fx-cru-on", LinkKey: "zco", Unseen: true, Doc: "effect-names"},
		{ID: "fx-shf-on", LinkKey: "zso", Unseen: true, Doc: "effect-names"},
		{ID: "fx-stu-on", LinkKey: "zuo", Unseen: true, Doc: "effect-names"},
	},
}

var moduleBlend = RackModule{
	Title: "Blend", Section: secEffects, Page: "effects", Dragged: true, ID: "blend-module", Doc: "blend", Standard: true,
	Cells: []ControlDesc{
		offAt(ControlDesc{ID: "fx-voc-mix", Label: "vocoder", Route: "mix", Max: 1, Step: 0.01, Def: 1, PermaKey: "zvm"}, 0),
		{ID: "fx-voc-frmt", Label: "formant", Route: "frmt", Min: -6, Max: 6, Step: 0.1, Signed: true, PermaKey: "zvf"},
		{ID: "fx-voc-resp", Label: "response", Route: "resp", Min: 0.005, Max: 0.3, Step: 0.005, Def: 0.02, PermaKey: "zvr"},

		offAt(ControlDesc{ID: "fx-mdl-dpth", Label: "model", Route: "dpth", Max: 1, Step: 0.01, Def: 1, PermaKey: "zmd"}, 0),
		offUnder(ControlDesc{ID: "fx-str-ring", Label: "strings", Route: "ring", Min: 0.2, Max: 12, Step: 0.1, Def: 3, PermaKey: "zrr"}),
		withOnNearest(offAt(ControlDesc{ID: "fx-pit-harm", Label: "harmony", Route: "harm", Min: -12, Max: 12, Step: 1, Def: 7, Signed: true, PermaKey: "zhh",
			Inner: &ControlDesc{ID: HarmonySourceID, Label: "harmony from", IsSelect: true, SelectDef: "0", PermaKey: "zhf", Options: chainPlaces("pitch", "sound")}}, 0), "0.01"),

		{ID: "fx-mdl-sig", Label: "signal", IsSelect: true, SelectDef: "0", PermaKey: "zms", Options: chainPlaces("xy", "yz", "zx")},
		{ID: "fx-str-tone", Label: "tone", Max: 1, Step: 0.01, Def: 0.6, PermaKey: "zrt"},
		offAt(ControlDesc{ID: "fx-pit-tune", Label: "pitch", Route: "tune", Min: -12, Max: 12, Step: 1, Signed: true, PermaKey: "zht"}, 0),
	},
	Switches: []ModuleSwitch{
		{ID: "fx-mdl-on", LinkKey: "zmo", Unseen: true, Doc: "effect-names"},
		{ID: "fx-voc-on", LinkKey: "zvo", Unseen: true, Doc: "effect-names"},
		{ID: "fx-str-on", LinkKey: "zro", Unseen: true, Doc: "effect-names"},
		{ID: "fx-pit-on", LinkKey: "zho", Unseen: true, Doc: "effect-names"},
	},
}

var moduleFreeze = RackModule{
	Title: "Freeze", Section: secEffects, Page: "effects", Dragged: true, ID: "freeze-module", Doc: "freeze", Standard: true,
	Cells: []ControlDesc{
		freezeCell(),
		{ID: "fx-frz-mix", Label: "mix", Max: 1, Step: 0.01, Def: 1, PermaKey: "zzm"},
		offFirst(ControlDesc{ID: EffectsTape, Label: "tape", IsSelect: true, SelectDef: tapeRun, Options: controlOptions([]string{tapeRun, tapeStopped, tapeReversed}, nil)}),

		offAt(ControlDesc{ID: "fx-grn-mix", Label: "grains", Route: "mix", Max: 1, Step: 0.01, Def: 0.8, PermaKey: "zgm"}, 0),
		{ID: "fx-grn-spry", Label: "spray", Route: "spry", Max: 1, Step: 0.01, Def: 0.5, PermaKey: "zgp"},
		{ID: "fx-tap-wobl", Label: "wobble", Route: "wobl", Max: 1, Step: 0.01, Def: 0.5, PermaKey: "ztw"},

		{ID: "fx-grn-size", Label: "size", Min: 20, Max: 300, Step: 5, Def: 90, PermaKey: "zgs"},
		{ID: "fx-grn-tune", Label: "tune", Min: -12, Max: 12, Step: 1, Signed: true, PermaKey: "zgt"},
		{ID: "fx-tap-rate", Label: "rate", Min: 0.2, Max: 8, Step: 0.1, Def: 1, PermaKey: "ztr"},

		{ID: "fx-grn-dens", Label: "density", Route: "dens", Min: 2, Max: 60, Step: 1, Def: 22, PermaKey: "zgd"},
		{ID: "fx-grn-wide", Label: "wide", Max: 1, Step: 0.01, Def: 0.6, PermaKey: "zgw"},
		{ID: "fx-tap-time", Label: "time", Min: 0.1, Max: 2, Step: 0.1, Def: 0.8, PermaKey: "ztt"},
	},
	Switches: []ModuleSwitch{
		{ID: "fx-frz-on", LinkKey: "zzo", Unseen: true, Doc: "effect-names"},
		{ID: "fx-grn-on", LinkKey: "zgo", Unseen: true, Doc: "effect-names"},
		{ID: tapeSwitch, LinkKey: "zto", Unseen: true, Doc: "effect-names"},
		{ID: tapeStop, LinkKey: "zts", Unseen: true, Doc: "effect-names"},
		{ID: tapeBackwards, LinkKey: "ztb", Unseen: true, Doc: "effect-names"},
	},
}

// freezeCell is off, hold, and then how often another moment is taken.
func freezeCell() ControlDesc {
	d := offUnder(ControlDesc{ID: "fx-frz-evry", Label: "freeze", Route: "evry", Max: 8, Step: 0.1, PermaKey: "zze"})
	d.Words = []ControlOption{{Value: "0", Text: "hold"}}
	return d
}

// withOnNearest is d, off at a value an old link may have with the effect on: it
// is at v then.
func withOnNearest(d ControlDesc, v string) ControlDesc {
	d.OnNearest = v
	return d
}
