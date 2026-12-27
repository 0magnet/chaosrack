package attractor

import (
	"slices"
	"strconv"
)

// The Effects bay's first two modules (effects.go). Neither has a switch: SOURCE
// and WAVE have an off, and so has each effect's amount (effectpanel.go).

var moduleEffects = RackModule{
	Title: "Effects", Section: secEffects, Page: "effects", Dragged: true, ID: "effects-module", Doc: "effects", Standard: true,
	Cells: []ControlDesc{
		offFirst(ControlDesc{ID: EffectsSourceID, Label: "source", IsSelect: true, SelectDef: EffectsAll, PermaKey: "exs",
			Options: controlOptions(EffectsSources[1:], []string{"all", "system", "all+sys", "radio", "keys", "drums", "matrix", "looper", "scene"})}),
		{ID: EffectsWetID, Label: "wet", Max: 1, Step: 0.01, Def: 1, PermaKey: "exw"},
		{ID: EffectsLevelID, Label: "level", Max: 2, Step: 0.01, Def: 1, PermaKey: "exg"},

		offAt(ControlDesc{ID: "fx-driv", Label: "drive", Max: 1, Step: 0.01, Def: 0.5, PermaKey: "exd"}, 0),
		offAt(ControlDesc{ID: "fx-vowl", Label: "vowel", Max: 1, Step: 0.01, Def: 1, PermaKey: "exv"}, 0),
		{ID: "fx-mout", Label: "mouth", Max: 1, Step: 0.01, PermaKey: "exm"},

		offAt(ControlDesc{ID: "fx-fold", Label: "fold", Max: 1, Step: 0.01, Def: 0.5, PermaKey: "exf"}, 0),
		offAt(ControlDesc{ID: "fx-verb", Label: "reverb", Max: 1, Step: 0.01, Def: 0.25, PermaKey: "exr"}, 0),
		{ID: EffectsRoomID, Label: "size", Min: 0.3, Max: 6, Step: 0.1, Def: 1.8, PermaKey: "exz"},

		offAt(ControlDesc{ID: "fx-echo", Label: "echo", Max: 1, Step: 0.01, Def: 0.35, PermaKey: "exe"}, 0),
		{ID: "fx-etim", Label: "time", Min: 0.02, Max: 1.5, Step: 0.01, Def: 0.3, PermaKey: "ext"},
		{ID: "fx-efbk", Label: "feedback", Max: 0.95, Step: 0.01, Def: 0.35, PermaKey: "exk"},
	},
	Switches: []ModuleSwitch{{ID: EffectsSwitch, LinkKey: "exo", Unseen: true, Doc: "effect-names"}},
}

var moduleWobbulator = RackModule{
	Title: "Wobbulator", Section: secEffects, Page: "effects", Dragged: true, ID: "wobbulator-module", Doc: "wobbulator", Standard: true,
	Cells: []ControlDesc{
		offFirst(ControlDesc{ID: "fvf-wave", Label: "wave", IsSelect: true, SelectDef: "1", PermaKey: LinkFVFWave, Options: controlOptions([]string{"0", "1", "2"}, []string{"square", "pulse", "sub/2"})}),
		wobbulatorCell("fvf-duty"),
		{ID: "fvf-mod", Label: "mod", IsSelect: true, SelectDef: "0", PermaKey: LinkFVFMod, Options: controlOptions([]string{"0", "1"}, []string{"ring", "AM"})},
		wobbulatorCell("fvf-mix"), wobbulatorCell("fvf-gain"), wobbulatorCell("fvf-offset"),
		wobbulatorCell("fvf-fmin"), wobbulatorCell("fvf-fmax"), wobbulatorCell("fvf-glide"),
	},
	Switches: []ModuleSwitch{
		{ID: WobbulatorSwitch, LinkKey: LinkFVFEffect, Unseen: true, Doc: "effect-names"},
		// How the machine is wired, so neither a link nor Reset All moves it.
		{ID: WobbulatorRoute, Kept: true, Unseen: true, Doc: "effect-names"},
	},
}

// wobbulatorCell is the cell of the wobbulator's knob id.
func wobbulatorCell(id string) ControlDesc {
	k := wobbulatorKnobs[slices.IndexFunc(wobbulatorKnobs, func(k ModelKnob) bool { return k.ID == id })]
	return ControlDesc{ID: id, Label: k.Label, Min: knobStep(k.Min), Max: knobStep(k.Max), Step: knobStep(k.Step), Def: knobStep(k.Def),
		PermaKey: "p." + id, Doc: "p." + id}
}

// knobStep is x as it was written, which a float32 is not quite.
func knobStep(x float32) float64 {
	v, _ := strconv.ParseFloat(strconv.FormatFloat(float64(x), 'g', -1, 32), 64) //nolint:errcheck // it was just written
	return v
}
