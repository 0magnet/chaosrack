// Package panelatlas draws chaosrack's panel natively, outside a page, for
// any front end: a GPU one (the Gio preview in the gio module) or one that
// only has a CPU and a frame buffer (chaosrack x11). It imports no GUI.
//
// The panel is a grid of the rack's dials, each a knob with its pointer, a
// ring of LEDs lit up to its value, a dot-matrix legend naming it and a
// dot-matrix readout of its value, as the page's bank draws them. The legends
// and ranges come from the committed catalog (pkg/rackcatalog). Nothing is
// wired to a rack yet: every value sweeps on its own as a function of time.
//
// Every part is a sprite of one atlas image, built once for a scale. Layout
// says which sprite goes where for a moment, and Canvas composes that into
// an image on the CPU. It started as audioprism-go's knob grid benchmark
// scene, where this way of drawing ran at 60 fps on an HD 4000.
package panelatlas

import (
	"image"
	"math"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/dotmatrix"
	"github.com/0magnet/chaosrack/pkg/rackcatalog"
)

// The panel: Columns by Rows dials filling Width by Height pixels at scale 1.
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

// spriteSamples is how many samples a side each pixel of a sprite takes.
const spriteSamples = 4

// Atlas is every sprite of the panel at one scale in one image, in
// premultiplied RGBA. A front end draws a sprite by cutting its rectangle out
// of Image with a whole-pixel clip. One image, used every frame, is what a GPU
// front end keeps resident: Gio stencils every path, which held a panel of
// knobs drawn as paths to 1 to 13 fps on an HD 4000, and frees a texture in
// the frame it goes unused.
type Atlas struct {
	Scale         float64
	Image         *image.RGBA
	knobs         [int(sweepDegrees) + 1]image.Rectangle // by degree, from -135
	rings         [leds]image.Rectangle                  // by the last LED lit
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
func (a *Atlas) place(w, h float64, shade shader) image.Rectangle {
	size := image.Pt(int(math.Ceil(w*a.Scale)), int(math.Ceil(h*a.Scale)))
	if a.next.X+size.X > atlasWidth {
		a.next = image.Pt(0, a.rowBottom)
	}
	r := image.Rectangle{Min: a.next, Max: a.next.Add(size)}
	a.next.X = r.Max.X
	a.rowBottom = max(a.rowBottom, r.Max.Y)
	if r.Max.Y > a.Image.Bounds().Max.Y {
		grown := image.NewRGBA(image.Rect(0, 0, atlasWidth, 2*r.Max.Y))
		copy(grown.Pix, a.Image.Pix)
		a.Image = grown
	}
	const n = spriteSamples * spriteSamples
	for py := range size.Y {
		for px := range size.X {
			var sum premul
			for sy := range spriteSamples {
				for sx := range spriteSamples {
					c := shade((float64(px)+(float64(sx)+0.5)/spriteSamples)/a.Scale,
						(float64(py)+(float64(sy)+0.5)/spriteSamples)/a.Scale)
					sum.r, sum.g, sum.b, sum.a = sum.r+c.r, sum.g+c.g, sum.b+c.b, sum.a+c.a
				}
			}
			i := a.Image.PixOffset(r.Min.X+px, r.Min.Y+py)
			a.Image.Pix[i] = uint8(sum.r / n * 255)
			a.Image.Pix[i+1] = uint8(sum.g / n * 255)
			a.Image.Pix[i+2] = uint8(sum.b / n * 255)
			a.Image.Pix[i+3] = uint8(sum.a / n * 255)
		}
	}
	return r
}

// AtlasMake draws every sprite the panel needs at scale: a knob for each
// whole degree, a ring for each count of LEDs lit, the two windows, and the
// lit dots of every character the legends and readouts say.
func AtlasMake(scale float64, controls []Control) *Atlas {
	a := &Atlas{
		Scale:         scale,
		Image:         image.NewRGBA(image.Rect(0, 0, atlasWidth, 256)),
		legendGlyphs:  map[rune]image.Rectangle{},
		readoutGlyphs: map[rune]image.Rectangle{},
	}
	for k := range a.knobs {
		a.knobs[k] = a.place(knobSpriteSide, knobSpriteSide, knobShader(float64(k)-sweepDegrees/2))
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
	copy(trimmed.Pix, a.Image.Pix)
	a.Image = trimmed
	return a
}

// Sprite is one part of the atlas placed in the window.
type Sprite struct {
	// Source is the sprite's rectangle in the atlas image.
	Source image.Rectangle
	// At is where its top left corner goes, in window pixels.
	At image.Point
}

// Bounds is the rectangle the sprite covers in the window.
func (s Sprite) Bounds() image.Rectangle {
	return image.Rectangle{Min: s.At, Max: s.At.Add(s.Source.Size())}
}

// spriteAt is the sprite at src with its top left at x, y logical pixels.
func (a *Atlas) spriteAt(src image.Rectangle, x, y float64) Sprite {
	return Sprite{Source: src, At: image.Pt(int(math.Round(x*a.Scale)), int(math.Round(y*a.Scale)))}
}

// textSprites appends the lit characters of text on a display whose window's
// top left is at x, y.
func (a *Atlas) textSprites(out []Sprite, d display, glyphs map[rune]image.Rectangle, text string, x, y float64) []Sprite {
	i := 0
	for _, r := range text {
		if i == d.chars {
			break
		}
		if g, ok := glyphs[r]; ok {
			out = append(out, a.spriteAt(g, x+d.dotsLeft()+float64(i*charPitchDots)*d.pitch, y+d.dotsTop()))
		}
		i++
	}
	return out
}

// dialState is everything one dial shows. Two equal states draw the same
// pixels, which is how Canvas knows what to redraw.
type dialState struct {
	knob    int // index into Atlas.knobs
	ring    int // index into Atlas.rings
	readout string
}

// Panel is the dials of a list of controls.
type Panel struct {
	controls []Control
	atlas    *Atlas
}

// PanelNew is a panel of controls, the first Count of them.
func PanelNew(controls []Control) *Panel {
	if len(controls) > Count {
		controls = controls[:Count]
	}
	return &Panel{controls: controls}
}

// ScaleFor is the scale that fits the panel into size pixels.
func ScaleFor(size image.Point) float64 {
	return max(1e-3, min(float64(size.X)/Width, float64(size.Y)/Height))
}

// AtlasFor is the panel's atlas for a window of size pixels, built again
// only when the scale that fits it changes.
func (p *Panel) AtlasFor(size image.Point) *Atlas {
	if scale := ScaleFor(size); p.atlas == nil || p.atlas.Scale != scale {
		p.atlas = AtlasMake(scale, p.controls)
	}
	return p.atlas
}

func (p *Panel) dialStateAt(i int, seconds float64) dialState {
	c := p.controls[i]
	t := sweep(i, seconds)
	return dialState{
		knob:    int(math.Round(sweepDegrees * t)),
		ring:    int(math.Round(t * (leds - 1))),
		readout: readoutOf(c.Min + t*(c.Max-c.Min)),
	}
}

// dialOrigin is the top left of dial i's cell in logical pixels.
func dialOrigin(i int) (x, y float64) {
	return float64(i%Columns) * cellWidth, float64(i/Columns) * cellHeight
}

// dialBounds is dial i's cell in window pixels at the atlas's scale.
func (a *Atlas) dialBounds(i int) image.Rectangle {
	x, y := dialOrigin(i)
	s := a.Scale
	return image.Rect(int(math.Round(x*s)), int(math.Round(y*s)),
		int(math.Round((x+cellWidth)*s)), int(math.Round((y+cellHeight)*s)))
}

// dialSprites appends the sprites of dial i showing st, back to front.
func (p *Panel) dialSprites(out []Sprite, a *Atlas, i int, st dialState) []Sprite {
	x, y := dialOrigin(i)
	cx, cy := x+cellWidth/2, y+knobCenterY
	lx := cx - legendDisplay.width()/2
	out = append(out, a.spriteAt(a.legendWindow, lx, y+legendTop))
	out = a.textSprites(out, legendDisplay, a.legendGlyphs, p.controls[i].Legend, lx, y+legendTop)
	rx := cx - readoutDisplay.width()/2
	out = append(out, a.spriteAt(a.readoutWindow, rx, y+readoutTop))
	out = a.textSprites(out, readoutDisplay, a.readoutGlyphs, st.readout, rx, y+readoutTop)
	out = append(out, a.spriteAt(a.rings[st.ring], cx-ringSpriteSide/2, cy-ringSpriteSide/2))
	return append(out, a.spriteAt(a.knobs[st.knob], cx-knobSpriteSide/2, cy-knobSpriteSide/2))
}

// Layout appends to out every sprite of the panel as it is at seconds,
// fitted into size pixels, back to front, and returns it with the atlas the
// sprites are cut from. The panel's background, ColorBackground, goes under
// them.
func (p *Panel) Layout(out []Sprite, size image.Point, seconds float64) ([]Sprite, *Atlas) {
	a := p.AtlasFor(size)
	for i := range p.controls {
		out = p.dialSprites(out, a, i, p.dialStateAt(i, seconds))
	}
	return out, a
}
