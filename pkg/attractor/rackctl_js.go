//go:build js && wasm && !canvasonly

package attractor

import (
	"encoding/json"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/frametrace"
	"github.com/0magnet/chaosrack/pkg/memreport"
)

// The rack, drivable from outside it.
//
// Every control in the panel is a hidden <input> with an id and a change
// listener — that is what adoptDescControl builds — so "turn this knob" has
// always been one assignment and one dispatched event away. What was missing
// was the LIST: nothing outside the wasm could say which controls exist, what
// they are called, or what range they run over, so anything driving the rack
// had to know the ids in advance and hope.
//
// ControlRegistry is that list, recorded as the panel is wired. Handing it out
// here turns the rack into something a terminal can drive: list the surface,
// read a value, set a value. It is a remote control and not a headless rack —
// the instrument is still wasm in a page, and this is the cable to it — but it
// is the difference between "write a bespoke probe, build it, dial CDP, eval
// some JS, parse the result" and "ask".
//
// The same list is what a second front end would render. A tcell panel and
// this cable are the same question asked twice, which is why the registry
// lives in untagged Go and only this shim is tagged.

// exposeRackControl installs window.rackctl. Called once from Run.
func exposeRackControl() {
	o := js.Global().Get("Object").New()

	// list() → every control, as JSON. Plain data, so the caller does not
	// need a Go type to read it.
	o.Set("list", dom.FuncOf(func(js.Value, []js.Value) any {
		scenePanel.settle()
		b, err := json.Marshal(rackControls())
		if err != nil {
			return "[]"
		}
		return string(b)
	}))

	// get(id) → the control's current value as a string, or null if the rack
	// has no such control. The element is the source of truth: a descriptor
	// says what a control CAN be, the input says what it is.
	o.Set("get", dom.FuncOf(func(_ js.Value, a []js.Value) any {
		scenePanel.settle()
		if len(a) == 0 {
			return nil
		}
		if v, ok := viewControlValue(a[0].String()); ok {
			return v
		}
		el := dom.Doc.Call("getElementById", a[0].String())
		if !el.Truthy() {
			return nil
		}
		return controlValueOf(el)
	}))

	// set(id, v) → drives the control the way a hand would: write the value
	// and dispatch the events the panel listens for. Both, because a range
	// input reports dragging as "input" and settling as "change", and
	// different controls were wired to different ones. A value the control
	// cannot take is not written, and the answer is why (a string) rather
	// than true.
	o.Set("set", dom.FuncOf(func(_ js.Value, a []js.Value) any {
		if len(a) < 2 {
			return false
		}
		switch p := rackSetControl(a[0].String(), a[1].String()); p {
		case "":
			return true
		case rackNoControl:
			return false
		default:
			return p
		}
	}))

	// manual(n) → bay n's page of the manual and the model on show, as JSON:
	// what a terminal panel's Info pane shows (racktui.ManualPage).
	o.Set("manual", dom.FuncOf(func(_ js.Value, a []js.Value) any {
		if len(a) == 0 {
			return "{}"
		}
		pg, err := inPageRack{}.Manual(a[0].Int())
		if err != nil {
			return "{}"
		}
		b, err := json.Marshal(pg)
		if err != nil {
			return "{}"
		}
		return string(b)
	}))

	// mem() → the page's memory, as JSON: what `chaosrack mem` prints
	// (memreport.Report).
	o.Set("mem", dom.FuncOf(func(js.Value, []js.Value) any { return memreport.JSON() }))

	// view() → what the camera is fitted to: what `uitool viewhold` watches.
	o.Set("view", dom.FuncOf(func(js.Value, []js.Value) any { return framing.report() }))

	js.Global().Set("rackctl", o)
	startRackLink()
}

// rackNoControl is rackSetControl's answer for an id the rack has no control by.
const rackNoControl = "no such control"

// rackSetControl drives control id to v the way a hand would: it writes the
// value and dispatches the events the panel listens for. The answer is ""
// when it did, rackNoControl, or why v could not be written.
func rackSetControl(id, v string) string {
	if handled, p := viewControlSet(id, v); handled {
		return p
	}
	if now, on := ModelNow(v); on != "" && id == "mode-select" {
		if p := rackSetControl(id, now); p != "" {
			return p
		}
		return rackSetControl(on, "1")
	}
	if id == controlspec.ModelOnID {
		setModelShown(v != "0")
		syncCategoryRotaries()
		return ""
	}
	if id == GridCellsControl {
		return grid.cellsNamed(v)
	}
	if gridOldControl(id, v) {
		return ""
	}
	el := dom.Doc.Call("getElementById", id)
	if !el.Truthy() {
		return rackNoControl
	}
	v = SettleText(id, v)
	if p := controlValueProblem(el, v); p != "" {
		return p
	}
	effects.panel.Asked(id)
	if controlHolds(el, v) {
		return ""
	}
	if id != "mode-select" && frameProbe.On() {
		defer frameProbeTimed(perfNowMS(), frametrace.KindControl, id)
	}
	setControlValue(el, v)
	dispatchControlEvents(el)
	noteColorChoice(id)
	return ""
}
