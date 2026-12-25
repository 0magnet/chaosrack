package attractor

import (
	"strconv"

	"github.com/0magnet/chaosrack/pkg/drumkit"
	"github.com/0magnet/chaosrack/pkg/flowdrum"
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/looper"
	"github.com/0magnet/chaosrack/pkg/rhythm"
)

// The MIDI file player, the drum pads that it and the keypad play, and the
// Looper. Each has a face of its own on the page beside its cells.

var modulePlayer = RackModule{
	Title: "Player", Section: secGen, Page: "play", Leads: true, Dragged: true, ID: "mp-module", Doc: "player",
	Cells:    []ControlDesc{{ID: "mp-rate", Label: "rate", Min: 25, Max: 400, Step: 1, Def: 100, PermaKey: "pr"}},
	Switches: []ModuleSwitch{{ID: "mp-loop", Label: "Loop", LinkKey: "lp", Kept: true}},
}

var moduleDrums = RackModule{
	Title: "Drums", Section: secGen, Page: "play", Dragged: true, ID: "drums-module", Doc: "drums",
	Cells: drumCells(),
}

// drumCells are the level, each group's TUNE and DEC, and FLOW.
func drumCells() []ControlDesc {
	out := []ControlDesc{{ID: drumkit.LevelID, Label: "lvl", Max: 100, Step: 1, Def: 80, PermaKey: "dl"}}
	for g := range drumkit.GroupCount {
		n := drumkit.GroupNames[g]
		out = append(out,
			ControlDesc{ID: drumkit.TuneID(g), Label: n, Min: drumkit.TuneMin, Max: drumkit.TuneMax, Step: drumkit.TuneStep, Signed: true, PermaKey: "dt" + n[:1], Doc: "drm-tune"},
			ControlDesc{ID: drumkit.DecayID(g), Label: n[:1] + "dec", Min: drumkit.DecMin, Max: drumkit.DecMax, Step: drumkit.DecStep, Def: 1, PermaKey: "dd" + n[:1], Doc: "drm-dec"})
	}
	return append(out, ControlDesc{ID: drumkit.FlowID, Label: "flow", Max: flowdrum.RateMax, Step: 10, PermaKey: "df"})
}

var moduleLooper = RackModule{
	Title: "Looper", Section: secGen, Page: "play", Leads: true, Dragged: true, ID: "looper-module", Doc: "looper",
	Cells: append(append([]ControlDesc{
		{ID: looper.ControlSnap, Label: "snap", IsSelect: true, SelectDef: looper.SnapOptions[0], PermaKey: "lsn",
			Options: controlOptions(looper.SnapOptions, []string{"off", "1/4", "1/8", "1/16"})},
	}, looperLevels()...), clockCells()...),
	Switches: looperMutes(),
}

func looperLevels() []ControlDesc {
	out := make([]ControlDesc, looper.LayersMost)
	for i := range out {
		n := strconv.Itoa(i + 1)
		out[i] = ControlDesc{ID: looper.ControlLevel + n, Label: "lvl " + n, Max: 100, Step: 1, Def: looper.LevelDefault, PermaKey: "ll" + n, Doc: looper.ControlLevel}
	}
	return out
}

func looperMutes() []ModuleSwitch {
	out := make([]ModuleSwitch, looper.LayersMost)
	for i := range out {
		n := strconv.Itoa(i + 1)
		out[i] = ModuleSwitch{ID: looper.ControlMute + n, Label: "mute", LinkKey: "lm" + n, Doc: looper.ControlMute}
	}
	return out
}

// clockCells are the rack's one clock and what follows it, beside the layers'
// levels: the LFO and the echo by their NOTE, and DUCK.
func clockCells() []ControlDesc {
	return []ControlDesc{
		{ID: "tm-clock", Label: "clock", IsSelect: true, SelectDef: "0", PermaKey: "mck", Options: controlOptions([]string{"0", "1"}, []string{"off", "on"})},
		{ID: "syn-lfon", Label: "lfo", IsSelect: true, SelectDef: keysynth.ClockFree, PermaKey: "yln", Options: clockNoteOptions(keysynth.LFONotes)},
		{ID: "syn-enot", Label: "echo", IsSelect: true, SelectDef: keysynth.ClockFree, PermaKey: "yen", Options: clockNoteOptions(keysynth.EchoNotes)},
		{ID: rhythm.DuckID, Label: "duck", Min: -1, Max: 1, Step: 0.01, PermaKey: "mdk", Signed: true},
		{ID: rhythm.DuckReleaseID, Label: "rel", Min: 0.05, Max: 1, Step: 0.01, Def: rhythm.DuckDefault.Release, PermaKey: "mdr"},
		{ID: rhythm.DuckFromID, Label: "from", IsSelect: true, SelectDef: rhythm.DuckDefault.From, PermaKey: "mdf", Options: controlOptions(rhythm.DuckFroms, nil)},
	}
}

// clockNoteOptions are a NOTE's positions, which mean the same for both.
func clockNoteOptions(notes []string) []ControlOption {
	out := controlOptions(notes, nil)
	for i := range out {
		out[i].Doc = "clock-note=" + notes[i]
	}
	return out
}
