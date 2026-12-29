package rackhost

import (
	"math"
	"slices"
)

// The outer knob of a cell of the View module's X, Y or Z, round its rate's, is
// the model's angle about that axis (pkg/attractor buildPanelKnobs).

// AngleKnob reports whether control id's knob has the model's angle round it.
func (r *Rack) AngleKnob(id string) bool { return isRotationKnob(id) }

// AngleGrab is a hand on the angle knob round id's: it holds the model, so the
// axis stops turning by itself.
func (r *Rack) AngleGrab(id string) error {
	if !isRotationKnob(id) {
		return nil
	}
	if id == rotationKnobs[1] {
		if err := r.Set("auto-rotate", "0"); err != nil {
			return err
		}
	}
	return r.Set(id, "0")
}

// AngleTurn turns the model by rad about the axis of the angle knob round id's.
func (r *Rack) AngleTurn(id string, rad float64) {
	axis := slices.Index(rotationKnobs[:], id)
	if axis < 0 || !r.poweredNow() {
		return
	}
	s := &r.scene
	s.mu.Lock()
	defer s.mu.Unlock()
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.poseTo != nil { // asked for since the last frame
		s.angle, r.poseTo = *r.poseTo, nil
	}
	s.angle[axis] = math.Mod(s.angle[axis]+rad, 2*math.Pi)
	s.turned = true
	r.showAngles(s.angle)
}
