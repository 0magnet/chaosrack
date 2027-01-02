package rackhost

import (
	"strconv"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// insideHanded does kind at x, y of a scene w by h to the model inside, where LAYER gives
// it the hand, and reports whether it did.
func (r *Rack) insideHanded(w, h int, x, y float64, kind string, delta float64) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	press, on := attractor.VideoPressed{}, false
	if kind == "down" {
		press, on = r.videoChannelPressed(w, h, x, y)
	}
	n := &r.videoIn.inside
	if w <= 0 || h <= 0 || !attractor.InsideHanded(r.model(), n.on, r.value(attractor.InsideLayer)) {
		return false
	}
	view, outer, turn := r.insideHandView(), r.insideOuter(), r.insideTurn
	switch kind {
	case "down", "pan-begin":
		n.hand.Begin(view, x, y, float64(w), float64(h))
		if on {
			n.hand.Onto(press)
		}
		n.held = true
	case "move":
		if n.held {
			for i, deg := range n.hand.Turned(view, n.model, outer, x, y) {
				turn(attractor.InsideAngles[i], deg)
			}
		}
	case "move-shift", "pan":
		if n.held {
			place := n.hand.Moved(view, n.model, outer, x, y, float64(h))
			turn(attractor.InsidePosX, place[0])
			turn(attractor.InsidePosY, place[1])
		}
	case "up", "up-shift":
		n.held = false
	case "wheel":
		turn(attractor.InsideSize, n.hand.Zoomed(view.Size, delta*zoomPerPixel))
	default:
		return false
	}
	return true
}

// insideHandView is the view as the knobs stand, with nothing a route adds. Called with
// r.mu held.
func (r *Rack) insideHandView() attractor.InsideView {
	return attractor.InsideViewOf(func(id string) float64 {
		if _, ok := r.byID[id]; !ok {
			return 0
		}
		return r.knob(id)
	}, r.value(attractor.InsideFrame))
}

// insideTurn turns knob id of the Inside module to v. Called with r.mu held.
func (r *Rack) insideTurn(id string, v float64) {
	if _, ok := r.byID[id]; ok {
		_ = r.set(id, strconv.FormatFloat(v, 'f', -1, 64)) //nolint:errcheck // within its range
	}
}

// insideOuter is how what shows the model inside is turned. Called with r.mu held.
func (r *Rack) insideOuter() attractor.Turn {
	switch {
	case attractor.InsideContains(r.model(), r.value("spect-fill") == "1", r.number):
		return r.cubeCamera.Turn(r.model(), r.number, attractor.Turn(poseOf(r.viewAngle)), r.cubeCameraSet)
	case r.ruttBehindNow() && attractor.InsideContains("ruttetra", false, r.number):
		pose, _ := attractor.OpeningPose("ruttetra", false)
		return attractor.TurnOf(pose)
	}
	return attractor.Turn(poseOf([3]float64{}))
}
