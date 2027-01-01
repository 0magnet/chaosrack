package rackhost

import (
	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlhand"
)

// KnobHand is k, control id's knob, with the rest of how it answers a hand: the
// page's fine cap, laps, detents and OFF, which the picture marks.
func (r *Rack) KnobHand(id string, k controlhand.Knob) controlhand.Knob {
	r.mu.Lock()
	defer r.mu.Unlock()
	// The step now: a front end's own copy is a moment old.
	if i, ok := r.byID[id]; ok && r.ctls[i].Step > 0 {
		k.Step = r.ctls[i].Step
	}
	if box, ok := r.pic.Ctls[id]; ok {
		for _, it := range r.pic.Items {
			if it != nil && it.Mark == "fine" && inside(it, box) {
				k.FineCap = true
				break
			}
		}
	}
	var ring attractor.RingSpec
	if rg, ok := r.rings[id]; ok {
		ring = rg.spec
	}
	return attractor.KnobHand(knobKind(id), ring, k)
}

// held is v where control id over lo..hi can be: in its range, or where its laps go.
func (r *Rack) held(id string, lo, hi, v float64) float64 {
	if attractor.AngleRate(bankFaceOf(id)) != "" {
		if v == hi {
			return v // as an older link may have it
		}
		return controlhand.Circled(v, lo, hi)
	}
	if top, ok := attractor.KnobTop(id); ok {
		hi = top
	} else if rg, ok := r.ringOf(id); ok {
		if l, h, laps := rg.spec.Domain(); laps {
			lo, hi = l, h
		}
	}
	return min(max(v, lo), hi)
}

// ReadoutAt is the dial whose display is at x, y of the picture and the step it
// was built with, which a notch of the wheel there moves it by, whatever its
// step knob says.
func (r *Rack) ReadoutAt(x, y float64) (id string, step float64, ok bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	x, y = r.stand.catalogPoint(x, y)
	if id := r.angleRateFaceAt(x, y); id != "" {
		return id, r.ctls[r.byID[id]].Step, true
	}
	for id, ro := range r.reads {
		c := &r.ctls[r.byID[id]]
		if c.IsSelect || c.IsSwitch || c.IsText || c.Max <= c.Min || ro.item >= len(r.pic.Items) {
			continue
		}
		if _, shown := r.pic.Ctls[id]; !shown {
			if _, shown = r.pic.Ctls[id+layerFaceMark]; !shown {
				continue
			}
			id += layerFaceMark
		}
		it := r.pic.Items[ro.item]
		if it == nil || x < it.X || x > it.X+it.W || y < it.Y || y > it.Y+it.H {
			continue
		}
		if step, ok = r.stepBase(id); ok {
			return id, step, true
		}
	}
	return "", 0, false
}

// SelectorDisplay is where the display of selector id is in the picture. Two
// selectors in one cell have one each, and it may be beside its selector's box.
func (r *Rack) SelectorDisplay(id string) (box [4]float64, ok bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if box, ok = r.selectorDisplay(id); !ok {
		return box, false
	}
	return r.stand.box(box)
}

// SelectorDisplayAt is the selector whose display is at x, y of the picture.
func (r *Rack) SelectorDisplayAt(x, y float64) (id string, ok bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	x, y = r.stand.catalogPoint(x, y)
	for id := range r.reads {
		if b, ok := r.selectorDisplay(id); ok && x >= b[0] && x <= b[0]+b[2] && y >= b[1] && y <= b[1]+b[3] {
			return id, true
		}
	}
	return "", false
}

func (r *Rack) selectorDisplay(id string) (box [4]float64, ok bool) {
	ro, read := r.reads[id]
	if _, shown := r.pic.Ctls[id]; !read || !shown || !r.ctls[r.byID[id]].IsSelect || ro.item >= len(r.pic.Items) {
		return box, false
	}
	it := r.pic.Items[ro.item]
	if it == nil || it.DotChars == 0 || it.Vertical != 0 {
		return box, false
	}
	return [4]float64{it.X, it.Y, it.W, it.H}, true
}
