//go:build js && wasm && !canvasonly

package attractor

import (
	"encoding/base64"
	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/panelfonts"
	"strings"
)

// fontFace is an @font-face rule carrying a font of pkg/panelfonts as
// base64, so the served page stays a single self-contained file.
func fontFace(family, weight string, data []byte) string {
	return "@font-face{font-family:'" + family + "';font-style:normal;font-weight:" + weight +
		";font-display:swap;src:url(data:font/woff2;base64," +
		base64.StdEncoding.EncodeToString(data) + ") format('woff2');}"
}

// injectFonts adds the @font-face rules to the document head. Called once from
// Run before the panel is styled, so the CSS font-family names resolve.
func injectFonts() {
	var b strings.Builder
	b.WriteString(fontFace("DSEG7 Classic", "700", panelfonts.DSEG7))
	b.WriteString(fontFace("B612 Mono", "400", panelfonts.B612Regular))
	b.WriteString(fontFace("B612 Mono", "700", panelfonts.B612Bold))
	b.WriteString(fontFace("Chakra Petch", "600", panelfonts.ChakraPetch))
	b.WriteString(fontFace("Chakra Petch", "700", panelfonts.ChakraPetchBold))
	st := dom.Doc.Call("createElement", "style")
	st.Set("textContent", b.String())
	dom.Doc.Get("head").Call("appendChild", st)
}
