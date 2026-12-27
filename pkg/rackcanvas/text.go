package rackcanvas

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// textFaceKey is a face of a typeface (panelFont, or the Go font for "") at
// a size in pixels.
type textFaceKey struct {
	family string
	bold   bool
	px     int
}

// textGlyph is a glyph's mask, its offset from the pen, and the pen's advance.
type textGlyph struct {
	mask    *image.Alpha
	at      image.Point
	advance fixed.Int26_6
}

// textFace draws one face, each glyph rasterized once.
type textFace struct {
	face font.Face
	// src is the typeface, and other the Go font's face for letters it lacks.
	src    *opentype.Font
	other  *textFace
	ascent int
	glyphs map[rune]textGlyph
}

// textFaces are the faces drawn so far.
type textFaces map[textFaceKey]*textFace

var (
	fontRegular, _ = opentype.Parse(goregular.TTF) //nolint:errcheck // the Go fonts parse
	fontBold, _    = opentype.Parse(gobold.TTF)    //nolint:errcheck // as above
)

// faceAt is the Go font's face for px pixels a line, made the first time it
// is asked.
func (tf textFaces) faceAt(px float64, bold bool) *textFace {
	return tf.faceOf("", px, bold)
}

// faceOf is typeface family's face for px pixels a line (panelFont), or the
// Go font's for a family this package does not have.
func (tf textFaces) faceOf(family string, px float64, bold bool) *textFace {
	k := textFaceKey{family: family, bold: bold, px: max(4, int(math.Round(px)))}
	if f, ok := tf[k]; ok {
		return f
	}
	src := fontRegular
	if bold {
		src = fontBold
	}
	if family == "mono" {
		// The page's generic monospace (a .grp label's), a plain face the system
		// picks, 0.6em wide: the panel's own monospace, 0.65em wide, at that width.
		f := tf.faceOf("b612", px*12/13, bold)
		tf[k] = f
		return f
	}
	if family != "" {
		if pf := panelFont(family, bold); pf != nil {
			src = pf
		}
	}
	face, err := opentype.NewFace(src, &opentype.FaceOptions{Size: float64(k.px), DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return nil
	}
	f := &textFace{face: face, src: src, ascent: face.Metrics().Ascent.Ceil(), glyphs: map[rune]textGlyph{}}
	if src != fontRegular && src != fontBold {
		f.other = tf.faceOf("", px, bold)
	}
	tf[k] = f
	return f
}

// glyphLike are letters the Go font lacks and the nearest it has.
var glyphLike = map[rune]rune{'▸': '►', '▾': '▼', '▴': '▲', '◂': '◄'}

// glyph is r's mask, drawn the first time it is asked.
func (f *textFace) glyph(r rune) textGlyph {
	if g, ok := f.glyphs[r]; ok {
		return g
	}
	if i, err := f.src.GlyphIndex(nil, r); err == nil && i == 0 {
		if f.other != nil {
			return f.other.glyph(r)
		}
		if like, ok := glyphLike[r]; ok {
			return f.glyph(like)
		}
	}
	var g textGlyph
	dr, mask, mp, adv, ok := f.face.Glyph(fixed.Point26_6{}, r)
	g.advance = adv
	if ok && !dr.Empty() {
		a := image.NewAlpha(image.Rectangle{Max: dr.Size()})
		draw.Draw(a, a.Bounds(), mask, mp, draw.Src)
		g.mask, g.at = a, dr.Min
	}
	f.glyphs[r] = g
	return g
}

// width is how many pixels s takes across.
func (f *textFace) width(s string) int { return f.widthSpaced(s, 0) }

// widthSpaced is width with spacing pixels after each letter, as CSS's
// letter-spacing puts them.
func (f *textFace) widthSpaced(s string, spacing float64) int {
	if f == nil {
		return 0
	}
	var w fixed.Int26_6
	for _, r := range s {
		w += f.glyph(r).advance + fixed.Int26_6(spacing*64)
	}
	return w.Round()
}

// height is a line's height down to the baseline and below it.
func (f *textFace) height() int {
	if f == nil {
		return 0
	}
	return f.ascent + f.face.Metrics().Descent.Ceil()
}

// draw writes s in c with its top left at at, inside clip.
func (f *textFace) draw(dst *image.RGBA, at image.Point, c color.RGBA, s string, clip image.Rectangle) {
	f.drawSpaced(dst, at, c, s, clip, 0)
}

// drawSpaced is draw with spacing pixels after each letter.
func (f *textFace) drawSpaced(dst *image.RGBA, at image.Point, c color.RGBA, s string, clip image.Rectangle, spacing float64) {
	if f == nil {
		return
	}
	src := &image.Uniform{c}
	pen := fixed.I(at.X)
	base := at.Y + f.ascent
	clip = clip.Intersect(dst.Bounds())
	for _, r := range s {
		g := f.glyph(r)
		if g.mask != nil {
			o := image.Pt(pen.Round(), base).Add(g.at)
			box := image.Rectangle{Min: o, Max: o.Add(g.mask.Rect.Size())}
			if vis := box.Intersect(clip); !vis.Empty() {
				draw.DrawMask(dst, vis, src, image.Point{}, g.mask, vis.Min.Sub(o), draw.Over)
			}
		}
		pen += g.advance + fixed.Int26_6(spacing*64)
		if pen.Round() > clip.Max.X {
			return
		}
	}
}
