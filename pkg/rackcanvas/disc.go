package rackcanvas

import (
	"fmt"
	"image"
	"image/draw"
	"math"

	"github.com/0magnet/chaosrack/pkg/panelatlas"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// pageCenter is the middle of an item's box in the image's pixels, not
// rounded: the page places a part between two pixels as often as on one.
func (c *Canvas) pageCenter(it *rackpic.Item) (x, y float64) {
	return float64(c.rack.Min.X) + (it.X+it.W/2)*c.scale - c.offset[0],
		float64(c.rack.Min.Y) + (it.Y+it.H/2)*c.scale - c.offset[1]
}

// spritePhasesAt is how finely a sprite's middle is placed between pixels: less
// so where a pixel is small on the page, or every knob would need its own sprite.
func spritePhasesAt(scale float64) float64 {
	if scale >= 3 {
		return 1
	}
	return 8
}

// spritePlace is where a sprite side pixels square goes for its middle to
// be at cx, cy: its top left corner, and how far past it, under a pixel and
// in steps of 1/phases, the middle still is.
func spritePlace(cx, cy float64, side int, phases float64) (at image.Point, phaseX, phaseY float64) {
	place := func(v float64) (int, float64) {
		o := v - float64(side)/2
		f := math.Floor(o)
		p := math.Round((o-f)*phases) / phases
		if p >= 1 {
			f, p = f+1, 0
		}
		return int(f), p
	}
	x, px := place(cx)
	y, py := place(cy)
	return image.Pt(x, y), px, py
}

// spriteDraw lays sprite s over the image with its top left at at, inside clip.
func (c *Canvas) spriteDraw(s *image.RGBA, at image.Point, clip image.Rectangle) {
	vis := s.Rect.Add(at).Intersect(clip).Intersect(c.Image.Rect)
	if !vis.Empty() {
		draw.Draw(c.Image, vis, s, vis.Min.Sub(at), draw.Over)
	}
}

// pageDiscKey is a small disc's sprite: its size, colors and phase.
type pageDiscKey struct {
	d, scale           float64
	fill, glow, rim    int
	glowBlur, rimWidth float64
	phaseX, phaseY     float64
}

// pageDisc draws a small round item, a lamp or a ring's LED, as the page's
// style paints it: its fill, the rim inside its edge and the glow round
// it, centered where the page has it to an eighth of a pixel.
func (c *Canvas) pageDisc(it *rackpic.Item, clip image.Rectangle) {
	d := min(it.W, it.H)
	k := pageDiscKey{d: d, scale: c.scale, fill: *it.Fill, glow: -1, rim: -1}
	var shadows []string
	if it.Glow != nil && it.GlowBlur > 0 {
		k.glow, k.glowBlur = *it.Glow, it.GlowBlur
		shadows = append(shadows, fmt.Sprintf("%s 0px 0px %gpx 0px", cssRGB(k.glow), k.glowBlur))
	}
	if it.Rim != nil && it.RimWidth > 0 {
		k.rim, k.rimWidth = *it.Rim, it.RimWidth
		shadows = append(shadows, fmt.Sprintf("%s 0px 0px 0px %gpx inset", cssRGB(k.rim), k.rimWidth))
	}
	cx, cy := c.pageCenter(it)
	side := discSide(d, k.glowBlur, c.scale)
	at, px, py := spritePlace(cx, cy, side, spritePhasesAt(c.scale))
	k.phaseX, k.phaseY = px, py
	s, ok := c.discs[k]
	if !ok {
		round := panelatlas.Round{Diameter: d, BackgroundColor: cssRGB(k.fill)}
		for i, sh := range shadows {
			if i > 0 {
				round.BoxShadow += ", "
			}
			round.BoxShadow += sh
		}
		var err error
		if s, err = round.Draw(c.scale, px, py); err != nil {
			disc(c.Image, c.pageToDevice(it.X, it.Y, it.W, it.H), rackpic.RGB(k.fill), clip)
			return
		}
		if c.discs == nil {
			c.discs = map[pageDiscKey]*image.RGBA{}
		}
		c.discs[k] = s
	}
	c.spriteDraw(s, at, clip)
}

// discSide is the side of the sprite panelatlas.Round draws a disc d across
// in, with a glow blurred blur round it, at scale.
func discSide(d, blur, scale float64) int {
	return int(math.Ceil((d+2*blur)*scale)) + 2
}

// cssRGB is a 0xRRGGBB color as CSS writes it.
func cssRGB(v int) string {
	c := rackpic.RGB(v)
	return fmt.Sprintf("rgb(%d, %d, %d)", c.R, c.G, c.B)
}

// pageGlowPad is how far past its box an item's glow reaches, in the
// image's pixels: three deviations of its blur.
func (c *Canvas) pageGlowPad(it *rackpic.Item) int {
	if it.Glow == nil || it.GlowBlur <= 0 {
		return 0
	}
	return int(math.Ceil(1.5*it.GlowBlur*c.scale)) + 1
}

// pageStripes draws an item's rules across its box (rackpic.Item.Stripes):
// each band every period, from the box's left edge, down the whole box.
func (c *Canvas) pageStripes(it *rackpic.Item, r, clip image.Rectangle) {
	st := it.Stripes
	if len(st) < 4 || st[0] <= 0 {
		return
	}
	period := st[0]
	left := float64(c.rack.Min.X) + it.X*c.scale - c.offset[0]
	right := left + it.W*c.scale
	// A band is whole pixels wide, those whose middles it has, as a browser draws it.
	at := func(x float64) int { return int(math.Ceil(x - 0.5)) }
	for b := 1; b+2 < len(st); b += 3 {
		from, to, col := st[b], st[b+1], rackpic.RGB(int(st[b+2]))
		for k := math.Floor(-to / period); ; k++ {
			x0 := left + (from+k*period)*c.scale
			x1 := left + (to+k*period)*c.scale
			if x0 >= right {
				break
			}
			if x1 <= left {
				continue
			}
			first, wide := at(max(x0, left)), max(1, int(math.Round(x1-x0)))
			fill(c.Image, image.Rect(first, r.Min.Y, min(first+wide, at(right)), r.Max.Y).Intersect(clip), col)
		}
	}
}
