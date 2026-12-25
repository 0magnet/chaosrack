package attractor

import (
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/wander"
)

// moduleWander is Wander (pkg/wander): a chaotic flow as three slow voltages,
// and where on the Keys' notes each of them goes.
var moduleWander = RackModule{
	Title: "Wander", Section: secGen, Page: "mix-and-modulate", Leads: true, Dragged: true, ID: "wander-module", Doc: "wander",
	Cells: append([]ControlDesc{
		{ID: wander.ControlFlow, Label: "flow", IsSelect: true, SelectDef: wander.Flows[0].Key, PermaKey: "wnf", Options: wanderFlowOptions()},
		{ID: wander.ControlRate, Label: "rate", Min: wander.RateKnobLeast, Max: wander.RateKnobMost, Step: 1, Def: wander.RateKnobDefault, PermaKey: "wnr",
			SliderToVal: wander.RateOfKnob, ValToSlider: wander.RateKnobOf, LEDMax: wander.RateShownMost, LEDStep: 1, LEDFloat: true},
		{ID: wander.ControlLoop, Label: "loop", IsSelect: true, SelectDef: "0", PermaKey: "wnl", Options: wanderLoopOptions()},
	}, wanderRoutes()...),
	Screen:   ModuleScreen{ID: wander.Screen, After: 3},
	Switches: []ModuleSwitch{{ID: wander.ControlFreeze, Label: "freeze", LinkKey: "wnz"}},
	Presses:  []ModulePress{{ID: wander.ControlRestart, Label: "restart"}},
}

func wanderFlowOptions() []ControlOption {
	out := make([]ControlOption, len(wander.Flows))
	for i := range wander.Flows {
		out[i] = ControlOption{Value: wander.Flows[i].Key, Text: wander.Flows[i].Label}
	}
	return out
}

func wanderLoopOptions() []ControlOption {
	out := []ControlOption{{Value: "0", Text: "free"}}
	for n := 1; n <= wander.Loops; n++ {
		v := strconv.Itoa(n)
		out = append(out, ControlOption{Value: v, Text: v, Doc: wander.ControlLoop + "=n", DocWords: []string{"n", v}})
	}
	return out
}

// wanderRoutes are the three voltages' routes to the notes: where each goes, and
// then how far.
func wanderRoutes() []ControlDesc {
	out := make([]ControlDesc, 2*len(keysynth.SwayControls))
	for i, c := range keysynth.SwayControls {
		axis := string(rune('x' + i))
		words := []string{"axis", strings.ToUpper(axis)}
		out[i] = ControlDesc{ID: c.Dest, Label: axis + " dest", IsSelect: true, SelectDef: keysynth.SwayDefaults[i].Dest, PermaKey: "y" + axis + "t",
			Options: controlOptions(keysynth.LFODests, keysynth.LFODestLabels), Doc: "syn-wdest", DocWords: words}
		out[i+len(keysynth.SwayControls)] = ControlDesc{ID: c.Depth, Label: axis + " dpth", Min: -1, Max: 1, Step: 0.01, PermaKey: "y" + axis + "d", Signed: true,
			Doc: "syn-wdpth", DocWords: words}
	}
	return out
}
