package panelatlas

import (
	"image"
)

// Canvas is the panel composed on the CPU into an image, for a front end with
// no GPU API. It redraws only the dials whose state changed since the last
// frame, and says which rectangles those were, so a front end sends only them.
type Canvas struct {
	// Image is the window's pixels, premultiplied RGBA, opaque.
	Image   *image.RGBA
	panel   *Panel
	atlas   *Atlas
	shown   []dialState
	drawn   []bool
	sprites []Sprite
}

// CanvasNew is a canvas for p, empty until the first Draw.
func CanvasNew(p *Panel) *Canvas { return &Canvas{panel: p} }

// Draw brings Image up to the panel at seconds in a window of size pixels,
// and appends to changed the rectangles of Image it redrew.
func (c *Canvas) Draw(changed []image.Rectangle, size image.Point, seconds float64) []image.Rectangle {
	size = image.Pt(max(1, size.X), max(1, size.Y))
	a := c.panel.AtlasFor(size)
	whole := c.Image == nil || c.Image.Bounds().Size() != size || c.atlas != a
	if whole {
		c.Image = image.NewRGBA(image.Rectangle{Max: size})
		fill(c.Image, c.Image.Bounds())
		c.atlas = a
		c.shown = make([]dialState, len(c.panel.controls))
		c.drawn = make([]bool, len(c.panel.controls))
		changed = append(changed, c.Image.Bounds())
	}
	for i := range c.panel.controls {
		st := c.panel.dialStateAt(i, seconds)
		if c.drawn[i] && st == c.shown[i] {
			continue
		}
		cell := a.dialBounds(i).Intersect(c.Image.Bounds())
		fill(c.Image, cell)
		c.sprites = c.panel.dialSprites(c.sprites[:0], a, i, st)
		for _, s := range c.sprites {
			compose(c.Image, a.Image, s, cell)
		}
		c.shown[i], c.drawn[i] = st, true
		if !whole && !cell.Empty() {
			changed = append(changed, cell)
		}
	}
	return changed
}

// fill paints r of img the panel's background.
func fill(img *image.RGBA, r image.Rectangle) {
	r = r.Intersect(img.Bounds())
	if r.Empty() {
		return
	}
	bg := ColorBackground
	row := img.Pix[img.PixOffset(r.Min.X, r.Min.Y):img.PixOffset(r.Max.X, r.Min.Y)]
	for i := 0; i < len(row); i += 4 {
		row[i], row[i+1], row[i+2], row[i+3] = bg.R, bg.G, bg.B, 0xff
	}
	for y := r.Min.Y + 1; y < r.Max.Y; y++ {
		copy(img.Pix[img.PixOffset(r.Min.X, y):img.PixOffset(r.Max.X, y)], row)
	}
}

// Compose lays sprite s, cut from the atlas, over dst, inside clip: a CPU
// front end drawing sprites wherever it places them, as Canvas does dials.
func (a *Atlas) Compose(dst *image.RGBA, s Sprite, clip image.Rectangle) {
	compose(dst, a.Image, s, clip)
}

// compose lays sprite s, cut from atlas, over dst, inside clip. Both images
// are premultiplied, so a pixel is src + dst × (1 − src alpha).
func compose(dst, atlas *image.RGBA, s Sprite, clip image.Rectangle) {
	r := s.Bounds().Intersect(clip).Intersect(dst.Bounds())
	if r.Empty() {
		return
	}
	src := s.Source.Min.Add(r.Min.Sub(s.At))
	for y := range r.Dy() {
		d := dst.Pix[dst.PixOffset(r.Min.X, r.Min.Y+y):dst.PixOffset(r.Max.X, r.Min.Y+y)]
		o := atlas.PixOffset(src.X, src.Y+y)
		p := atlas.Pix[o : o+len(d)]
		for i := 0; i < len(d); i += 4 {
			switch sa := uint32(p[i+3]); sa {
			case 0:
			case 0xff:
				d[i], d[i+1], d[i+2], d[i+3] = p[i], p[i+1], p[i+2], 0xff
			default:
				k := 0xff - sa
				d[i], d[i+1] = p[i]+attenuate(d[i], k), p[i+1]+attenuate(d[i+1], k)
				d[i+2], d[i+3] = p[i+2]+attenuate(d[i+2], k), p[i+3]+attenuate(d[i+3], k)
			}
		}
	}
}

// attenuate is x × k / 255, rounded.
func attenuate(x uint8, k uint32) uint8 {
	return uint8((uint32(x)*k + 0x7f) / 0xff) //nolint:gosec // at most x, since k is at most 255
}
