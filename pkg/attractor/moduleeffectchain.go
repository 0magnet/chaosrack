package attractor

// The Effects bay's modules for the effects of pkg/effectchain (effectchain.go).
// Each effect begins a column with its switch.

var moduleSweep = RackModule{
	Title: "Sweep", Section: secEffects, Page: "effects", Dragged: true, ID: "sweep-module", Doc: "sweep",
	Cells: []ControlDesc{
		{ID: "fx-flt-type", Label: "type", IsSelect: true, SelectDef: "0", PermaKey: "zft", Options: chainPlaces("low", "band", "high")},
		{ID: "fx-flt-freq", Label: "freq", Min: 50, Max: 8000, Step: 10, Def: 900, PermaKey: "zff"},
		{ID: "fx-flt-reso", Label: "reso", Max: 1, Step: 0.01, Def: 0.6, PermaKey: "zfq"},
		{ID: "fx-flt-rate", Label: "rate", Min: 0.05, Max: 10, Step: 0.05, Def: 0.3, PermaKey: "zfr"},
		{ID: "fx-flt-dpth", Label: "dpth", Max: 1, Step: 0.01, Def: 0.6, PermaKey: "zfd"},
		{ID: "fx-phs-rate", Label: "rate", Min: 0.05, Max: 10, Step: 0.05, Def: 0.4, PermaKey: "zpr"},
		{ID: "fx-phs-dpth", Label: "dpth", Max: 1, Step: 0.01, Def: 0.7, PermaKey: "zpd"},
		{ID: "fx-phs-fbk", Label: "fbk", Max: 0.9, Step: 0.01, Def: 0.5, PermaKey: "zpk"},
		{ID: "fx-phs-freq", Label: "freq", Min: 100, Max: 4000, Step: 10, Def: 800, PermaKey: "zpf"},
		{ID: "fx-phs-wide", Label: "wide", Max: 1, Step: 0.01, Def: 0.3, PermaKey: "zpw"},
		{ID: "fx-flg-rate", Label: "rate", Min: 0.05, Max: 10, Step: 0.05, Def: 0.2, PermaKey: "zlr"},
		{ID: "fx-flg-dpth", Label: "dpth", Max: 1, Step: 0.01, Def: 0.7, PermaKey: "zld"},
		{ID: "fx-flg-fbk", Label: "fbk", Max: 0.9, Step: 0.01, Def: 0.5, PermaKey: "zlk"},
		{ID: "fx-flg-time", Label: "time", Min: 0.5, Max: 10, Step: 0.1, Def: 3, PermaKey: "zlt"},
		{ID: "fx-flg-wide", Label: "wide", Max: 1, Step: 0.01, Def: 0.3, PermaKey: "zlw"},
	},
	Switches: []ModuleSwitch{
		{ID: "fx-flt-on", Label: "Filt", LinkKey: "zfo", Cell: 1},
		{ID: "fx-phs-on", Label: "Phas", LinkKey: "zpo", Cell: 7},
		{ID: "fx-flg-on", Label: "Flng", LinkKey: "zlo", Cell: 13},
	},
}

var moduleCrush = RackModule{
	Title: "Crush", Section: secEffects, Page: "effects", Dragged: true, ID: "crush-module", Doc: "crush",
	Cells: []ControlDesc{
		{ID: "fx-cru-bits", Label: "bits", Min: 1, Max: 12, Step: 1, Def: 4, PermaKey: "zcb"},
		{ID: "fx-cru-rate", Label: "rate", Min: 200, Max: 24000, Step: 100, Def: 6000, PermaKey: "zcr"},
		{ID: "fx-shf-hz", Label: "hz", Min: -1000, Max: 1000, Step: 1, Def: 150, Signed: true, PermaKey: "zsh"},
		{ID: "fx-shf-fbk", Label: "fbk", Max: 0.9, Step: 0.01, PermaKey: "zsk"},
		{ID: "fx-stu-time", Label: "time", Min: 0.02, Max: 0.5, Step: 0.01, Def: 0.12, PermaKey: "zut"},
		{ID: "fx-stu-reps", Label: "reps", Min: 2, Max: 16, Step: 1, Def: 4, PermaKey: "zun"},
	},
	Switches: []ModuleSwitch{
		{ID: "fx-cru-on", Label: "Crsh", LinkKey: "zco", Cell: 1},
		{ID: "fx-shf-on", Label: "Shft", LinkKey: "zso", Cell: 4},
		{ID: "fx-stu-on", Label: "Sttr", LinkKey: "zuo", Cell: 7},
	},
}

var moduleBlend = RackModule{
	Title: "Blend", Section: secEffects, Page: "effects", Dragged: true, ID: "blend-module", Doc: "blend",
	Cells: []ControlDesc{
		{ID: "fx-mdl-dpth", Label: "dpth", Max: 1, Step: 0.01, Def: 1, PermaKey: "zmd"},
		{ID: "fx-mdl-sig", Label: "sig", IsSelect: true, SelectDef: "0", PermaKey: "zms", Options: chainPlaces("xy", "yz", "zx")},
		{ID: "fx-voc-frmt", Label: "frmt", Min: -6, Max: 6, Step: 0.1, Signed: true, PermaKey: "zvf"},
		{ID: "fx-voc-resp", Label: "resp", Min: 0.005, Max: 0.3, Step: 0.005, Def: 0.02, PermaKey: "zvr"},
		{ID: "fx-str-ring", Label: "ring", Min: 0.2, Max: 12, Step: 0.1, Def: 3, PermaKey: "zrr"},
		{ID: "fx-str-tone", Label: "tone", Max: 1, Step: 0.01, Def: 0.6, PermaKey: "zrt"},
		{ID: "fx-pit-tune", Label: "tune", Min: -12, Max: 12, Step: 1, Signed: true, PermaKey: "zht"},
		{ID: "fx-pit-harm", Label: "harm", Min: -12, Max: 12, Step: 1, Def: 7, Signed: true, PermaKey: "zhh"},
	},
	Switches: []ModuleSwitch{
		{ID: "fx-mdl-on", Label: "Modl", LinkKey: "zmo", Cell: 1},
		{ID: "fx-voc-on", Label: "Vocd", LinkKey: "zvo", Cell: 4},
		{ID: "fx-str-on", Label: "Strg", LinkKey: "zro", Cell: 7},
		{ID: "fx-pit-on", Label: "Ptch", LinkKey: "zho", Cell: 10},
	},
}

var moduleFreeze = RackModule{
	Title: "Freeze", Section: secEffects, Page: "effects", Dragged: true, ID: "freeze-module", Doc: "freeze",
	Cells: []ControlDesc{
		{ID: "fx-frz-evry", Label: "evry", Max: 8, Step: 0.1, PermaKey: "zze"},
		{ID: "fx-frz-mix", Label: "mix", Max: 1, Step: 0.01, Def: 1, PermaKey: "zzm"},
		{ID: "fx-grn-size", Label: "size", Min: 20, Max: 300, Step: 5, Def: 90, PermaKey: "zgs"},
		{ID: "fx-grn-dens", Label: "dens", Min: 2, Max: 60, Step: 1, Def: 22, PermaKey: "zgd"},
		{ID: "fx-grn-spry", Label: "spry", Max: 1, Step: 0.01, Def: 0.5, PermaKey: "zgp"},
		{ID: "fx-grn-tune", Label: "tune", Min: -12, Max: 12, Step: 1, Signed: true, PermaKey: "zgt"},
		{ID: "fx-grn-mix", Label: "mix", Max: 1, Step: 0.01, Def: 0.8, PermaKey: "zgm"},
		{ID: "fx-tap-wobl", Label: "wobl", Max: 1, Step: 0.01, Def: 0.5, PermaKey: "ztw"},
		{ID: "fx-tap-rate", Label: "rate", Min: 0.2, Max: 8, Step: 0.1, Def: 1, PermaKey: "ztr"},
		{ID: "fx-tap-time", Label: "time", Min: 0.1, Max: 2, Step: 0.1, Def: 0.8, PermaKey: "ztt"},
	},
	Switches: []ModuleSwitch{
		{ID: "fx-frz-on", Label: "Frez", LinkKey: "zzo", Cell: 1},
		{ID: "fx-grn-on", Label: "Grns", LinkKey: "zgo", Cell: 4},
		{ID: "fx-tap-on", Label: "Tape", LinkKey: "zto", Cell: 10},
		{ID: "fx-tap-stop", Label: "Stop", LinkKey: "zts", Cell: 14},
		{ID: "fx-tap-back", Label: "Back", LinkKey: "ztb", Cell: 15},
	},
}
