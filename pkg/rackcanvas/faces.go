package rackcanvas

import (
	"sync"

	"github.com/tdewolff/font"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"

	"github.com/0magnet/chaosrack/pkg/panelfonts"
)

// The page's own typefaces (pkg/panelfonts), as the picture names them
// (rackpic.Item.FontFace): read once from the WOFF2 the page serves.
var (
	panelFontsOnce sync.Once
	panelFonts     map[string]*opentype.Font
)

// panelFont is the typeface named face, in its bold weight when bold and
// there is one, or nil for one this package does not have.
func panelFont(face string, bold bool) *opentype.Font {
	panelFontsOnce.Do(func() {
		panelFonts = map[string]*opentype.Font{}
		var buf sfnt.Buffer
		for name, woff := range map[string][]byte{
			"dseg": panelfonts.DSEG7, "chakra": panelfonts.ChakraPetch, "chakra bold": panelfonts.ChakraPetchBold,
			"b612": panelfonts.B612Regular, "b612 bold": panelfonts.B612Bold,
		} {
			ttf, err := font.ParseWOFF2(woff)
			if err != nil {
				continue
			}
			// A face without Latin letters is left out, as the browser falls
			// back past it.
			f, err := opentype.Parse(ttf)
			if err != nil {
				continue
			}
			if i, err := f.GlyphIndex(&buf, 'A'); err == nil && i != 0 {
				panelFonts[name] = f
			}
		}
		// The page's generic monospace (a .grp label's), a face the system
		// picks: Go Mono has the 0.6em advance the usual ones have.
		if f, err := opentype.Parse(gomono.TTF); err == nil {
			panelFonts["mono"] = f
		}
	})
	if bold {
		if f, ok := panelFonts[face+" bold"]; ok {
			return f
		}
	}
	return panelFonts[face]
}
