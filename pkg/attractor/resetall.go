package attractor

// What Reset All puts back, for the page and a native rack.

// ResetSwitch is a switch of the panel, and where Reset All puts it.
type ResetSwitch struct {
	ID string
	On bool
}

// resetSwitches are the switches no module's table has.
var resetSwitches = []ResetSwitch{
	{"spect-fill", false},
	{"handles-on", false}, {"desk-pass", false}, {"desk-contain", false}, {"lissajou-keys", false},
	{"jam-sw", false}, {"radio-loop", false}, {"radio-shuffle", false},
	{"ring-sw", false}, {"grid-ovl", false}, {"sect-sw", false}, {"phys-sw", false},
	{"grid-lbl", true}, {"grid-log", false}, {"grid-lbl-rec", false}, {"grid-back", false},
	{"persist-model", false}, {"persist-sweep", false},
	{"use-points", false}, {"swarm-sw", false}, {"density-sw", false}, {"persist-trail", false}, {"gradient-reverse", false},
	{"color-key-sw", false}, {"back-negative-sw", false},
	{"water-touch", true},
	{"cell-clear", false}, {MutateSheetID, false},
	{"beam-rest", false}, {"scope-grat", true}, // the graticule is what makes the trace measurable
	// Its dashed outline stays over the picture until the switch is back.
	{"rec-region-sw", false},
}

// ResetSwitches are the switches Reset All puts back, and where. The dock, the size of
// the panel and Fullscreen stay as they are.
func ResetSwitches() []ResetSwitch {
	out := resetSwitches[:len(resetSwitches):len(resetSwitches)]
	for _, s := range moduleSwitches() {
		if !s.Kept && !EffectName(s.ID) { // a name follows its knob
			out = append(out, ResetSwitch{s.ID, s.FirstOn})
		}
	}
	return out
}

// ResetAllKeeps reports whether Reset All leaves knob or selector id as it is.
func ResetAllKeeps(id string) bool {
	switch id {
	case "video-pos", "radio-pos", CustomKindID:
		return true
	}
	d := ModuleControl(id)
	return d != nil && d.SkipResetAll
}
