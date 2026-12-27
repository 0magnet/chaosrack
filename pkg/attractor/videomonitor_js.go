//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
)

// wireMonitor has MONITOR put the screen's light on and off.
func (b *videoBay) wireMonitor() {
	dom.On(dom.Doc.Call("getElementById", VideoMonitor), "change", func(js.Value, []js.Value) any { b.monitorShow(); return nil })
	b.monitorShow()
}

// monitorShow hides what lies on the glass, or shows it. It stays in the page: a
// video taken out of it would stop.
func (b *videoBay) monitorShow() {
	b.dark = !checkedOn(VideoMonitor)
	b.face.Get("classList").Call("toggle", "monitor-off", b.dark)
}

// monitorOn reports whether the monitor shows what is on.
func (b *videoBay) monitorOn() bool { return !b.dark }
