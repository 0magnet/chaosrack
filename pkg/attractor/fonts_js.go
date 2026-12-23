//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/panelfonts"
)

// panelFonts are the faces the panel is written in, from pkg/panelfonts.
var panelFonts = []struct {
	family, weight string
	woff2          []byte
}{
	{"DSEG7 Classic", "700", panelfonts.DSEG7},
	{"B612 Mono", "400", panelfonts.B612Regular},
	{"B612 Mono", "700", panelfonts.B612Bold},
	{"Chakra Petch", "600", panelfonts.ChakraPetch},
	{"Chakra Petch", "700", panelfonts.ChakraPetchBold},
}

// injectFonts gives the document the panel's faces. Called once from Run
// before the panel is styled, so the CSS font-family names resolve.
//
// A face made from its bytes is ready at once, so the boot's one layout pass
// measures in the right fonts. A rule with the same bytes in a data: URL was
// loaded only after the boot, and every width was then measured again.
func injectFonts() {
	made := js.Global().Get("FontFace")
	if !made.Truthy() || !dom.Doc.Get("fonts").Truthy() {
		return // no font API: the panel's fallback faces
	}
	for _, f := range panelFonts {
		data := js.Global().Get("Uint8Array").New(len(f.woff2))
		js.CopyBytesToJS(data, f.woff2)
		face := made.New(f.family, data, map[string]any{"weight": f.weight})
		dom.Doc.Get("fonts").Call("add", face)
	}
}
