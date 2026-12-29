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
	return attractor.KnobHand(id, ring, k)
}

// held is v where control id over lo..hi can be: in its range, or where its laps go.
func (r *Rack) held(id string, lo, hi, v float64) float64 {
	if rg, ok := r.rings[id]; ok {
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
	for id, ro := range r.reads {
		c := &r.ctls[r.byID[id]]
		if c.IsSelect || c.IsSwitch || c.IsText || c.Max <= c.Min || ro.item >= len(r.pic.Items) {
			continue
		}
		if _, shown := r.pic.Ctls[id]; !shown {
			continue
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
