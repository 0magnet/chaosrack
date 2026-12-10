package panelatlas

import (
	"image"
	"image/color"
	"math"

	"github.com/0magnet/chaosrack/pkg/dotmatrix"
)

// Placing the panel's parts anywhere, for a front end that lays out the rack
// itself (the Gio control surface) rather than the preview's fixed grid.

// DialWidth and DialHeight are one dial's cell in logical pixels: its legend
// and readout windows over the knob in its ring.
const (
	DialWidth  = cellWidth
	DialHeight = cellHeight
)

// PinSide is a pin's lamp, in logical pixels.
const PinSide = 9.0

// Dial is what one dial shows.
type Dial struct {
	Legend  string
	Readout string
	// Turn is how far round the knob is, 0 at its left stop and 1 at its
	// right.
	Turn float64
}

// DialSprites appends the sprites of d, its cell's top left at x, y logical
// pixels, back to front.
func (a *Atlas) DialSprites(out []Sprite, x, y float64, d Dial) []Sprite {
	t := max(0, min(1, d.Turn))
	out = a.windowsSprites(out, x, y, d.Legend, d.Readout)
	cx, cy := x+cellWidth/2, y+knobCenterY
	out = append(out, a.spriteAt(a.rings[int(math.Round(t*(leds-1)))], cx-ringSpriteSide/2, cy-ringSpriteSide/2))
	return append(out, a.spriteAt(a.knobs[int(math.Round(sweepDegrees*t))], cx-knobSpriteSide/2, cy-knobSpriteSide/2))
}

// SwitchSprites appends a push button with its lamp, lit when on, in a
// dial's cell at x, y, under its legend and readout.
func (a *Atlas) SwitchSprites(out []Sprite, x, y float64, legend, readout string, on bool) []Sprite {
	out = a.windowsSprites(out, x, y, legend, readout)
	k := 0
	if on {
		k = 1
	}
	return append(out, a.spriteAt(a.buttons[k], x+cellWidth/2-buttonSpriteSide/2, y+knobCenterY-buttonSpriteSide/2))
}

// PinSprite is a pin's lamp with its top left at x, y logical pixels.
func (a *Atlas) PinSprite(x, y float64, on bool) Sprite {
	k := 0
	if on {
		k = 1
	}
	return a.spriteAt(a.pins[k], x, y)
}

// LegendSprites appends text in the legend's dots, with no window behind
// it, its top left at x, y: a label on the panel itself.
func (a *Atlas) LegendSprites(out []Sprite, x, y float64, text string) []Sprite {
	d := display{chars: len([]rune(text)), pitch: legendPitch}
	return a.textSprites(out, d, a.legendGlyphs, text, x-d.dotsLeft(), y-d.dotsTop())
}

// LegendWidth is how wide text is in the legend's dots, in logical pixels.
func LegendWidth(text string) float64 {
	n := len([]rune(text))
	if n == 0 {
		return 0
	}
	return float64(n*charPitchDots-1) * legendPitch
}

// windowsSprites appends the legend and readout windows of a cell at x, y,
// with what they say.
func (a *Atlas) windowsSprites(out []Sprite, x, y float64, legend, readout string) []Sprite {
	cx := x + cellWidth/2
	lx := cx - legendDisplay.width()/2
	out = append(out, a.spriteAt(a.legendWindow, lx, y+legendTop))
	out = a.textSprites(out, legendDisplay, a.legendGlyphs, legend, lx, y+legendTop)
	rx := cx - readoutDisplay.width()/2
	out = append(out, a.spriteAt(a.readoutWindow, rx, y+readoutTop))
	return a.textSprites(out, readoutDisplay, a.readoutGlyphs, readout, rx, y+readoutTop)
}

// LegendOf is a label as a legend says it: its words run together, cut to
// the display's width.
func LegendOf(label string) string { return legendOf(label) }

// ReadoutOf is what a readout says for v: as many decimals as fit its
// display, then thousands.
func ReadoutOf(v float64) string { return readoutOf(v) }

// ReadoutChars is how many characters a readout shows.
const ReadoutChars = readoutChars

const buttonSpriteSide = knobDiameter + 4

// buttonShader is a round push button, its lamp in the middle lit when on,
// as the page's lit buttons are.
func buttonShader(on bool) shader {
	const c = buttonSpriteSide / 2
	const r, lamp, lampCore = knobDiameter / 2.0 * 0.8, 4.0, 3.0
	return func(x, y float64) premul {
		var p premul
		x, y = x-c, y-c
		d := math.Hypot(x, y)
		if d <= r+1 {
			p = premulOf(colorRim, 1)
		}
		if d <= r {
			t := math.Hypot(x+0.3*r, y+0.4*r) / (1.6 * r)
			p = premulOf(mixNRGBA(color.NRGBA{0x5a, 0x5e, 0x66, 0xff}, color.NRGBA{0x24, 0x26, 0x2b, 0xff}, t), 1)
		}
		switch {
		case on && d <= lamp:
			p = premulOf(colorLED, 1)
		case on && d <= lamp+4:
			p = p.over(premulOf(colorLEDGlow, 0.7*(1-(d-lamp)/4)))
		case d <= lampCore:
			p = premulOf(colorLEDDark, 1)
		case d <= lamp:
			p = premulOf(colorLEDBorder, 1)
		}
		return p
	}
}

// pinShader is a pin's lamp: a small LED, lit or dark in its border.
func pinShader(on bool) shader {
	const c = PinSide / 2
	const r, core = PinSide/2 - 1, PinSide/2 - 2
	return func(x, y float64) premul {
		d := math.Hypot(x-c, y-c)
		switch {
		case on && d <= r:
			return premulOf(colorLED, 1)
		case on && d <= r+1:
			return premulOf(colorLEDGlow, 0.6*(r+1-d))
		case d <= core:
			return premulOf(colorLEDDark, 1)
		case d <= r:
			return premulOf(colorLEDBorder, 1)
		}
		return premul{}
	}
}

// printable is the characters every atlas can show in a legend or readout,
// whatever its controls are called: a value or an option can say anything.
func printable() []rune {
	out := make([]rune, 0, 95)
	for r := rune(' ' + 1); r < 0x7f; r++ {
		out = append(out, r)
	}
	return out
}

// partsPlace draws the sprites of the parts this file places.
func (a *Atlas) partsPlace() {
	for k := range a.buttons {
		a.buttons[k] = a.place(buttonSpriteSide, buttonSpriteSide, buttonShader(k == 1))
	}
	for k := range a.pins {
		a.pins[k] = a.place(PinSide, PinSide, pinShader(k == 1))
	}
}

// glyphsPlace draws text's characters into glyphs at d's pitch, each once.
func (a *Atlas) glyphsPlace(glyphs map[rune]image.Rectangle, d display, text []rune) {
	for _, r := range text {
		if _, ok := glyphs[r]; !ok && r != ' ' {
			glyphs[r] = a.place(d.glyphWidth(), dotmatrix.Rows*d.pitch, d.glyphShader(r))
		}
	}
}
