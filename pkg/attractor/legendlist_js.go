//go:build js && wasm && !canvasonly

package attractor

import (
	"github.com/0magnet/chaosrack/pkg/dom"
)

// A selector whose positions are printed round it has no display to open its
// list from (ledPick). Its printed name does: the list lies unseen over that.
// The second knob of two on one shaft has its list beside the name, over the
// bare panel above the dial.

// legendListsDue is that a look for selectors without a list is on its way.
var legendListsDue bool

// legendListsSoon gives every selector built by then its list, once the rack
// is laid out: a selector does not know its cell while it is made.
func legendListsSoon() {
	if legendListsDue {
		return
	}
	legendListsDue = true
	afterTwoFrames(func() {
		legendListsDue = false
		legendLists()
	})
}

func legendLists() {
	f := rackFrame()
	if !f.Truthy() {
		return
	}
	listed := map[string]bool{}
	picks := dom.Doc.Call("querySelectorAll", ".ledpick:not(.knobtap)")
	for i := range picks.Length() {
		if s := picks.Index(i).Get("previousElementSibling").Get("ledSel"); s.Truthy() {
			listed[s.Get("id").String()] = true
		}
	}
	knobs := f.Call("querySelectorAll", ".knobsel")
	for i := range knobs.Length() {
		knob := knobs.Index(i)
		sel, cell := knob.Get("knobSel"), knob.Call("closest", ".pcell,.punit")
		if !sel.Truthy() || !cell.Truthy() || sel.Get("id").String() == "" || listed[sel.Get("id").String()] {
			continue
		}
		inner := knob.Get("classList").Call("contains", "knob-inner").Bool()
		if cell.Get("classList").Call("contains", "dmdcell").Bool() || // programmed, with a display
			inner && cell.Get("classList").Call("contains", "catcell").Bool() { // the MODEL list
			continue
		}
		wrap, name := dom.Doc.Call("createElement", "span"), dom.Doc.Call("createElement", "i")
		wrap.Set("className", "ledpickwrap legendpick")
		if inner {
			wrap.Get("classList").Call("add", "legendpick-inner")
		}
		pick := dom.Doc.Call("createElement", "select")
		pick.Set("className", "ledpick")
		wrap.Call("appendChild", name)
		wrap.Call("appendChild", pick)
		cell.Call("appendChild", wrap)
		name.Set("ledSel", sel)
		ledPickFor(name, sel)
		listed[sel.Get("id").String()] = true
	}
	ledPickWire()
}
