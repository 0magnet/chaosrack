//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
)

// The rack's standard cell: an encoder with its center trim in a ring of LEDs,
// a character display down the left for its name, a readout with a reset over it,
// a fine trim knob with its own readout and reset under it, and three buttons.
// Every one has every part, hooked up or not.

// standardCell makes c a standard cell out of what it was built with: a label
// and a range, a selector or a switch, its knob where it has one already. A part
// that is not there is added, dark and turning nothing. The cell's name display
// holds legendChars characters.
func standardCell(c js.Value, legendChars int) {
	if c.Get("classList").Call("contains", "pu").Bool() {
		return // one already
	}
	uniformBankCell(c)
	if !c.Call("querySelector", ".u-step").Truthy() {
		bankStepNone(c)
	}
	programLegends(c, legendChars)
	if top := c.Call("querySelector", ".punit-top"); !top.Call("querySelector", ".dmdval").Truthy() {
		readout := dotDisplayN("", false, bankValChars)
		readout.Get("classList").Call("add", "dmdval")
		top.Call("appendChild", readout)
	}
	if !c.Call("querySelector", ".rst:not(.steprst)").Truthy() {
		c.Call("appendChild", resetNone())
	}
	if !c.Call("querySelector", ".trio").Truthy() {
		c.Call("appendChild", trioColumn(trioKeys[:]))
	}
	makeTurning(c)
	c.Get("classList").Call("add", "pu")
}

// resetNone is a reset button with nothing to reset.
func resetNone() js.Value {
	rst := dom.Doc.Call("createElement", "button")
	rst.Set("className", "rst")
	rst.Set("disabled", true)
	rst.Set("title", doc("bank-rst-none"))
	rst.Set("textContent", "↺")
	return rst
}

// resetButton gives cell c a reset of its control, whose name is label. home
// turns the control back.
func resetButton(c, control js.Value, label string, home func()) {
	rst := dom.Doc.Call("createElement", "button")
	rst.Set("className", "rst")
	rst.Set("id", "rst-"+control.Get("id").String())
	rst.Set("title", docf("reset", "label", label))
	rst.Set("textContent", "↺")
	resetsNote(rst, control.Get("id").String())
	dom.On(rst, "click", func(js.Value, []js.Value) any {
		home()
		return nil
	})
	c.Call("appendChild", rst)
}

// trioNone is the program of buttons with nothing to do that is the same for
// every model.
var trioNone = trioProgram{lit: func() int { return -1 }}
