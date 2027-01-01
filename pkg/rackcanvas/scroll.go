package rackcanvas

import "image"

// scrollShift brings the image to a view that differs from the one drawn
// only in where it is scrolled to, by moving the pixels already drawn and
// painting only what comes into view, rather than drawing it all again. It
// returns the rectangles it changed, and false when the view changed in
// more than that, which needs the whole image drawn.
func (c *Canvas) scrollShift(key viewKey) ([]image.Rectangle, bool) {
	old := c.drawnView
	moved := old
	moved.offset = key.offset
	if moved != key || !key.pageLook || old.size == (image.Point{}) || c.phone.on || c.overlaid() {
		return nil, false
	}
	d := image.Pt(key.offset[0]-old.offset[0], key.offset[1]-old.offset[1])
	r := c.content
	if d.X <= -r.Dx() || d.X >= r.Dx() || d.Y <= -r.Dy() || d.Y >= r.Dy() {
		return nil, false
	}
	shiftPixels(c.Image, r, d)
	c.drawnView = key
	// The outlines moved with the rest, and are put right where they went.
	c.drawnHover = c.drawnHover.Sub(d)
	c.drawnActive = c.drawnActive.Sub(d)
	c.found.drawn = c.found.drawn.Sub(d)
	var exposed []image.Rectangle
	switch {
	case d.Y > 0:
		exposed = append(exposed, image.Rect(r.Min.X, r.Max.Y-d.Y, r.Max.X, r.Max.Y))
	case d.Y < 0:
		exposed = append(exposed, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y-d.Y))
	}
	switch {
	case d.X > 0:
		exposed = append(exposed, image.Rect(r.Max.X-d.X, r.Min.Y, r.Max.X, r.Max.Y))
	case d.X < 0:
		exposed = append(exposed, image.Rect(r.Min.X, r.Min.Y, r.Min.X-d.X, r.Max.Y))
	}
	for _, e := range exposed {
		c.pageRepaint(e)
	}
	// The scrollbars' tracks, beside the content, are drawn again.
	if c.rack.Max.X > r.Max.X {
		fill(c.Image, image.Rect(r.Max.X, c.rack.Min.Y, c.rack.Max.X, c.rack.Max.Y), colorBackground)
	}
	if c.rack.Max.Y > r.Max.Y {
		fill(c.Image, image.Rect(c.rack.Min.X, r.Max.Y, c.rack.Max.X, c.rack.Max.Y), colorBackground)
	}
	c.drawScrollbars()
	return []image.Rectangle{c.rack}, true
}

// shiftPixels moves the pixels inside r of img by -d, as content scrolled
// by d moves; what comes in at the edges is left for the caller to paint.
func shiftPixels(img *image.RGBA, r image.Rectangle, d image.Point) {
	r = r.Intersect(img.Rect)
	w := r.Dx() - abs(d.X)
	if w <= 0 || abs(d.Y) >= r.Dy() {
		return
	}
	// Source and destination columns, inside r.
	sx, dx := r.Min.X, r.Min.X
	if d.X > 0 {
		sx += d.X
	} else {
		dx -= d.X
	}
	row := func(y int) {
		src := img.PixOffset(sx, y+d.Y)
		dst := img.PixOffset(dx, y)
		copy(img.Pix[dst:dst+4*w], img.Pix[src:src+4*w])
	}
	if d.Y > 0 {
		for y := r.Min.Y; y < r.Max.Y-d.Y; y++ {
			row(y)
		}
		return
	}
	for y := r.Max.Y - 1; y >= r.Min.Y-d.Y; y-- {
		row(y)
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
