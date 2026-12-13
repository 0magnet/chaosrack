//go:build gio && ((cgo && unix) || js)

package giochrome

import (
	"sync"

	"github.com/0magnet/gio/font"
	"github.com/0magnet/gio/font/gofont"
	"github.com/0magnet/gio/font/opentype"
	"github.com/0magnet/gio/text"
	woff "github.com/tdewolff/font"

	"github.com/0magnet/chaosrack/pkg/panelfonts"
)

// faceB612 is the page's B612 Mono, the Info and equation windows' text.
const faceB612 = "B612 Mono"

var (
	shaperOnce sync.Once
	shaperMade *text.Shaper
)

// shaper is a text shaper with the Go fonts and the page's B612 Mono.
func shaper() *text.Shaper {
	shaperOnce.Do(func() {
		faces := gofont.Collection()
		for _, f := range []struct {
			data   []byte
			weight font.Weight
		}{{panelfonts.B612Regular, font.Normal}, {panelfonts.B612Bold, font.Bold}} {
			ttf, err := woff.ParseWOFF2(f.data)
			if err != nil {
				continue
			}
			face, err := opentype.Parse(ttf)
			if err != nil {
				continue
			}
			faces = append(faces, font.FontFace{Font: font.Font{Typeface: faceB612, Weight: f.weight}, Face: face})
		}
		shaperMade = text.NewShaper(text.WithCollection(faces))
	})
	return shaperMade
}
