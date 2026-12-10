package panelatlas

import (
	"image/color"
	"math"

	"github.com/0magnet/chaosrack/pkg/dotmatrix"
)

// Panel colors, the page's defaults (pkg/attractor/panel.css).
var (
	// ColorBackground is the panel behind the dials.
	ColorBackground = color.NRGBA{R: 0x14, G: 0x18, B: 0x1c, A: 0xff}
	colorLED        = color.NRGBA{R: 0xff, G: 0x3b, B: 0x30, A: 0xff}
	colorLEDGlow    = color.NRGBA{R: 0xff, G: 0x2a, B: 0x20, A: 0xff}
	colorLEDDark    = color.NRGBA{R: 0x17, G: 0x00, B: 0x00, A: 0xff}
	colorLEDBorder  = color.NRGBA{R: 0x3a, G: 0x00, B: 0x00, A: 0xff}
	colorRim        = color.NRGBA{R: 0x11, G: 0x11, B: 0x11, A: 0xff}
	colorPointer    = color.NRGBA{R: 0xf0, G: 0xf0, B: 0xf0, A: 0xff}
	colorGlowWhite  = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
)

// premul is a premultiplied color, channels in [0, 1].
type premul struct{ r, g, b, a float64 }

func premulOf(c color.NRGBA, alpha float64) premul {
	a := float64(c.A) / 255 * alpha
	return premul{float64(c.R) / 255 * a, float64(c.G) / 255 * a, float64(c.B) / 255 * a, a}
}

// over is src laid over dst.
func (dst premul) over(src premul) premul {
	k := 1 - src.a
	return premul{src.r + dst.r*k, src.g + dst.g*k, src.b + dst.b*k, src.a + dst.a*k}
}

func mixNRGBA(a, b color.NRGBA, t float64) color.NRGBA {
	t = max(0, min(1, t))
	m := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t + 0.5) }
	return color.NRGBA{R: m(a.R, b.R), G: m(a.G, b.G), B: m(a.B, b.B), A: m(a.A, b.A)}
}

// shader colors a point of a sprite, in logical pixels from its top left.
type shader func(x, y float64) premul

const knobSpriteSide = knobDiameter + 4

// knobShader is a knob pointing deg degrees clockwise from straight up, as
// the page's .knob, .knob-fine and .knob-ptr paint it.
func knobShader(deg float64) shader {
	const c = knobSpriteSide / 2
	const r, f = knobDiameter / 2.0, fineDiameter / 2.0
	a := deg * math.Pi / 180
	dx, dy := math.Sin(a), -math.Cos(a)
	return func(x, y float64) premul {
		var p premul
		x, y = x-c, y-c
		d := math.Hypot(x, y)
		if d <= r+1 {
			p = premulOf(colorRim, 1)
		}
		if d <= r {
			// radial-gradient(circle at 35% 28%, #888, #3a3a3a 68%, #222)
			t := math.Hypot(x+0.3*r, y+0.44*r) / (1.6 * r)
			body := mixNRGBA(color.NRGBA{0x88, 0x88, 0x88, 0xff}, color.NRGBA{0x3a, 0x3a, 0x3a, 0xff}, t/0.68)
			if t > 0.68 {
				body = mixNRGBA(color.NRGBA{0x3a, 0x3a, 0x3a, 0xff}, color.NRGBA{0x22, 0x22, 0x22, 0xff}, (t-0.68)/0.32)
			}
			p = premulOf(body, 1)
		}
		if d <= f+0.5 {
			p = premulOf(colorRim, 1)
		}
		if d <= f-0.5 {
			t := math.Hypot(x+0.3*f, y+0.4*f) / (1.5 * f)
			p = premulOf(mixNRGBA(color.NRGBA{0x9a, 0x9a, 0x9a, 0xff}, color.NRGBA{0x48, 0x48, 0x48, 0xff}, t/0.72), 1)
		}
		along := x*dx + y*dy
		across := math.Abs(x*dy - y*dx)
		if along >= pointerInner-1 && along <= pointerOuter+1 {
			edge := across - pointerWidth/2
			if edge <= 0 {
				p = p.over(premulOf(colorPointer, 1))
			} else if edge < 1.5 {
				p = p.over(premulOf(colorGlowWhite, 0.55*(1-edge/1.5)))
			}
		}
		return p
	}
}

const ringSpriteSide = 2*ledRadius + ledDiameter + 6

// ledCoreRadius is the dark LED inside its 1 pixel border.
const ledCoreRadius = ledDiameter/2 - 1

func ledDegrees(k int) float64 { return -sweepDegrees/2 + sweepDegrees*float64(k)/(leds-1) }

// ringShader is an LED ring lit from its first LED through litThrough.
func ringShader(litThrough int) shader {
	const c = ringSpriteSide / 2
	const r = ledDiameter / 2
	var at [leds]struct{ x, y float64 }
	for k := range at {
		a := ledDegrees(k) * math.Pi / 180
		at[k].x, at[k].y = ledRadius*math.Sin(a), -ledRadius*math.Cos(a)
	}
	return func(x, y float64) premul {
		var p premul
		x, y = x-c, y-c
		for k, l := range at {
			d := math.Hypot(x-l.x, y-l.y)
			switch {
			case d > r+3:
			case k <= litThrough && d <= r:
				p = p.over(premulOf(colorLED, 1))
			case k <= litThrough:
				p = p.over(premulOf(colorLEDGlow, 0.6*(1-(d-r)/3)))
			case d <= ledCoreRadius:
				p = p.over(premulOf(colorLEDDark, 1))
			case d <= r:
				p = p.over(premulOf(colorLEDBorder, 1))
			}
		}
		return p
	}
}

// display is a dot-matrix window of chars characters at pitch pixels a dot.
type display struct {
	chars int
	pitch float64
}

func (d display) dotsWide() int       { return d.chars*charPitchDots - dotmatrix.Gap }
func (d display) width() float64      { return float64(d.dotsWide())*d.pitch + 2*windowPad + 2 }
func (d display) height() float64     { return dotmatrix.Rows*d.pitch + 4 }
func (d display) dotsLeft() float64   { return 1 + windowPad }
func (d display) dotsTop() float64    { return 2 }
func (d display) glyphWidth() float64 { return dotmatrix.Cols * d.pitch }

var (
	legendDisplay  = display{legendChars, legendPitch}
	readoutDisplay = display{readoutChars, readoutPitch}
)

func dotInside(fx, fy float64) bool { return fx >= 0.1 && fx <= 0.9 && fy >= 0.1 && fy <= 0.9 }

// windowShader is the display with nothing lit, every dot dark, as the
// page's .dmd-off paints them.
func (d display) windowShader() shader {
	return func(x, y float64) premul {
		if x < 1 || y < 1 || x > d.width()-1 || y > d.height()-1 {
			return premulOf(colorLEDBorder, 1)
		}
		p := premulOf(colorLEDDark, 1)
		dx, dy := (x-d.dotsLeft())/d.pitch, (y-d.dotsTop())/d.pitch
		col, row := int(math.Floor(dx)), int(math.Floor(dy))
		if dx < 0 || dy < 0 || col >= d.dotsWide() || row >= dotmatrix.Rows || (col+1)%charPitchDots == 0 {
			return p
		}
		if dotInside(dx-float64(col), dy-float64(row)) {
			return p.over(premulOf(colorLED, 0.07))
		}
		return p
	}
}

// glyphShader is the lit dots of one character at the display's pitch.
func (d display) glyphShader(r rune) shader {
	g := dotmatrix.Glyph(r)
	return func(x, y float64) premul {
		dx, dy := x/d.pitch, y/d.pitch
		col, row := int(dx), int(dy)
		if col < dotmatrix.Cols && row < dotmatrix.Rows && g[row]&(1<<(dotmatrix.Cols-1-col)) != 0 &&
			dotInside(dx-float64(col), dy-float64(row)) {
			return premulOf(colorLED, 1)
		}
		return premul{}
	}
}
