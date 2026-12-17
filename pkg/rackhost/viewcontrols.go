package rackhost

import (
	"fmt"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// addViewControls adds the view's pose to the rack's controls, as the page
// offers it over its rack link (attractor.ViewControlsOf).
func (r *Rack) addViewControls() {
	infos := make([]controlspec.ControlInfo, len(r.ctls))
	for i, c := range r.ctls {
		infos[i] = c.ControlInfo
	}
	for _, c := range attractor.ViewControlsOf(attractor.ViewControlModuleOf(infos)) {
		if _, have := r.byID[c.ID]; have {
			continue
		}
		r.byID[c.ID] = len(r.ctls)
		r.ctls = append(r.ctls, racktui.Control{ControlInfo: c, Value: "0"})
	}
}

// viewControlSet sets a view control: an angle turns the model to it about
// that axis from the next scene on, and the face-on switch at 1 puts it
// face-on and still, its rate knobs and auto-rotate off. handled is false
// for any other id. Called with r.mu held.
func (r *Rack) viewControlSet(id, value string) (handled bool, err error) {
	if id == attractor.ViewFaceOnID {
		switch value {
		case "1", "true", "on":
			r.poseTo = &[3]float64{}
			for _, k := range rotationKnobs {
				if err := r.set(k, "0"); err != nil {
					return true, err
				}
			}
			return true, r.set("auto-rotate", "0")
		case "0", "false", "off":
			return true, nil
		}
		return true, fmt.Errorf("%s: a switch takes 1 or 0", id)
	}
	axis := attractor.ViewAngleAxis(id)
	if axis < 0 {
		return false, nil
	}
	rad, err := attractor.ViewAngleParse(value)
	if err != nil {
		return true, fmt.Errorf("%s: an angle takes a number of degrees", id)
	}
	a := r.viewAngle
	if r.poseTo != nil {
		a = *r.poseTo
	}
	a[axis] = rad
	r.poseTo = &a
	return true, nil
}

// viewControlsShow writes the pose's angles into the view controls of
// ctls, a copy of the rack's. Called with r.mu held.
func (r *Rack) viewControlsShow(ctls []racktui.Control) {
	a := r.viewAngle
	if r.poseTo != nil {
		a = *r.poseTo
	}
	for axis, id := range attractor.ViewAngleIDs {
		if i, ok := r.byID[id]; ok && i < len(ctls) {
			ctls[i].Value = attractor.ViewAngleText(a[axis])
		}
	}
}
