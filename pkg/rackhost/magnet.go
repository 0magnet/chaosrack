package rackhost

import (
	"strconv"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// The Magnet by hand, natively: a press on the Video bay's monitor and a drag take it
// along, while it has any strength.

// ScreenHeld reports whether the screen that is this item of the panel's picture takes a
// hand now (rackcanvas.ScreenHolder).
func (r *Rack) ScreenHeld(item int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return item == r.magnetScreen() && r.number(attractor.MagnetStrength) != 0 && r.value(attractor.VideoMonitor) != "0" && r.camFrame() != nil ||
		r.screenTurns(item) != attractor.ScreenTurnsNothing
}

// magnetScreen is the monitor's item, or -1. Called with r.mu held.
func (r *Rack) magnetScreen() int {
	for i, c := range r.canvasesOf() {
		if c.kind == canvasModule && c.id == attractor.VideoScreen {
			return i
		}
	}
	return -1
}

// magnetAct is what a hand at x and y of the panel's picture does to the magnet, and
// whether it is one that does. Called with r.mu held.
func (r *Rack) magnetAct(x, y float64, kind string) (sets [][2]string, taken bool) {
	held := r.cam.magnetHeld
	r.cam.magnetHeld = false
	switch {
	case kind == "release":
		return nil, held
	case kind == "drag" && !held, kind == "wheel":
		return nil, false
	}
	item, f := r.magnetScreen(), r.camFrame()
	if item < 0 || f == nil || r.number(attractor.MagnetStrength) == 0 || r.value(attractor.VideoMonitor) == "0" {
		return nil, false
	}
	it := r.pic.Items[item]
	at, on := attractor.MagnetHand(x-it.X, y-it.Y, it.W, it.H, float64(f.W), float64(f.H))
	if kind == "click" && (!on || x < it.X || y < it.Y || x > it.X+it.W || y > it.Y+it.H) {
		return nil, false
	}
	r.cam.magnetHeld = true
	return [][2]string{
		{attractor.MagnetX, strconv.FormatFloat(at[0], 'f', -1, 64)},
		{attractor.MagnetY, strconv.FormatFloat(at[1], 'f', -1, 64)},
	}, true
}
