package rackhost

import (
	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// bandsKey is the Rubber Bands, whose dots a hand on the scene drags, as the
// page's beadGrab does.
const bandsKey = "bands"

// bandsReach is how far from a dot a press still takes it, as a share of the
// scene's height: a finger's width on a small one.
const bandsReach = 0.05

// bandsDots are the dots a hand may take.
type bandsDots interface {
	BeadsShown() [][3]float64
	Drag(i int, p [3]float64)
	Drop()
}

// bandsDrag is the scene the dots were last drawn in, and the dot in hand.
type bandsDrag struct {
	key   string // the model it is
	view  rasterview.View
	w, h  int // 0 while the dots are not on show, or are in a grid
	reach float64
	held  bool
	dot   int
	near  float64 // how far toward the viewer the dot was taken, which it keeps
}

// drawn notes that the scene is model key's under o, in so many cells and
// maybe by the Lattice.
func (d *bandsDrag) drawn(key string, cells int, inLat bool, o attractor.DrawOptions) {
	d.w, d.h = 0, 0
	d.key = key
	if cells <= 1 && !inLat && len(o.Fit) > 0 {
		d.view, d.w, d.h = o.View, o.Width, o.Height
		d.reach = farthest(o.Fit, attractor.BoundsMid(o.Fit))
	}
}

// bandsPointer has a hand at x, y of a w by h scene take a dot, move it or
// leave it, and reports whether that is all the hand does. Called with s.mu
// held.
func (r *Rack) bandsPointer(w, h int, x, y float64, kind string) bool {
	d := &r.scene.bands
	if d.key != bandsKey || d.w == 0 && !d.held || w <= 0 || h <= 0 {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	dots, ok := r.analyzers.figures[bandsKey].fig.(bandsDots)
	if !ok {
		return false
	}
	px, py := x/float64(w)*float64(d.w), y/float64(h)*float64(d.h)
	switch kind {
	case "down":
		d.held = false
		aspect := d.view.PixelAspect
		if aspect <= 0 {
			aspect = 1
		}
		best := bandsReach * float64(d.h)
		best *= best
		for i, p := range dots.BeadsShown() {
			sx, sy, near := d.view.PointPlace(p, d.w, d.h, d.reach)
			dx, dy := (sx-px)*aspect, sy-py
			if far := dx*dx + dy*dy; far < best {
				best, d.held, d.dot, d.near = far, true, i, near
			}
		}
	case "move":
		if d.held && d.w > 0 {
			dots.Drag(d.dot, d.view.PointAt(px, py, d.near, d.w, d.h, d.reach))
		}
	case "up", "up-shift":
		if d.held {
			d.held = false
			dots.Drop()
			return true
		}
	}
	return d.held
}
