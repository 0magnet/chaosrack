package panelatlas

import (
	"image"
	"math"

	"github.com/0magnet/chaosrack/pkg/dotmatrix"
)

// DotGlyph is one character of a dot-matrix display as the page's .dmd
// paths paint it (pkg/attractor/rackbank_js.go, dotSVG): a dot is a square
// from a tenth to nine tenths of its pitch, the lit ones filled and glowing
// with a drop shadow, the dark ones filled faintly. Colors vary from display
// to display, so it is drawn as white masks for a GPU to tint.
type DotGlyph struct {
	Rune  rune
	Pitch float64 // CSS pixels from one dot to the next
	// GlowDeviation is the drop shadow's standard deviation in dots. The
	// shadow is a filter on an SVG element, so its length is in the SVG's
	// user units, which are dots (Filter Effects 1 §12.2).
	GlowDeviation float64
}

// DotGlyphMasks is a character's three masks, the same size: its lit dots,
// their glow and its dark dots. The character's top left dot corner is
// Margin device pixels in from the masks' top left, plus the phase it was
// drawn at.
type DotGlyphMasks struct {
	Lit, Glow, Dark *image.RGBA
	Margin          int
	// Blank is a character with no lit dot, whose Lit and Glow are empty.
	Blank bool
}

// Draw paints the masks at scale device pixels to a CSS pixel, the
// character phaseX, phaseY device pixels right of and below its place.
func (d DotGlyph) Draw(scale, phaseX, phaseY float64) DotGlyphMasks {
	pitch := d.Pitch * scale
	sigma := d.GlowDeviation * pitch
	margin := int(math.Ceil(3*sigma)) + 1
	w := int(math.Ceil(dotmatrix.Cols*pitch+phaseX)) + 2*margin
	h := int(math.Ceil(dotmatrix.Rows*pitch+phaseY)) + 2*margin
	lit, dark := make([]float64, w*h), make([]float64, w*h)
	g := dotmatrix.Glyph(d.Rune)
	blank := true
	ox, oy := float64(margin)+phaseX, float64(margin)+phaseY
	for row := range dotmatrix.Rows {
		for col := range dotmatrix.Cols {
			on := g[row]&(1<<(dotmatrix.Cols-1-col)) != 0
			m := dark
			if on {
				m, blank = lit, false
			}
			squareCover(m, w, ox+(float64(col)+0.1)*pitch, oy+(float64(row)+0.1)*pitch, 0.8*pitch)
		}
	}
	glow := gaussianBlur(append([]float64(nil), lit...), w, h, sigma)
	white := func(m []float64) *image.RGBA {
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		for i, v := range m {
			c := uint8(max(0, min(1, v))*255 + 0.5)
			img.Pix[4*i], img.Pix[4*i+1], img.Pix[4*i+2], img.Pix[4*i+3] = c, c, c, c
		}
		return img
	}
	return DotGlyphMasks{Lit: white(lit), Glow: white(glow), Dark: white(dark), Margin: margin, Blank: blank}
}

// squareCover adds to m, a grid w pixels wide, how much of each pixel a
// square of side s with its top left corner at x, y covers.
func squareCover(m []float64, w int, x, y, s float64) {
	h := len(m) / w
	for py := max(0, int(math.Floor(y))); py < min(h, int(math.Ceil(y+s))); py++ {
		cy := math.Min(float64(py+1), y+s) - math.Max(float64(py), y)
		for px := max(0, int(math.Floor(x))); px < min(w, int(math.Ceil(x+s))); px++ {
			cx := math.Min(float64(px+1), x+s) - math.Max(float64(px), x)
			m[py*w+px] += cx * cy
		}
	}
}

// gaussianBlur is m, a grid w by h, under a Gaussian blur of standard
// deviation sigma pixels. Past the grid's edge m is taken to go on as its
// edge pixels are.
func gaussianBlur(m []float64, w, h int, sigma float64) []float64 {
	if sigma < 0.05 {
		return m
	}
	radius := int(math.Ceil(3 * sigma))
	kernel := make([]float64, 2*radius+1)
	var sum float64
	for i := range kernel {
		d := float64(i - radius)
		kernel[i] = math.Exp(-d * d / (2 * sigma * sigma))
		sum += kernel[i]
	}
	for i := range kernel {
		kernel[i] /= sum
	}
	// Each sum is taken in the kernel's order, so this is the same number
	// to the last bit as reading m past its edges would give.
	tmp := make([]float64, w*h)
	row := make([]float64, w+2*radius)
	for y := range h {
		line := m[y*w : (y+1)*w]
		blank := true
		for _, v := range line {
			if v != 0 {
				blank = false
				break
			}
		}
		if blank {
			continue
		}
		for i := range radius {
			row[i], row[radius+w+i] = line[0], line[w-1]
		}
		copy(row[radius:], line)
		to := tmp[y*w : (y+1)*w]
		for x := range to {
			var v float64
			for k, from := range row[x : x+len(kernel)] {
				v += kernel[k] * from
			}
			to[x] = v
		}
	}
	out := make([]float64, w*h)
	for y := range h {
		to := out[y*w : (y+1)*w]
		for k, kw := range kernel {
			from := tmp[max(0, min(h-1, y+k-radius))*w:][:len(to)]
			for x, v := range from {
				to[x] += kw * v
			}
		}
	}
	return out
}
