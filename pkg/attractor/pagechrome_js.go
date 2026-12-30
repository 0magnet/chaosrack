//go:build js && wasm && !canvasonly

package attractor

import (
	"runtime"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/buildstamp"
	"github.com/0magnet/chaosrack/pkg/dom"
)

// wasmRuntime is the runtime this page runs on, as the TinyGo switch and
// the page's ?wasm= name it.
func wasmRuntime() string {
	if runtime.Compiler == "tinygo" {
		return "tinygo"
	}
	return "go"
}

// frontEndName names this page, but one whose program has done so (cmd/), and
// has the browser's tab begin with it. The page as served keeps its title, which
// search engines read.
func frontEndName() {
	if buildstamp.FrontEnd() == "chaosrack" {
		buildstamp.FrontEndSet("chaosrack-wasm")
		if wasmRuntime() == "tinygo" {
			buildstamp.FrontEndSet("chaosrack-tiny-wasm")
		}
	}
	if rest, ours := strings.CutPrefix(dom.Doc.Get("title").String(), "chaosrack"); ours && !strings.HasPrefix(rest, "-") {
		dom.Doc.Set("title", buildstamp.FrontEnd()+rest)
	}
}

// panelTitle is the panel window's title: the front end and the build's version,
// or, where the build records none (TinyGo), the runtime and the stamp of
// the sources the page loaded (assets/update.js).
func panelTitle() string {
	fallback := ""
	if u := js.Global().Get("__crUpdate"); u.Truthy() {
		if s := u.Call("stamp").String(); len(s) >= 8 {
			fallback = wasmRuntime() + " " + s[:8]
		}
	}
	return buildstamp.Title(fallback)
}

// panelTitlePublish hands the title to the page's script half, which titles
// the instrument's window with it (rackoverlay_js.go).
func panelTitlePublish() {
	js.Global().Set("__crPanelTitle", panelTitle())
}

// wireWasmSwitch shows the Console's TinyGo switch on a page that can run
// the other runtime, and reloads onto it when flipped. The page says where
// to go in window.__crWasmSwitch (assets/index.tmpl.html); a page that
// does not, the Gio window among them, has no switch.
func wireWasmSwitch() {
	sec := dom.Doc.Call("getElementById", "wasm-switch-sec")
	if !sec.Truthy() {
		return
	}
	to := js.Global().Get("__crWasmSwitch")
	if to.Type() != js.TypeString || to.String() == "" {
		sec.Call("remove")
		return
	}
	sec.Get("style").Set("display", "")
	sw := sec.Call("querySelector", "input")
	sw.Set("checked", wasmRuntime() == "tinygo")
	dom.On(sw, "change", func(js.Value, []js.Value) any {
		next := "go"
		if sw.Get("checked").Bool() {
			next = "tinygo"
		}
		if next == wasmRuntime() {
			return nil
		}
		loc := js.Global().Get("location")
		loc.Set("href", to.String()+next+loc.Get("hash").String())
		return nil
	})
}
