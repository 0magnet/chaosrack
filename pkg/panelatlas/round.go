package panelatlas

import (
	"image"
	"math"
)

// Round is a round part of the page (border-radius 50%), a knob's cap say,
// as its computed style paints it. Lengths are CSS pixels and colors and
// images are the computed values' text.
type Round struct {
	Diameter        float64 // the border box
	Border          float64
	BorderColor     string
	BackgroundColor string
	BackgroundImage string
	BoxShadow       string
}

// roundGrid is a square of device pixels a sprite is composed in, with the
// CSS-to-device scale. The part's center is the middle, moved right and down
// by a phase of under a pixel, so a part the page puts between two device
// pixels is drawn there and not rounded to one of them.
type roundGrid struct {
	side           int
	scale          float64
	phaseX, phaseY float64
}

// center is the part's center in device pixels.
func (g roundGrid) center() (x, y float64) {
	return float64(g.side)/2 + g.phaseX, float64(g.side)/2 + g.phaseY
}

// discCoverage is how much of each pixel a circle of radius r CSS pixels
// covers, its center offX, offY CSS pixels off the part's.
func (g roundGrid) discCoverage(r, offX, offY float64) []float64 {
	out := make([]float64, g.side*g.side)
	cx, cy := g.center()
	rd := r * g.scale
	ox, oy := cx+offX*g.scale, cy+offY*g.scale
	// A pixel well inside the circle or well outside it needs no square root.
	inside, outside := max(0, rd-0.5-1e-6), rd+0.5+1e-6
	inside, outside = inside*inside, outside*outside
	for y := range g.side {
		dy := float64(y) + 0.5 - oy
		for x := range g.side {
			dx := float64(x) + 0.5 - ox
			switch q := dx*dx + dy*dy; {
			case q < inside:
				out[y*g.side+x] = 1
			case q < outside:
				out[y*g.side+x] = max(0, min(1, rd-math.Hypot(dx, dy)+0.5))
			}
		}
	}
	return out
}

// blurred is m under a Gaussian blur of a CSS blur radius, whose standard
// deviation is half of it (CSS Backgrounds 3 §7.2). Past the grid's edge m
// is taken to go on as its edge pixels are.
func (g roundGrid) blurred(m []float64, blurCSS float64) []float64 {
	return gaussianBlur(m, g.side, g.side, blurCSS/2*g.scale)
}

// paintLayer lays color, scaled by mask, over dst.
func paintLayer(dst []premul, mask []float64, c premul) {
	for i, m := range mask {
		if m <= 0 {
			continue
		}
		dst[i] = dst[i].over(premul{c.r * m, c.g * m, c.b * m, c.a * m})
	}
}

// image is the composed pixels as an RGBA image.
func (g roundGrid) image(px []premul) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, g.side, g.side))
	to8 := func(v float64) uint8 { return uint8(max(0, min(1, v))*255 + 0.5) }
	for i, p := range px {
		img.Pix[4*i] = to8(p.r)
		img.Pix[4*i+1] = to8(p.g)
		img.Pix[4*i+2] = to8(p.b)
		img.Pix[4*i+3] = to8(p.a)
	}
	return img
}

// roundGridFor is a grid holding a part of diameter d with reach CSS pixels
// of shadow round it, at scale, with a pixel to spare.
func roundGridFor(d, reach, scale, phaseX, phaseY float64) roundGrid {
	return roundGrid{side: int(math.Ceil((d+2*reach)*scale)) + 2, scale: scale, phaseX: phaseX, phaseY: phaseY}
}

// shadowReach is how far past the part its outer shadows go, in CSS pixels.
func shadowReach(shadows []boxShadow) float64 {
	reach := 0.0
	for _, s := range shadows {
		if !s.inset {
			reach = max(reach, math.Max(math.Abs(s.x), math.Abs(s.y))+s.spread+s.blur)
		}
	}
	return reach
}

// Side is how many pixels wide and high Draw's sprite is at scale, whatever
// the phase.
func (r Round) Side(scale float64) (int, error) {
	shadows, err := boxShadowParse(r.BoxShadow)
	if err != nil {
		return 0, err
	}
	return roundGridFor(r.Diameter, shadowReach(shadows), scale, 0, 0).side, nil
}

// Draw paints the part at scale device pixels to a CSS pixel, centered in a
// square sprite, in the order CSS Backgrounds 3 §7.1 gives: the outer
// shadows, the background color and image clipped to the border box, the
// inset shadows clipped to the padding box, then the border. The part's
// center is phaseX, phaseY device pixels right of and below the sprite's middle.
func (r Round) Draw(scale, phaseX, phaseY float64) (*image.RGBA, error) {
	shadows, err := boxShadowParse(r.BoxShadow)
	if err != nil {
		return nil, err
	}
	var bgColor premul
	if r.BackgroundColor != "" {
		if bgColor, err = cssColorParse(r.BackgroundColor); err != nil {
			return nil, err
		}
	}
	var bg *gradient
	if r.BackgroundImage != "" && r.BackgroundImage != "none" {
		if bg, err = gradientParse(r.BackgroundImage); err != nil {
			return nil, err
		}
	}
	var borderColor premul
	if r.Border > 0 {
		if borderColor, err = cssColorParse(r.BorderColor); err != nil {
			return nil, err
		}
	}
	g := roundGridFor(r.Diameter, shadowReach(shadows), scale, phaseX, phaseY)
	outerR := r.Diameter / 2
	innerR := max(0, outerR-r.Border)
	px := make([]premul, g.side*g.side)
	outer := g.discCoverage(outerR, 0, 0)
	inner := g.discCoverage(innerR, 0, 0)
	for i := len(shadows) - 1; i >= 0; i-- {
		s := shadows[i]
		if s.inset {
			continue
		}
		m := g.blurred(g.discCoverage(max(0, outerR+s.spread), s.x, s.y), s.blur)
		for j := range m {
			m[j] *= 1 - outer[j]
		}
		paintLayer(px, m, s.color)
	}
	if bgColor.a > 0 {
		paintLayer(px, outer, bgColor)
	}
	if bg != nil {
		box := bg.layout(2*innerR, 2*innerR)
		r.paintImage(px, g, outer, box, innerR)
	}
	for i := len(shadows) - 1; i >= 0; i-- {
		s := shadows[i]
		if !s.inset {
			continue
		}
		shape := g.discCoverage(max(0, innerR-s.spread), s.x, s.y)
		for j := range shape {
			shape[j] = 1 - shape[j]
		}
		m := g.blurred(shape, s.blur)
		for j := range m {
			m[j] *= inner[j]
		}
		paintLayer(px, m, s.color)
	}
	if r.Border > 0 {
		ring := make([]float64, len(outer))
		for j := range ring {
			ring[j] = max(0, outer[j]-inner[j])
		}
		paintLayer(px, ring, borderColor)
	}
	return g.image(px), nil
}

// paintImage lays the background gradient over px inside the border box. The
// gradient is laid out on the padding box (background-origin) and sampled
// spriteSamples by spriteSamples times a pixel, so a fine stripe averages as
// the browser's does.
func (r Round) paintImage(px []premul, g roundGrid, clip []float64, box *gradientBox, innerR float64) {
	cx, cy := g.center()
	const n = spriteSamples * spriteSamples
	for y := range g.side {
		for x := range g.side {
			i := y*g.side + x
			if clip[i] <= 0 {
				continue
			}
			px0, py0 := (float64(x)+0.5-cx)/g.scale+innerR, (float64(y)+0.5-cy)/g.scale+innerR
			if box.even(px0, py0, 1/g.scale) {
				p, m := box.colorAt(px0, py0), clip[i]
				px[i] = px[i].over(premul{p.r * m, p.g * m, p.b * m, p.a * m})
				continue
			}
			var sum premul
			for sy := range spriteSamples {
				for sx := range spriteSamples {
					ux := (float64(x)+(float64(sx)+0.5)/spriteSamples-cx)/g.scale + innerR
					uy := (float64(y)+(float64(sy)+0.5)/spriteSamples-cy)/g.scale + innerR
					p := box.colorAt(ux, uy)
					sum = premul{sum.r + p.r, sum.g + p.g, sum.b + p.b, sum.a + p.a}
				}
			}
			m := clip[i] / n
			px[i] = px[i].over(premul{sum.r * m, sum.g * m, sum.b * m, sum.a * m})
		}
	}
}

// LED is an LED of a dial's ring, a dot the page paints with
// border-radius 50% (panel.css, "THE LED RING"): dark, its background with an
// inset band of Band CSS pixels, or lit, its background with a glow of
// GlowBlur round it. Colors vary from dial to dial, so it is drawn as white
// masks for a GPU to tint.
type LED struct {
	Diameter float64
	Band     float64
	GlowBlur float64
}

// LEDMasks is an LED's three masks: the dot, its inset band and its glow,
// each the same square with the dot's center at the same place.
type LEDMasks struct {
	Dot, Band, Glow *image.RGBA
}

// Draw paints the masks at scale device pixels to a CSS pixel, the dot's
// center phaseX, phaseY device pixels right of and below their middle.
func (l LED) Draw(scale, phaseX, phaseY float64) LEDMasks {
	g := roundGridFor(l.Diameter, l.GlowBlur, scale, phaseX, phaseY)
	r := l.Diameter / 2
	dot := g.discCoverage(r, 0, 0)
	band := g.discCoverage(max(0, r-l.Band), 0, 0)
	for i := range band {
		band[i] = dot[i] * (1 - band[i])
	}
	glow := g.blurred(append([]float64(nil), dot...), l.GlowBlur)
	for i := range glow {
		glow[i] *= 1 - dot[i]
	}
	white := func(m []float64) *image.RGBA {
		px := make([]premul, len(m))
		for i, v := range m {
			px[i] = premul{v, v, v, v}
		}
		return g.image(px)
	}
	return LEDMasks{Dot: white(dot), Band: white(band), Glow: white(glow)}
}

// sheetWidth is how wide a Sheet's image is.
const sheetWidth = 1024

// Sheet is an atlas of the page's own parts, each drawn once at a device
// scale and packed beside the others, the one texture a GPU layer draws the
// panel's parts from.
type Sheet struct {
	// Image is the sprites, premultiplied RGBA, as tall as they need.
	Image *image.RGBA
	shelf shelf
}

// SheetNew is an empty sheet.
func SheetNew() *Sheet {
	return &Sheet{Image: image.NewRGBA(image.Rect(0, 0, sheetWidth, 64)), shelf: shelf{width: sheetWidth}}
}

// Add copies sprite into the sheet and says where it went.
func (s *Sheet) Add(sprite *image.RGBA) image.Rectangle {
	size := sprite.Bounds().Size()
	r := s.shelf.alloc(size)
	s.Image = imageGrownTo(s.Image, r.Max.Y)
	for y := range size.Y {
		src := sprite.Pix[y*sprite.Stride : y*sprite.Stride+4*size.X]
		copy(s.Image.Pix[s.Image.PixOffset(r.Min.X, r.Min.Y+y):], src)
	}
	return r
}

// Height is how many rows of Image the sprites use.
func (s *Sheet) Height() int { return s.shelf.rowBottom }
