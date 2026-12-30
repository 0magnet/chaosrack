//go:build js && wasm && !canvasonly

package attractor

import (
	"slices"
	"strconv"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/controlhand"
	"github.com/0magnet/chaosrack/pkg/dom"
)

// What every knob of the page takes alike: the left button, or a finger, turns
// it, Ctrl and a click put its default back, Shift turns it a tenth as far, and
// a wheel or a touchpad steps it a notch at a time (controlhand.WheelRoll). The
// window's knobs do the same (pkg/rackcanvas).

// knobTakes reports whether press e turns the knob of control el. Any button but
// the left is the browser's, and Ctrl puts the default back by home.
func knobTakes(e js.Value, home func()) bool {
	if e.Get("button").Int() != 0 {
		return false
	}
	if !e.Get("ctrlKey").Truthy() {
		return true
	}
	e.Call("preventDefault")
	e.Call("stopPropagation")
	home()
	return false
}

// controlHome puts the control of slider or select el back to its default.
func controlHome(el js.Value) {
	if !el.Truthy() {
		return
	}
	for _, cs := range [][]*Control{builtControls, paramControls, catParamControls, insides.own.ctls} {
		if i := slices.IndexFunc(cs, func(c *Control) bool { return c.slider.Equal(el) || c.sel.Equal(el) }); i >= 0 {
			cs[i].resetToDefault()
			return
		}
	}
	id := el.Get("id").String()
	// One knob of a pair, as a color's level: their ↺ puts back both.
	if i := slices.IndexFunc(controlRegistry, func(c ControlInfo) bool { return c.ID == id && c.Max > c.Min }); id != "" && i >= 0 {
		if !grid.cellRelease(id) {
			el.Set("value", strconv.FormatFloat(controlRegistry[i].Def, 'g', -1, 64))
			dom.Fire(el, "input")
		}
		return
	}
	if id != "" && resetPress(id) {
		return
	}
	// The list a setting's knob turns through has no name: its slider has.
	if cell := el.Call("closest", ".punit,.dmdcell"); cell.Truthy() {
		if rst := cell.Call("querySelector", ".rst:not(.steprst)"); rst.Truthy() {
			rst.Call("click")
		}
	}
}

// resetPress presses the ↺ that resets control id, and reports whether it has one.
func resetPress(id string) bool {
	rst := dom.Doc.Call("querySelector", `.rst[data-resets~="`+id+`"]`)
	if rst.Truthy() {
		rst.Call("click")
	}
	return rst.Truthy()
}

// shiftShare is the share of a hand's turn a knob makes with e's Shift.
func shiftShare(e js.Value) float64 {
	if e.Get("shiftKey").Truthy() {
		return controlhand.FineRatio
	}
	return 1
}

var knobRoll controlhand.WheelRoll

// wheelNotch is what wheel event e steps a control by: 1 up, -1 down, or 0.
func wheelNotch(e js.Value) int {
	down, click := wheelEvent(e).Moved()
	return knobRoll.Notches(down, e.Get("timeStamp").Float(), click)
}

// wheelEvent is what wheel event e says.
func wheelEvent(e js.Value) controlhand.WheelEvent {
	number := func(key string) float64 {
		if v := e.Get(key); v.Type() == js.TypeNumber {
			return v.Float()
		}
		return 0
	}
	return controlhand.WheelEvent{
		DeltaX: number("deltaX"), DeltaY: number("deltaY"), Unit: int(number("deltaMode")),
		TurnX: number("wheelDeltaX"), TurnY: number("wheelDeltaY"), Shift: e.Get("shiftKey").Truthy(),
	}
}
