package attractor

import (
	"slices"

	"github.com/0magnet/chaosrack/pkg/videochain"
)

// The Levels: how bright and how colorful the Video bay's picture is, the first of what is
// done to it (pkg/videochain).

// LevelsInvert is from the picture to its negative.
const LevelsInvert = "vfx-lev-inv"

// The module's other controls.
const (
	levelsBright   = "vfx-lev-brt"
	levelsContrast = "vfx-lev-con"
	levelsGamma    = "vfx-lev-gam"
	levelsSteps    = "vfx-lev-stp"
	levelsColor    = "vfx-lev-col"
)

var moduleLevels = RackModule{
	Title: "Levels", Section: secInside, Page: "play", InAudioRack: true, ID: "levels-module", Doc: "levels", Standard: true,
	Cells: []ControlDesc{
		{ID: LevelsInvert, Label: "invert", Max: 1, Step: 0.01, PermaKey: "xli"},
		{ID: levelsBright, Label: "bright", Min: -1, Max: 1, Step: 0.01, Signed: true, PermaKey: "xlb"},
		{ID: levelsContrast, Label: "contrast", Max: 2, Step: 0.01, Def: 1, PermaKey: "xlc"},

		{ID: levelsGamma, Label: "gamma", Min: 0.2, Max: 5, Step: 0.05, Def: 1, PermaKey: "xlg"},
		{ID: levelsSteps, Label: "steps", Min: 2, Max: videochain.StepsOff, Step: 1, Def: videochain.StepsOff, Words: []ControlOption{{Value: controlValue(videochain.StepsOff), Text: EffectOff}}, PermaKey: "xls"},
		{ID: levelsColor, Label: "color", Max: 3, Step: 0.05, Def: 1, PermaKey: "xlo"},
	},
}

// levelsRouting are its knobs that a route of the Mod matrix can turn. They have rows
// there while any of them is off its rest.
var levelsRouting = func() (out EffectRoutes) {
	for _, k := range [][2]string{
		{LevelsInvert, "lev inv"}, {levelsBright, "lev brt"}, {levelsContrast, "lev cont"},
		{levelsGamma, "lev gam"}, {levelsSteps, "lev step"}, {levelsColor, "lev col"},
	} {
		d := moduleLevels.control(k[0])
		out.Rests = append(out.Rests, d)
		out.Knobs = append(out.Knobs, modelKnob(k[0], k[1], float32(d.Def), float32(d.Min), float32(d.Max), float32(d.Step)))
	}
	return out
}()

// pictureRests reports whether r is of the picture and on by the places of its knobs.
func (r EffectRoutes) pictureRests() bool {
	return slices.ContainsFunc(r.Rests, func(d *ControlDesc) bool { return pictureControl(d.ID) != nil })
}
