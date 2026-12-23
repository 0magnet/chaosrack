//go:build js && wasm && !canvasonly

package attractor

import (
	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// panelStartHidePending is whether the instrument's program hides its window
// once it is running: the link asked (?panel=hidden or none), or the host
// did (PanelStartHidden). The page's own panel is hidden at once (main.go),
// but under the instrument the window on screen is the program's, which
// only it can hide, as the ▤ button asks it to.
var panelStartHidePending bool

// panelStartHideSent is whether the program was asked and has not hidden it yet.
var panelStartHideSent bool

// panelStartHide sends the program the ▤ button's hide, once, as it first
// takes the window's actions. The program queues it, so it is safe to send
// before its first frame.
func panelStartHide(f func(racktui.WindowAct)) {
	if f == nil || !panelStartHidePending {
		return
	}
	panelStartHidePending, panelStartHideSent = false, true
	f(racktui.WindowAct{Kind: "hide"})
}

// panelStartHidden notes that the program's window is hidden, as asked. The
// page's own panel is shown again under it, as it is whenever the program
// holds the window: left hidden, it kept the ▤ button faded (panel-hidden)
// after a press had brought the window back. A link with ?panel=none keeps it
// hidden, with no button to bring it back.
func panelStartHidden() {
	if !panelStartHideSent {
		return
	}
	panelStartHideSent = false
	if p := dom.Doc.Call("getElementById", "controls-panel"); p.Truthy() && queryParam("panel") != "none" {
		p.Get("style").Set("display", "")
	}
}

// pictureOnlyCSS hides what the page shows besides the picture, for a link
// opened with ?panel=none: in a stream overlay, a recording or a projector.
const pictureOnlyCSS = `#panel-toggle,.seat-osd,.scene-bar,.scene-keys{display:none!important}
html,body{overflow:hidden!important}
#instrument .xterm-viewport{scrollbar-width:none}`

// pictureOnly leaves the picture alone on the page.
func pictureOnly() {
	st := dom.Doc.Call("createElement", "style")
	st.Set("id", "picture-only")
	st.Set("textContent", pictureOnlyCSS)
	dom.Doc.Get("head").Call("appendChild", st)
}
