//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/pairing"
)

// A paired server that does not answer, said on the title line of the Mixer,
// where CAP is, with a press to forget it. A page not paired has none of this.

// mixPair is what is said, once there was something to say.
var mixPair struct{ cell, text js.Value }

// mixPairSilent reports whether the page is paired with a server that is not
// sending the sound it is there for.
func mixPairSilent() bool {
	t := pairing.Current()
	if t == nil || t.Audio() == "" {
		return false
	}
	if n, ok := aud.source.(audiosrc.Notifier); ok {
		return n.Notice() != ""
	}
	return t.Failed()
}

// mixPairWatch looks once a second, on a page that is paired.
func mixPairWatch(mod js.Value) {
	if pairing.Current() == nil {
		return
	}
	js.Global().Call("setInterval", js.FuncOf(func(js.Value, []js.Value) any {
		if !rackPowered() {
			return nil
		}
		silent := mixPairSilent()
		if silent && !mixPair.cell.Truthy() {
			mixPairBuild(mod)
		}
		if mixPair.cell.Truthy() {
			mixPair.cell.Set("hidden", !silent)
			if silent {
				mixPair.text.Set("textContent", docf("mixer-pair", "server", pairing.Current().Server()))
			}
		}
		return nil
	}), 1000)
}

// mixPairBuild puts the words and the press on the module's title line.
func mixPairBuild(mod js.Value) {
	el := func(tag, class string) js.Value {
		e := dom.Doc.Call("createElement", tag)
		e.Set("className", class)
		return e
	}
	mixPair.cell, mixPair.text = el("div", "mixpair"), el("span", "mixpair-text")
	press := el("span", "grp btn-row")
	btn, name := el("button", "pushbtn"), el("span", "btn-lbl")
	btn.Set("id", "mixer-pair-forget")
	btn.Set("title", doc("mixer-pair-forget"))
	btn.Call("setAttribute", "data-doc", "mixer-pair-forget")
	name.Set("textContent", "Forget it")
	press.Call("appendChild", btn)
	press.Call("appendChild", name)
	mixPair.cell.Call("appendChild", mixPair.text)
	mixPair.cell.Call("appendChild", press)
	mod.Call("appendChild", mixPair.cell)
	dom.On(btn, "click", func(js.Value, []js.Value) any {
		pairing.Forget()
		mixPair.cell.Set("hidden", true)
		aud.captureAgain()
		return nil
	})
}
