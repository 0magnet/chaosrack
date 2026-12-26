//go:build js && wasm && !canvasonly

package attractor

import (
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
)

var (
	pongKnobGuard bool                    // set while the game writes the pots back
	pongPots      = map[string]js.Value{} // the paddle pots, once found
)

// pongPot is one of Pong's paddle pots: the bank knob pong-pad-l or -r. Looked
// up the first time it is needed, because the bank builds it after this is
// wired, and kept: the game writes it twenty times a second.
func pongPot(side string) js.Value {
	if p := pongPots[side]; p.Truthy() {
		return p
	}
	p := dom.Doc.Call("getElementById", "pong-pad-"+side)
	pongPots[side] = p
	return p
}

// buildDemoModules wires the demo models' own parts (the holder in
// panelhtml_js.go, placed by modelparts_js.go): Pong's Restart and paddle
// pots, the Banner's text, the Launcher's Drop. Called once from Run.
func buildDemoModules() {
	if b := dom.Doc.Call("getElementById", "pong-restart"); b.Truthy() {
		dom.On(b, "click", func(this js.Value, a []js.Value) any {
			pong.Restart()
			pong.syncScoreboard()
			return nil
		})
	}
	// Paddle pots: turning one seizes that paddle (same human window as the
	// keys/touch); while the machine or keys drive the paddle, the pot spins
	// to track it — pong.syncScoreboard writes it back with the guard up.
	// On the document, since the pots are bank knobs built after this, and
	// filtered by id in JavaScript so no other knob's input crosses for it.
	pads := js.Global().Get("Set").New([]any{"pong-pad-l", "pong-pad-r"})
	fastDOM().Call("eventsForIDs", dom.Doc, "input", true, pads, dom.FuncOf(func(this js.Value, a []js.Value) any {
		if pongKnobGuard || len(a) == 0 {
			return nil
		}
		t := a[0]
		switch t.Get("id").String() {
		case "pong-pad-l":
			pong.Seize(true, fgFloat(t))
		case "pong-pad-r":
			pong.Seize(false, fgFloat(t))
		}
		return nil
	}))
	if in := dom.Doc.Call("getElementById", "stext-in"); in.Truthy() {
		registerControl(ControlDesc{ID: "stext-in", Label: "text", IsText: true, PermaKey: "tx"}, "visual") // the head's readout line, not the bank
		in.Set("value", ftext.str)
		dom.On(in, "input", func(this js.Value, a []js.Value) any {
			ftext.str = strings.ToUpper(in.Get("value").String())
			if run.selectedMode == "scopetext" {
				framing.anewWhole() // another text is another figure
			}
			perma.syncPermalinkNow() // kept by the link, so a reload keeps it
			return nil
		})
	}
	buildSTLFileModule()
	if b := dom.Doc.Call("getElementById", "bounce-drop"); b.Truthy() {
		dom.On(b, "click", func(this js.Value, a []js.Value) any {
			ball.Drop()
			return nil
		})
	}
}
