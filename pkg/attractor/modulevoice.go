package attractor

import "github.com/0magnet/chaosrack/pkg/keysynth"

// moduleVoice is the Voice module, beside Wander: how the Synth bay's notes
// answer the hand, and what is done to them after the bay has made them.
var moduleVoice = RackModule{
	Title: "Voice", Section: secGen, Page: "mix-and-modulate", Dragged: true, ID: "voice-module", Doc: "voice",
	Cells: []ControlDesc{
		{ID: "syn-glid", Label: "glid", Max: 2, Step: 0.01, PermaKey: "ygl"},
		{ID: "syn-bend", Label: "bend", Min: -12, Max: 12, Step: 0.01, PermaKey: "ybn", Signed: true},
		{ID: "syn-tch", Label: "tch", Max: 1, Step: 0.01, PermaKey: "ytc"},
		{ID: "syn-att", Label: "aftr", IsSelect: true, SelectDef: keysynth.PressVibrato, PermaKey: "yat", Options: controlOptions(keysynth.PressDests, keysynth.PressDestLabels)},
		{ID: "syn-atd", Label: "a dpth", Min: -1, Max: 1, Step: 0.01, PermaKey: "yad", Signed: true},
		{ID: "syn-sync", Label: "sync", Max: 36, Step: 0.01, PermaKey: "ysy"},
		{ID: "syn-driv", Label: "drive", Max: 1, Step: 0.01, PermaKey: "ydr"},
		{ID: "syn-fold", Label: "fold", Max: 1, Step: 0.01, PermaKey: "yfo"},
		{ID: "syn-ring", Label: "ring", Max: 1, Step: 0.01, PermaKey: "yrg"},
		{ID: "syn-vowl", Label: "vowl", Max: 1, Step: 0.01, PermaKey: "yvw"},
		{ID: "syn-mout", Label: "mouth", Max: 1, Step: 0.01, PermaKey: "ymo"},
		{ID: "syn-feed", Label: "feed", Max: 1, Step: 0.01, Def: keysynth.FeedDefault, PermaKey: "yfd"},
	},
	Screen:   ModuleScreen{ID: VoiceCurveScreen, After: 9, Class: "voice-body"},
	Switches: []ModuleSwitch{{ID: keysynth.FeedSwitch, Label: "feedback", LinkKey: "yfs"}},
}
