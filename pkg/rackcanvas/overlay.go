package rackcanvas

import (
	"image"
	"slices"
)

// overlay is a picture over the rack and the model, as the menu and the rack editor are.
type overlay struct {
	area  image.Rectangle // what it covers, in Image
	scale float64
	img   *image.RGBA // area as last painted
	stale bool
	fresh bool // painted since it was last shown
}

// Float is such a picture and where it is, for a Floated chrome.
type Float struct {
	Image *image.RGBA
	At    image.Rectangle
}

// Floated is a Chrome that paints pictures over all its windows, which are over the rack's
// own, and has what the pointer does on them come back (ChromeEvent.Pointer).
type Floated interface {
	// FloatSet has floats shown, the last one on top, and no others.
	FloatSet(floats []Float)
}

// overlayPaint has paint paint o's area, if that is not as it was.
func (c *Canvas) overlayPaint(o *overlay, paint func()) {
	if o.img == nil || o.img.Rect != o.area {
		o.img, o.stale = image.NewRGBA(o.area), true
	}
	if !o.stale {
		return
	}
	o.stale, o.fresh = false, true
	img := c.Image
	c.Image = o.img
	paint()
	c.Image = img
}

// overlays are those that are up, the top one last.
func (c *Canvas) overlays() (up []*overlay) {
	if c.editor != nil {
		up = append(up, &c.editor.overlay)
	}
	if c.menu != nil {
		up = append(up, &c.menu.overlay)
	}
	return up
}

// overlaysDraw shows them over what was drawn, of which changed was new.
func (c *Canvas) overlaysDraw(changed []image.Rectangle) []image.Rectangle {
	if c.editor != nil {
		c.editorDraw()
	}
	if c.menu != nil {
		c.menuDraw()
	}
	up := c.overlays()
	if f, ok := c.chrome.(Floated); ok {
		c.overlaysFloat(f, up)
		return changed
	}
	for _, o := range up {
		if o.fresh {
			o.fresh = false
			changed = append(changed, o.area)
		}
		for _, r := range changed {
			imageCopy(c.Image, o.img, r.Intersect(o.area))
		}
	}
	return changed
}

// overlaysFloat gives those that are up to the chrome, if one of them is another.
func (c *Canvas) overlaysFloat(f Floated, up []*overlay) {
	fresh := len(up) != c.floating
	for _, o := range up {
		fresh, o.fresh = fresh || o.fresh, false
	}
	if !fresh {
		return
	}
	c.floating = len(up)
	floats := make([]Float, len(up))
	for i, o := range up {
		// A copy: the chrome draws it while this is painted again.
		floats[i] = Float{&image.RGBA{Pix: slices.Clone(o.img.Pix), Stride: o.img.Stride, Rect: o.img.Rect}, o.area}
	}
	f.FloatSet(floats)
}

// overlayGone is an overlay moved or closed: what was under it shows there again.
func (c *Canvas) overlayGone() {
	if _, ok := c.chrome.(Floated); !ok {
		c.drawnView = viewKey{}
	}
}

// overlaid reports whether one is part of Image, and would scroll with it.
func (c *Canvas) overlaid() bool {
	_, floated := c.chrome.(Floated)
	return !floated && (c.editor != nil || c.menu != nil)
}

// sceneCovers are the parts of the window where the model is not to be drawn over Image.
func (c *Canvas) sceneCovers() (at []image.Rectangle) {
	if c.overlaid() {
		for _, o := range c.overlays() {
			at = append(at, o.area)
		}
	}
	return at
}

// imageCopy puts r of src in dst.
func imageCopy(dst, src *image.RGBA, r image.Rectangle) {
	r = r.Intersect(dst.Rect).Intersect(src.Rect)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		copy(dst.Pix[dst.PixOffset(r.Min.X, y):dst.PixOffset(r.Max.X, y)], src.Pix[src.PixOffset(r.Min.X, y):])
	}
}
