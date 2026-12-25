//go:build js && wasm && !canvasonly

package attractor

import (
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
)

// The on-screen keyboard is up while a text field has the focus, and a press
// elsewhere takes the focus as its default action. The terminal's placements
// and the piano keys cancel that action, so a finger left the field focused
// and the keyboard up. Here a finger elsewhere, and Enter, let the field go.

// touchFocusMost is how long after a finger a focus is still its doing.
const touchFocusMost = 1000.0

// touchKeyboardMin is how much of the page's height an on-screen keyboard
// covers at the least.
const touchKeyboardMin = 120.0

// touchLeavesText is whether a finger on el leaves the text element active.
func touchLeavesText(active, el js.Value) bool {
	if !active.Truthy() || !el.Truthy() || active.Call("contains", el).Bool() {
		return false
	}
	if pressTakesText(active) {
		return !pressTakesText(el) // the next field takes the focus itself
	}
	if !active.Get("classList").Truthy() || !active.Get("classList").Call("contains", "xterm-helper-textarea").Bool() {
		return false
	}
	// A terminal keeps the keyboard of a finger on it or on its row of keys,
	// and a real keyboard always.
	return touchKeyboardUp() && !touchClosest(el, ".websh-keybar").Truthy() &&
		(!touchClosest(el, ".xterm").Truthy() || touchClosest(el, ".rack-window,[data-websh-page]").Truthy())
}

// touchKeyboardUp is whether an on-screen keyboard covers part of the page.
func touchKeyboardUp() bool {
	vv := js.Global().Get("visualViewport")
	if !vv.Truthy() {
		return false
	}
	page := dom.Doc.Get("documentElement").Get("clientHeight").Float()
	return page-vv.Get("height").Float()*vv.Get("scale").Float() > touchKeyboardMin
}

// wireTouchKeyboard has fingers put the on-screen keyboard away. Called once
// from Run.
func wireTouchKeyboard() {
	now := func() float64 { return js.Global().Get("performance").Call("now").Float() }
	touchedAt, focused := -touchFocusMost, false
	listen := func(name string, fn func(e js.Value)) {
		dom.Doc.Call("addEventListener", name, js.FuncOf(func(_ js.Value, a []js.Value) any {
			fn(a[0])
			return nil
		}), map[string]any{"capture": true, "passive": true})
	}
	listen("touchstart", func(e js.Value) {
		touchedAt = now()
		if active := dom.Doc.Get("activeElement"); touchLeavesText(active, e.Get("target")) {
			active.Call("blur")
		}
	})
	listen("touchend", func(js.Value) { touchedAt = now() })
	listen("focusin", func(js.Value) { focused = now()-touchedAt < touchFocusMost })
	listen("keydown", func(e js.Value) {
		el := e.Get("target")
		if !focused || e.Get("key").String() != "Enter" || e.Get("isComposing").Truthy() ||
			!pressTakesText(el) || !strings.EqualFold(el.Get("tagName").String(), "input") {
			return
		}
		// Once the field's own handlers have had the key.
		js.Global().Call("setTimeout", el.Get("blur").Call("bind", el), 0)
	})
}
