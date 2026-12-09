// Package giopanel is an experimental preview of chaosrack's panel drawn
// natively with Gio (the 0magnet/gio fork progterm uses), not in a page.
//
// It is a grid of the rack's dials, each a knob with its pointer, a ring of
// LEDs lit up to its value, a dot-matrix legend naming it and a dot-matrix
// readout of its value, as the page's bank draws them. The legends and ranges
// come from the committed catalog (pkg/rackcatalog). Nothing is wired to a
// rack yet: every value sweeps on its own as a function of time.
//
// It started as audioprism-go's knob grid benchmark scene (pkg/knobgrid and
// pkg/ui/gio there), where this way of drawing ran at 60 fps on an HD 4000.
package giopanel

import (
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"

	"github.com/0magnet/gio/op"
	"github.com/0magnet/gio/op/clip"
	"github.com/0magnet/gio/op/paint"

	"github.com/0magnet/chaosrack/pkg/dotmatrix"
	"github.com/0magnet/chaosrack/pkg/rackcatalog"
)

// The panel: Columns by Rows dials filling Width by Height pixels.
const (
	Columns    = 20
	Rows       = 10
	Count      = Columns * Rows
	Width      = 1280
	Height     = 720
	cellWidth  = float64(Width) / Columns
	cellHeight = float64(Height) / Rows
)

// Geometry of one dial, in pixels from its cell's top left corner.
const (
	legendChars   = 8
	legendPitch   = 1.2
	legendTop     = 3.0
	readoutChars  = 5
	readoutPitch  = 1.5
	readoutTop    = 18.0
	windowPad     = 3.0
	knobCenterY   = 52.0
	knobDiameter  = 22.0
	fineDiameter  = 10.0
	pointerInner  = 5.0
	pointerOuter  = 10.0
	pointerWidth  = 2.0
	leds          = 15
	ledRadius     = 15.5
	ledDiameter   = 3.5
	sweepDegrees  = 270.0
	charPitchDots = dotmatrix.Cols + dotmatrix.Gap
)

// Control is one dial: what its legend says and the range its readout reads.
type Control struct {
	Legend   string
	Min, Max float64
}

// ControlsFromCatalog is the rack's dials, in the catalog's order, as many as
// the panel holds: no selectors, switches or text.
func ControlsFromCatalog() ([]Control, error) {
	cat, err := rackcatalog.Load()
	if err != nil {
		return nil, err
	}
	var out []Control
	for _, c := range cat.Controls {
		if c.IsSelect || c.IsSwitch || c.IsText || !(c.Max > c.Min) {
			continue
		}
		out = append(out, Control{Legend: legendOf(c.Label), Min: c.Min, Max: c.Max})
		if len(out) == Count {
			break
		}
	}
	return out, nil
}

// legendOf is a label as a legend says it: its words run together, cut to
// the display's width.
func legendOf(label string) string {
	s := strings.ReplaceAll(label, " ", "")
	r := []rune(s)
	if len(r) > legendChars {
		r = r[:legendChars]
	}
	return string(r)
}

func frac(x float64) float64 { return x - math.Floor(x) }

// sweep is dial i's position at seconds, in [0, 1]: each dial swings at its
// own rate, between 0.05 and 0.5 Hz, from its own phase.
func sweep(i int, seconds float64) float64 {
	rate := 0.05 + 0.45*frac(float64(i)*0.6180339887)
	phase := frac(float64(i) * 0.7548776662)
	return 0.5 + 0.5*math.Sin(2*math.Pi*(rate*seconds+phase))
}

// readoutOf is what a readout says for v, at most readoutChars wide: as
// many decimals as fit, then thousands.
func readoutOf(v float64) string {
	for dec := 2; dec >= 0; dec-- {
		if s := strconv.FormatFloat(v, 'f', dec, 64); len(s) <= readoutChars {
			return s
		}
	}
	return strconv.FormatFloat(v/1000, 'f', 0, 64) + "k"
}

// Panel colors, the page's defaults (pkg/attractor/panel.css).
var (
	colorBackground = color.NRGBA{R: 0x14, G: 0x18, B: 0x1c, A: 0xff}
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

// spriteSamples is how many samples a side each pixel of a sprite takes.
const spriteSamples = 4

// atlas is every sprite of the panel at one scale in one image, each cut out
// by a whole-pixel rectangle clip when it is drawn. Gio stencils every path,
// which on an HD 4000 held a panel of knobs drawn as paths to 1 to 13 fps,
// and frees a texture in the frame it goes unused, so one image used every
// frame is what stays on the GPU.
type atlas struct {
	scale         float64
	img           *image.RGBA
	op            paint.ImageOp
	knobs         map[int]image.Rectangle
	rings         [leds]image.Rectangle
	legendWindow  image.Rectangle
	readoutWindow image.Rectangle
	legendGlyphs  map[rune]image.Rectangle
	readoutGlyphs map[rune]image.Rectangle
	next          image.Point
	rowBottom     int
}

const atlasWidth = 1024

// place finds room for a sprite of w by h logical pixels and draws shade
// into it.
func (a *atlas) place(w, h float64, shade shader) image.Rectangle {
	size := image.Pt(int(math.Ceil(w*a.scale)), int(math.Ceil(h*a.scale)))
	if a.next.X+size.X > atlasWidth {
		a.next = image.Pt(0, a.rowBottom)
	}
	r := image.Rectangle{Min: a.next, Max: a.next.Add(size)}
	a.next.X = r.Max.X
	a.rowBottom = max(a.rowBottom, r.Max.Y)
	if r.Max.Y > a.img.Bounds().Max.Y {
		grown := image.NewRGBA(image.Rect(0, 0, atlasWidth, 2*r.Max.Y))
		copy(grown.Pix, a.img.Pix)
		a.img = grown
	}
	const n = spriteSamples * spriteSamples
	for py := range size.Y {
		for px := range size.X {
			var sum premul
			for sy := range spriteSamples {
				for sx := range spriteSamples {
					c := shade((float64(px)+(float64(sx)+0.5)/spriteSamples)/a.scale,
						(float64(py)+(float64(sy)+0.5)/spriteSamples)/a.scale)
					sum.r, sum.g, sum.b, sum.a = sum.r+c.r, sum.g+c.g, sum.b+c.b, sum.a+c.a
				}
			}
			i := a.img.PixOffset(r.Min.X+px, r.Min.Y+py)
			a.img.Pix[i] = uint8(sum.r / n * 255)
			a.img.Pix[i+1] = uint8(sum.g / n * 255)
			a.img.Pix[i+2] = uint8(sum.b / n * 255)
			a.img.Pix[i+3] = uint8(sum.a / n * 255)
		}
	}
	return r
}

// atlasMake draws every sprite the panel needs at scale: a knob for each
// whole degree, a ring for each count of LEDs lit, the two windows, and the
// lit dots of every character the legends and readouts say.
func atlasMake(scale float64, controls []Control) *atlas {
	a := &atlas{
		scale:         scale,
		img:           image.NewRGBA(image.Rect(0, 0, atlasWidth, 256)),
		knobs:         map[int]image.Rectangle{},
		legendGlyphs:  map[rune]image.Rectangle{},
		readoutGlyphs: map[rune]image.Rectangle{},
	}
	for deg := -int(sweepDegrees / 2); deg <= int(sweepDegrees/2); deg++ {
		a.knobs[deg] = a.place(knobSpriteSide, knobSpriteSide, knobShader(float64(deg)))
	}
	for k := range a.rings {
		a.rings[k] = a.place(ringSpriteSide, ringSpriteSide, ringShader(k))
	}
	a.legendWindow = a.place(legendDisplay.width(), legendDisplay.height(), legendDisplay.windowShader())
	a.readoutWindow = a.place(readoutDisplay.width(), readoutDisplay.height(), readoutDisplay.windowShader())
	for _, c := range controls {
		for _, r := range c.Legend {
			if _, ok := a.legendGlyphs[r]; !ok && r != ' ' {
				a.legendGlyphs[r] = a.place(legendDisplay.glyphWidth(), dotmatrix.Rows*legendPitch, legendDisplay.glyphShader(r))
			}
		}
	}
	for _, r := range "0123456789.-k" {
		a.readoutGlyphs[r] = a.place(readoutDisplay.glyphWidth(), dotmatrix.Rows*readoutPitch, readoutDisplay.glyphShader(r))
	}
	trimmed := image.NewRGBA(image.Rect(0, 0, atlasWidth, a.rowBottom))
	copy(trimmed.Pix, a.img.Pix)
	a.img = trimmed
	a.op = paint.NewImageOp(a.img)
	return a
}

// spriteDraw draws the sprite at src with its top left corner at x, y
// logical pixels.
func (a *atlas) spriteDraw(ops *op.Ops, src image.Rectangle, x, y float64) {
	at := image.Pt(int(math.Round(x*a.scale)), int(math.Round(y*a.scale)))
	cl := clip.Rect(image.Rectangle{Min: at, Max: at.Add(src.Size())}).Push(ops)
	shift := op.Offset(at.Sub(src.Min)).Push(ops)
	a.op.Add(ops)
	paint.PaintOp{}.Add(ops)
	shift.Pop()
	cl.Pop()
}

// textDraw draws text on a display whose window's top left is at x, y.
func (a *atlas) textDraw(ops *op.Ops, d display, glyphs map[rune]image.Rectangle, text string, x, y float64) {
	i := 0
	for _, r := range text {
		if i == d.chars {
			break
		}
		if g, ok := glyphs[r]; ok {
			a.spriteDraw(ops, g, x+d.dotsLeft()+float64(i*charPitchDots)*d.pitch, y+d.dotsTop())
		}
		i++
	}
}

// Panel draws the dials of controls.
type Panel struct {
	controls []Control
	atlas    *atlas
}

// PanelNew is a panel of controls, the first Count of them.
func PanelNew(controls []Control) *Panel {
	if len(controls) > Count {
		controls = controls[:Count]
	}
	return &Panel{controls: controls}
}

// Draw draws the panel as it is at seconds, fitted into size pixels.
func (p *Panel) Draw(ops *op.Ops, size image.Point, seconds float64) {
	scale := min(float64(size.X)/Width, float64(size.Y)/Height)
	if p.atlas == nil || p.atlas.scale != scale {
		p.atlas = atlasMake(scale, p.controls)
	}
	a := p.atlas
	paint.ColorOp{Color: colorBackground}.Add(ops)
	paint.PaintOp{}.Add(ops)
	for i, c := range p.controls {
		t := sweep(i, seconds)
		x, y := float64(i%Columns)*cellWidth, float64(i/Columns)*cellHeight
		cx, cy := x+cellWidth/2, y+knobCenterY
		lx := cx - legendDisplay.width()/2
		a.spriteDraw(ops, a.legendWindow, lx, y+legendTop)
		a.textDraw(ops, legendDisplay, a.legendGlyphs, c.Legend, lx, y+legendTop)
		rx := cx - readoutDisplay.width()/2
		a.spriteDraw(ops, a.readoutWindow, rx, y+readoutTop)
		a.textDraw(ops, readoutDisplay, a.readoutGlyphs, readoutOf(c.Min+t*(c.Max-c.Min)), rx, y+readoutTop)
		a.spriteDraw(ops, a.rings[int(math.Round(t*(leds-1)))], cx-ringSpriteSide/2, cy-ringSpriteSide/2)
		a.spriteDraw(ops, a.knobs[int(math.Round(-sweepDegrees/2+sweepDegrees*t))], cx-knobSpriteSide/2, cy-knobSpriteSide/2)
	}
}
