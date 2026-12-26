//go:build js && wasm && !canvasonly

package attractor

// The Grid module, built from P-units: the one part every position of a
// model bank is (rackbank_js.go), so the Grid reads and turns as bay 1 does —
// the legend display, the setting's display (a click on it lists them all),
// the LED ring, the step and reset, and the three buttons.
//
// The controls under them are the Grid's own, by the ids they always had, so
// the permalink, MIDI and the sweep code drive them as before. The sweep and
// focus dials are rebuilt with the model and the grid; each mounts its knob in
// its P-unit's .knobhold (selectorReadout).

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
)

// buildGridBank makes the Grid's cells P-units. Called once the fixed knobs
// are made (FROM and TO are knobifyFixed's) and before the dials are filled.
func buildGridBank() {
	buildPUnitModule("grid-bank")
	// The one dial nothing rebuilds: mounted here, as the others are by
	// their own builds.
	if sel, h := dom.Doc.Call("getElementById", "view-n"), dom.Doc.Call("getElementById", "view-n-stack"); sel.Truthy() && h.Truthy() {
		selectorReadout(h, sel, viewCountRing)
	}
	// Its four selectors are controls of the rack, as its knobs and switches
	// are: so ctl, a terminal panel and a native rack reach them, and each has
	// its reset. Their options are the DOM's, read as the registry is (sweep and
	// focus are refilled with the model and the grid); their wiring and their
	// places in a link are their own.
	for _, c := range [...][2]string{{"view-n", "grid"}, {"sweep-p", "sweep"}, {"sweep2-p", "down"}, {"grid-focus", "focus"}} {
		adoptDescControl(ControlDesc{ID: c[0], Label: c[1], IsSelect: true, SelectDef: "0", ResetID: "rst-" + c[0]})
	}
}

// buildPUnitModule makes every cell of the P-unit grid with id id, written
// in the markup as a label and its control, a P-unit: a number gets the step
// readout and its knob, then each is finished as a bank's position is.
func buildPUnitModule(id string) {
	grid := dom.Doc.Call("getElementById", id)
	if !grid.Truthy() {
		return
	}
	cs := grid.Call("querySelectorAll", ":scope>.punit")
	for i := range cs.Length() {
		c := cs.Index(i)
		withStepField(c)
		bankPosition(c)
	}
	// Their buttons: wired, and lit and labeled from their programs.
	wireTrios()
	syncTriosIn(grid, ".trio")
}

// withStepField gives a markup cell with a numeric control its step readout
// and knob, if it has none: what buildParamUnit gives a parameter's.
func withStepField(c js.Value) {
	sl := c.Call("querySelector", "input[type=range][id]")
	if !sl.Truthy() || c.Call("querySelector", ".u-step").Truthy() || c.Call("querySelector", "select").Truthy() {
		return
	}
	label := ""
	if l := c.Call("querySelector", ".u-lbl, .plabel"); l.Truthy() {
		label = l.Get("textContent").String()
	}
	c.Call("appendChild", buildStepField(sl, label, specOf(sl).stepText()))
}

// stepSelect moves the select id by d positions, or to position 0 when d is
// zero, as its knob would: through its change event.
func stepSelect(id string, d int) {
	sel := dom.Doc.Call("getElementById", id)
	if !sel.Truthy() {
		return
	}
	n := sel.Get("options").Get("length").Int()
	i := 0
	if d != 0 {
		i = clampIndex(sel.Get("selectedIndex").Int()+d, n)
	}
	if i == sel.Get("selectedIndex").Int() {
		return
	}
	sel.Set("selectedIndex", i)
	dom.Fire(sel, "change")
}

// selectAt is the position select id is at.
func selectAt(id string) int {
	if sel := dom.Doc.Call("getElementById", id); sel.Truthy() {
		return sel.Get("selectedIndex").Int()
	}
	return -1
}

// selectorTrio is the three buttons of a selector: + the next position, 0 the
// first, − the one before, lit on 0 when it is there. key is their entries' in the
// manual.
func selectorTrio(id, key string) trioProgram {
	return trioProgram{
		help: []string{doc(key + "=0"), doc(key + "=1"), doc(key + "=2")},
		sets: selectStepSets(id),
		press: func(i int) {
			stepSelect(id, []int{1, 0, -1}[i])
		},
		lit: func() int {
			if selectAt(id) == 0 {
				return 1
			}
			return -1
		},
		drive: []string{id},
	}
}

// selectStepSets is what the + 0 − buttons of selector id set.
func selectStepSets(id string) [][]string {
	return [][]string{{id + "=" + SelectNext}, {id + "=" + SelectHome}, {id + "=" + SelectPrevious}}
}

func init() {
	// GRID: T tiles the cells side by side, O overlays them, one over
	// another on the whole screen, one at a time; L shows each cell's
	// values in its corner, a switch of its own.
	trioPrograms["view-n"] = trioProgram{
		keys:     []string{"T", "O", "L"},
		switches: []string{"", "grid-ovl", "grid-lbl"},
		help:     []string{doc("trio.view-n=0"), doc("trio.view-n=1"), doc("trio.view-n=2")},
		press: func(i int) {
			if i < 2 {
				setSwitch("grid-ovl", i == 1)
				return
			}
			setSwitch("grid-lbl", !checkedOn("grid-lbl"))
		},
		lits: func() []bool {
			ovl := checkedOn("grid-ovl")
			return []bool{!ovl, ovl, checkedOn("grid-lbl")}
		},
		drive: []string{"grid-ovl", "grid-lbl"},
	}
	// FROM: B puts back what the last press on a cell changed; G spaces a
	// parameter's values in equal ratios; R puts the labels in a take of the
	// native rack and a render.
	trioPrograms["sweep-lo"] = trioProgram{
		keys:     []string{"B", "G", "R"},
		switches: []string{"grid-back", "grid-log", "grid-lbl-rec"},
		help:     []string{doc("trio.sweep-lo=0"), doc("trio.sweep-lo=1"), doc("trio.sweep-lo=2")},
		press: func(i int) {
			if i == 0 {
				setSwitch("grid-back", true)
				return
			}
			id := []string{"", "grid-log", "grid-lbl-rec"}[i]
			setSwitch(id, !checkedOn(id))
		},
		lits:  func() []bool { return []bool{false, checkedOn("grid-log"), checkedOn("grid-lbl-rec")} },
		drive: []string{"grid-log", "grid-lbl-rec"},
	}
	// TO: the drift. + carries the sheet on through its span, − back, 0
	// stops it where FROM and TO put it.
	trioPrograms["sweep-hi"] = trioProgram{
		sets: [][]string{{"sweep-drift=0.05"}, {"sweep-drift=0"}, {"sweep-drift=-0.05"}},
		help: []string{doc("trio.sweep-hi=0"), doc("trio.sweep-hi=1"), doc("trio.sweep-hi=2")},
		lit: func() int {
			switch d := paramSliderValue("sweep-drift"); {
			case d > 0:
				return 0
			case d < 0:
				return 2
			}
			return 1
		},
		drive: []string{"sweep-drift"},
	}
	trioPrograms["sweep-p"] = selectorTrio("sweep-p", "trio.sweep-p")
	trioPrograms["sweep2-p"] = selectorTrio("sweep2-p", "trio.sweep-p")
	// FOCUS: + and − take the knobs to the next cell or the one before; C
	// clears what was set by hand in the one in focus, and is lit while there
	// is something to clear.
	trioPrograms["grid-focus"] = trioProgram{
		keys:     []string{"+", "C", "−"},
		switches: []string{"", "cell-clear", ""},
		help:     []string{doc("trio.grid-focus=0"), doc("trio.grid-focus=1"), doc("trio.grid-focus=2")},
		press: func(i int) {
			if i == 1 {
				setSwitch("cell-clear", true)
				return
			}
			stepSelect("grid-focus", []int{1, 0, -1}[i])
		},
		lits: func() []bool {
			c := &grid.hand.cells
			return []bool{false, c.Clearable(c.Cell(), run.selectedMode), false}
		},
		drive: []string{"grid-focus"},
	}
}
