//go:build js && wasm && !canvasonly

package attractor

// The Display module, built from P-units (buildPUnitModule): LINE, POINTS
// and TRAIL, how the trace is drawn, and on LINE's buttons what is drawn
// over it. The switches that were columns of their own beside them are
// these P-units' buttons now. Each is still the checkbox it was, hidden in
// the module, so the permalink, Reset All and the code that reads it are
// unchanged; the buttons set it, and light from it.

func init() {
	// POINTS: + draws every vertex as a dot; 0 is the solid line, no dots
	// and no breaks. The knob between breaks the line into that many points.
	// The third button is the model's: S on a flow is the swarm
	// (swarm_js.go), TRAIL's count of particles carried through it at once;
	// D on a map is the density view (density_js.go), how often the orbit
	// lands where. syncCloudButton relabels it on a model change.
	trioPrograms["dash-duty"] = trioProgram{
		keys:     []string{"+", "0", "S"},
		switches: []string{"use-points", "", "swarm-sw"},
		help:     []string{doc("trio.dash-duty=0"), doc("trio.dash-duty=1"), doc("trio.dash-duty=2")},
		press: func(i int) {
			switch i {
			case 0:
				setSwitch("use-points", true)
			case 1:
				setSwitch("use-points", false)
				setParamSlider("dash-duty", 0)
			case 2:
				sw := cloudSwitch(run.selectedMode)
				setSwitch(sw, !checkedOn(sw))
			}
		},
		lits: func() []bool {
			points := checkedOn("use-points")
			return []bool{points, !points && paramSliderValue("dash-duty") == 0, checkedOn(cloudSwitch(run.selectedMode))}
		},
		drive: []string{"use-points", "dash-duty", "swarm-sw", "density-sw"},
	}
	// TRAIL: how the trail is kept. + persists it, never clearing; 0 is the
	// scan, the whole trail drawn again each frame; − is the ring, only the
	// advancing head integrated and the trail its history. One at a time.
	trioPrograms["trail-slider"] = trioProgram{
		switches: []string{"persist-trail", "", "ring-sw"},
		help:     []string{doc("trio.trail-slider=0"), doc("trio.trail-slider=1"), doc("trio.trail-slider=2")},
		press: func(i int) {
			setSwitch("persist-trail", i == 0)
			setSwitch("ring-sw", i == 2)
		},
		lit: func() int {
			switch {
			case checkedOn("persist-trail"):
				return 0
			case checkedOn("ring-sw"):
				return 2
			}
			return 1
		},
		drive: []string{"persist-trail", "ring-sw"},
	}
	// PERSIST: the knob is how many seconds a kept line lasts. M keeps the
	// lines in the model's coordinates (TRAIL's + keeps the screen; one or
	// the other); S is the sweep, the rotation turning the model inside
	// what is kept while a drag turns the view of it; E exports what is
	// kept as an STL and an OBJ (modelpersist_js.go).
	trioPrograms["persist-fade"] = trioProgram{
		keys:     []string{"M", "S", "E"},
		switches: []string{"persist-model", "persist-sweep", "persist-export"},
		help:     []string{doc("trio.persist-fade=0"), doc("trio.persist-fade=1"), doc("trio.persist-fade=2")},
		press: func(i int) {
			switch i {
			case 0:
				setSwitch("persist-model", !checkedOn("persist-model"))
			case 1:
				setSwitch("persist-sweep", !checkedOn("persist-sweep"))
			case 2:
				setSwitch("persist-export", true)
			}
		},
		lits:  func() []bool { return []bool{checkedOn("persist-model"), checkedOn("persist-sweep"), false} },
		drive: []string{"persist-model", "persist-sweep"},
	}
	// LINE: what is drawn over the trace, each a switch of its own: S the
	// Poincaré section, G the graticule behind a scope trace, Z the beam at
	// rest while there is no signal (a scope's Z axis blanks it).
	over := []string{"sect-sw", "scope-grat", "beam-rest"}
	trioPrograms["line-width"] = trioProgram{
		keys:     []string{"S", "G", "Z"},
		switches: over,
		help:     []string{doc("trio.line-width=0"), doc("trio.line-width=1"), doc("trio.line-width=2")},
		press: func(i int) {
			if i < len(over) {
				setSwitch(over[i], !checkedOn(over[i]))
			}
		},
		lits:  func() []bool { return []bool{checkedOn(over[0]), checkedOn(over[1]), checkedOn(over[2])} },
		drive: over,
	}
}

// Layers · Colors (buildPUnitModule "layers-bank"): BEHIND, SKIN, SRC, MAP,
// PERIOD and SHIFT are P-units beside the four color knobs, and the
// switches that were a column of their own are their buttons. Each is a
// switch of its own, lit independently.
func init() {
	toggle := func(id string) { setSwitch(id, !checkedOn(id)) }
	// BEHIND: F fills the screen with a spectrogram or FVF backdrop, face
	// on; B points the Colors module at the backdrop's colors instead of the
	// model's. Both are about what is behind, so they are its buttons.
	trioPrograms["bg-visual"] = trioProgram{
		keys:     []string{"F", "B", ""},
		switches: []string{"spect-fill", "edit-back"},
		help:     []string{doc("trio.bg-visual=0"), doc("trio.bg-visual=1")},
		press: func(i int) {
			switch i {
			case 0:
				toggle("spect-fill")
			case 1:
				toggle("edit-back")
			}
		},
		lits:  func() []bool { return []bool{checkedOn("spect-fill"), checkedOn("edit-back"), false} },
		drive: []string{"spect-fill", "edit-back"},
	}
	// MAP: I reverses the palette; K shows the color key, which says what the
	// colors mean (colorkey.go).
	trioPrograms["gradient-colors"] = trioProgram{
		keys:     []string{"I", "K", ""},
		switches: []string{"gradient-reverse", "color-key-sw"},
		help:     []string{doc("trio.gradient-colors=0"), doc("trio.gradient-colors=1")},
		press: func(i int) {
			if i == 1 {
				toggle("color-key-sw")
				return
			}
			toggle("gradient-reverse")
		},
		lits:  func() []bool { return []bool{checkedOn("gradient-reverse"), checkedOn("color-key-sw"), false} },
		drive: []string{"gradient-reverse", "color-key-sw"},
	}
	// SRC: H holds the color range where it is instead of refitting it to
	// the source as it changes.
	trioPrograms["gradient-source"] = trioProgram{
		keys:     []string{"H", "", ""},
		switches: []string{"color-lock-sw"},
		help:     []string{doc("trio.gradient-source=0")},
		press:    func(int) { toggle("color-lock-sw") },
		lits:     func() []bool { return []bool{checkedOn("color-lock-sw"), false, false} },
		drive:    []string{"color-lock-sw", "color-lock"},
	}
}

// settingNames are what a P-unit's setting display says for each position,
// by selector id, where an option's own name is longer than a display holds
// (bankValChars). The list (ledPick) still has the full names. Not
// paramRingLabels: those are printed round a dial, and held to its limits.
var settingNames = map[string][]string{
	"bg-visual":       {"off", "spectro", "xy scope", "terminal", "anim", "desk", "shader", "camera", "water"},
	"skin-visual":     {"off", "spectro", "terminal", "anim", "desk", "shader", "camera"},
	"gradient-colors": {"2-color", "3-color", "hue", "heat", "blue", "gray", "turbo", "viridis", "magma", "diverge"},
}
