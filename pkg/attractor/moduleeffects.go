package attractor

import (
	"slices"
	"strconv"
)

// The Effects bay's two modules (effects.go).

var moduleEffects = RackModule{
	Title: "Effects", Section: secEffects, Page: "effects", Dragged: true, ID: "effects-module", Doc: "effects",
	Cells: []ControlDesc{
		{ID: EffectsSourceID, Label: "src", IsSelect: true, SelectDef: EffectsAll, PermaKey: "exs",
			Options: controlOptions(EffectsSources, []string{"all", "rdio", "keys", "drum", "mtrx", "loop", "scne"})},
		{ID: EffectsWetID, Label: "wet", Max: 1, Step: 0.01, Def: 1, PermaKey: "exw"},
		{ID: "fx-driv", Label: "drive", Max: 1, Step: 0.01, PermaKey: "exd"},
		{ID: "fx-fold", Label: "fold", Max: 1, Step: 0.01, PermaKey: "exf"},
		{ID: "fx-vowl", Label: "vowl", Max: 1, Step: 0.01, PermaKey: "exv"},
		{ID: "fx-mout", Label: "mouth", Max: 1, Step: 0.01, PermaKey: "exm"},
		{ID: "fx-etim", Label: "time", Min: 0.02, Max: 1.5, Step: 0.01, Def: 0.3, PermaKey: "ext"},
		{ID: "fx-efbk", Label: "fbk", Max: 0.95, Step: 0.01, Def: 0.35, PermaKey: "exk"},
		{ID: "fx-echo", Label: "echo", Max: 1, Step: 0.01, Def: 0.35, PermaKey: "exe"},
		{ID: EffectsRoomID, Label: "size", Min: 0.3, Max: 6, Step: 0.1, Def: 1.8, PermaKey: "exz"},
		{ID: "fx-verb", Label: "verb", Max: 1, Step: 0.01, Def: 0.25, PermaKey: "exr"},
	},
	Switches: []ModuleSwitch{{ID: EffectsSwitch, Label: "On", LinkKey: "exo", Cell: 3}},
}

var moduleWobbulator = RackModule{
	Title: "Wobbulator", Section: secEffects, Page: "effects", Dragged: true, ID: "wobbulator-module", Doc: "wobbulator",
	Cells: []ControlDesc{
		wobbulatorCell("fvf-gain"), wobbulatorCell("fvf-offset"), wobbulatorCell("fvf-fmin"), wobbulatorCell("fvf-fmax"), wobbulatorCell("fvf-glide"),
		{ID: "fvf-wave", Label: "wave", IsSelect: true, SelectDef: "1", PermaKey: LinkFVFWave, Options: controlOptions([]string{"0", "1", "2"}, []string{"square", "pulse", "sub/2"})},
		wobbulatorCell("fvf-duty"),
		{ID: "fvf-mod", Label: "mod", IsSelect: true, SelectDef: "0", PermaKey: LinkFVFMod, Options: controlOptions([]string{"0", "1"}, []string{"ring", "AM"})},
		wobbulatorCell("fvf-mix"),
	},
	Switches: []ModuleSwitch{
		{ID: WobbulatorSwitch, Label: "On", LinkKey: LinkFVFEffect, Cell: 1},
		// How the machine is wired, so neither a link nor Reset All moves it.
		{ID: WobbulatorRoute, Label: "Rout", Kept: true, Cell: 11},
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
