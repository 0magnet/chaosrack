package rackhost

import (
	"math"
	"slices"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlhand"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// The outer knob of a cell of the View module's X, Y or Z, round its rate's, is
// the model's angle about that axis (pkg/attractor buildPanelKnobs).

// AngleKnob reports whether control id's knob has the model's angle round it.
func (r *Rack) AngleKnob(id string) bool {
	own, _ := layerFaceOf(id)
	return isRotationKnob(own)
}

// AngleGrab is a hand on the angle knob round id's: it holds the model, so the
// axis stops turning by itself.
func (r *Rack) AngleGrab(id string) error {
	if rate := attractor.AngleRate(bankFaceOf(id)); rate != "" {
		if r.angleRate(id) == nil {
			return nil
		}
		return r.Set(rate, "0")
	}
	if f := layerFaceAt(id); f != nil {
		return r.Set(f.of, "0")
	}
	if !isRotationKnob(id) {
		return nil
	}
	if id == rotationKnobs[1] {
		if err := r.setPlain("auto-rotate", "0"); err != nil {
			return err
		}
	}
	return r.Set(id, "0")
}

// AngleTurn turns the model by rad about the axis of the angle knob round id's.
func (r *Rack) AngleTurn(id string, rad float64) {
	own, inner := layerFaceOf(id)
	axis := slices.Index(rotationKnobs[:], own)
	if axis < 0 || !r.poweredNow() {
		return
	}
	if inner {
		r.mu.Lock()
		defer r.mu.Unlock()
		angle := attractor.InsideAngles[axis]
		at := controlhand.Circled(r.knob(angle)+rad/degree, -180, 180)
		_ = r.set(angle, strconv.FormatFloat(at, 'f', -1, 64)) //nolint:errcheck // within its range
		r.layerShow()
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

// The angles of the model inside another have their speed in their own cell
// (attractor/ratecell.go), turned by the cap of the knob and by the small one.

// AngleRate is the speed that the cap of control id's knob turns, or "".
func (r *Rack) AngleRate(id string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if c := r.angleRate(id); c != nil {
		return c.ID
	}
	return ""
}

// angleRate is the control of that speed, or nil. Called with r.mu held.
func (r *Rack) angleRate(id string) *racktui.Control {
	if i, ok := r.byID[attractor.AngleRate(bankFaceOf(id))]; ok {
		return &r.ctls[i]
	}
	return nil
}

// angleRateHand is a click on the ↺ of the speed c, or a notch of the wheel or a drag on
// its small knob. Called with r.mu held.
func (r *Rack) angleRateHand(c *racktui.Control, kind string, up bool) error {
	if kind == "click" {
		return r.reset(c)
	}
	k := controlhand.Knob{Lo: c.Min, Hi: c.Max, Step: c.Step}
	return r.set(c.ID, k.Text(k.Nudged(r.knob(c.ID), up, false)))
}

// angleRateFaceAt is the speed whose display the bank has a copy of at x, y, or "".
func (r *Rack) angleRateFaceAt(x, y float64) string {
	for _, mi := range r.paging.mirrors {
		it := r.pic.Items[mi.face]
		if it == nil || x < it.X || x > it.X+it.W || y < it.Y || y > it.Y+it.H {
			continue
		}
		for _, id := range slices.Concat(attractor.InsideRates[:], attractor.CubeCameraRates[:]) {
			if ro, ok := r.reads[id]; ok && ro.item == mi.of {
				return id
			}
		}
	}
	return ""
}

// insideAnglesTurn turns the angles of the model inside on by their speeds, unless PAUSE
// holds everything still. Called with r.mu held, once a frame.
func (r *Rack) insideAnglesTurn(seconds float64) {
	if r.value("pause-sw") == "1" {
		return
	}
	r.anglesAdvance(attractor.InsideAngles, attractor.InsideRates, seconds)
	if r.cubeCamera.LinkText(r.model(), r.knob) != "" { // it films
		r.anglesAdvance(attractor.CubeCameraAngles, attractor.CubeCameraRates, seconds)
	}
}

// anglesAdvance turns the angles ids on by seconds at rates.
func (r *Rack) anglesAdvance(ids, rates [3]string, seconds float64) {
	for i, rate := range rates {
		speed := r.number(rate)
		at, ok := r.byID[ids[i]]
		if speed == 0 || !ok {
			continue
		}
		c := &r.ctls[at]
		c.Value = strconv.FormatFloat(attractor.AngleTurned(r.knob(c.ID), speed, seconds), 'f', 3, 64)
		r.turn(c)
	}
}

// AngleRated reports whether id is the speed of such an angle.
func (r *Rack) AngleRated(id string) bool { return attractor.AngleRated(id) }
