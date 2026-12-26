// Package hopf draws rings of the Hopf fibration, which fill space so that
// any two of them are linked once, each as the path of a beam.
package hopf

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/harmony"
)

const (
	// Extent is half the side of the picture.
	Extent = 3.0
	// CountMax is the most of a Rings' Count.
	CountMax = 48
	// ToriMax is the most of its Tori.
	ToriMax = 3
	// LatitudeMax is how far from the middle its Latitude goes, in degrees.
	LatitudeMax = 60
)

// Ring is one ring, as the place on a globe it belongs to, in parts of a turn
// round and up from the equator.
type Ring struct{ Longitude, Latitude float64 }

// At is where the ring is, part of the way round it: on the sphere in four
// dimensions, turned there by turn, and seen from its pole in three. Up is the
// second number. It is far away near the pole, and at none in it.
func (r Ring) At(part, turn float64) beampath.Point {
	sin, cos := math.Sincos(math.Pi * (0.25 + r.Latitude))
	b, a := math.Sincos(2 * math.Pi * (part + r.Longitude))
	d, c := math.Sincos(2 * math.Pi * part)
	a, b, c, d = cos*a, cos*b, sin*c, sin*d
	s, k := math.Sincos(2 * math.Pi * turn)
	a, d = k*a-s*d, s*a+k*d
	near := 1 / max(1-d, 1e-12)
	return beampath.Point{near * a, near * c, -near * b}
}

// Rings are rings of the fibration at a panel's knobs.
type Rings struct {
	Listener *harmony.Listener
	Count    int     // how many on a torus
	Latitude float64 // the torus's, in degrees
	Tori     int     // how many tori, one in another
	Turn     float64 // in four dimensions, in degrees
	Picked   int     // the ring heard, from 1, or 0 for all

	beampath.Fitting[float64] // the scale

	made  ringsMade
	rings []Ring
	cycle beampath.Cycle
	heard float64
}

type ringsMade struct {
	count, tori, picked int
	latitude, turn      float64
}

// NewRings is a Rings that has heard nothing.
func NewRings() *Rings {
	return &Rings{Listener: harmony.NewListener(), Count: 24, Tori: 1, Picked: 1}
}

// Hear takes the next samples of the signal, rate a second.
func (r *Rings) Hear(x []float32, rate int) { r.Listener.Hear(x, rate) }

// Press tells it which of the rack's keys are down (harmony.Listener).
func (r *Rings) Press(held, struck []int) { r.Listener.Press(held, struck) }

// Reach is how far the figure goes from its middle.
func (r *Rings) Reach() float64 { return Extent }

// Advance moves the notes' light on dt seconds.
func (r *Rings) Advance(dt float64) {
	r.lay()
	if dt <= 0 {
		return
	}
	r.Listener.Advance(min(dt, 0.25))
	r.heard = 0
	for _, l := range r.Listener.Level {
		r.heard = max(r.heard, l)
	}
}

const (
	// ringSteps is how many pieces a ring is drawn in.
	ringSteps = 144
	// farMost is how far from the middle a ring is followed.
	farMost = 4.5
	// toriApart is how far apart the tori are, in degrees of latitude.
	toriApart = 30
	// latitudeEdge keeps the outer ones off the poles.
	latitudeEdge = 75
)

// lay lays the rings out, if a knob has moved.
func (r *Rings) lay() {
	now := ringsMade{
		min(max(r.Count, 1), CountMax), min(max(r.Tori, 1), ToriMax), 0,
		min(max(r.Latitude, -LatitudeMax), LatitudeMax), r.Turn,
	}
	now.picked = min(max(r.Picked, 0), now.count*now.tori)
	if now == r.made {
		return
	}
	r.made = now
	r.rings = r.rings[:0]
	for t := range now.tori {
		latitude := now.latitude + toriApart*(float64(t)-float64(now.tori-1)/2)
		latitude = min(max(latitude, -latitudeEdge), latitudeEdge)
		for i := range now.count {
			r.rings = append(r.rings, Ring{float64(i) / float64(now.count), latitude / 360})
		}
	}
	r.cycle = r.sound()
}

// scale fits the picture to the rings.
func (r *Rings) scale() float64 {
	far := 0.0
	for _, ring := range r.rings {
		for k := range ringSteps {
			far = max(far, length(ring.At(float64(k)/ringSteps, r.made.turn/360)))
		}
	}
	return 0.95 * Extent / min(far, farMost)
}

func length(p beampath.Point) float64 { return math.Sqrt(p[0]*p[0] + p[1]*p[1] + p[2]*p[2]) }

// LinkCount is how many pairs of rings there are, all of them linked.
func (r *Rings) LinkCount() int {
	r.lay()
	return len(r.rings) * (len(r.rings) - 1) / 2
}

// The lights.
const (
	restLight   = 0.85
	pickedLight = 1.6
	underNote   = 0.5
	noteLight   = 1.9
)

// lit is how much the notes light each ring: a note's place in the octave is
// the ring's round the torus, and its octave says which torus.
func (r *Rings) lit() []float64 {
	out := make([]float64, len(r.rings))
	ring := func(class, torus int) *float64 {
		at := int(math.Round(float64(class*r.made.count)/harmony.Classes)) % r.made.count
		return &out[torus*r.made.count+at]
	}
	if r.made.tori == 1 {
		for class, l := range r.Listener.Level {
			to := ring(class, 0)
			*to = max(*to, l)
		}
		return out
	}
	for key, l := range r.Listener.Keys {
		to := ring(key%harmony.Classes, key/harmony.Classes%r.made.tori)
		*to = max(*to, l)
	}
	return out
}

// Beam puts the rings now in path.
func (r *Rings) Beam(path *beampath.Path) {
	r.lay()
	path.Reset()
	lit := r.lit()
	scale := r.Held(nil, r.scale)
	for i, ring := range r.rings {
		light := restLight
		if i == r.made.picked-1 {
			light = pickedLight
		}
		light += (underNote-light)*r.heard + noteLight*lit[i]
		hue := 0.03 + 0.85*ring.Longitude
		drawing := false
		for k := range ringSteps + 1 {
			at := ring.At(float64(k%ringSteps)/ringSteps, r.made.turn/360)
			far := length(at) / farMost
			if far > 1 {
				drawing = false
				continue
			}
			for a := range at {
				at[a] *= scale
			}
			// It goes dark toward where it is no longer followed.
			now := light * min((1-far)/0.25, 1)
			if !drawing {
				path.Begin(at, hue, now)
				drawing = true
			}
			path.To(at, hue, now)
		}
	}
}

// The sound.
const (
	// roundHz is how often a second it goes round a ring at SPD 0.
	roundHz = 440
	// roundPlaces is how many places a ring is taken at when it is the only
	// one, and circuitPlaces about how many all of them are.
	roundPlaces   = 512
	circuitPlaces = 4096
	// slidePart is the part of a ring in which it slides on to the next.
	slidePart = 0.2
	// farHeard is how far out the sound turns back in, so that a ring that goes far
	// away, and comes back from the other side, makes no spike and no jump.
	farHeard = 3.0
)

// sound is the ring picked, at the even pace it has in four dimensions, or all
// of them in one go: round one, then along the torus to the next.
func (r *Rings) sound() beampath.Cycle {
	rings, places := r.rings, roundPlaces
	if r.made.picked > 0 {
		rings = rings[r.made.picked-1 : r.made.picked]
	} else {
		places = max(circuitPlaces/len(rings), 32)
	}
	out := beampath.Cycle{Hz: roundHz / float64(len(rings))}
	for i, ring := range rings {
		next := rings[(i+1)%len(rings)]
		on := next.Longitude - ring.Longitude
		on -= math.Floor(on)
		for k := range places {
			part := float64(k) / float64(places)
			slid := max((part-1)/slidePart+1, 0)
			at := Ring{ring.Longitude + slid*on, ring.Latitude + slid*(next.Latitude-ring.Latitude)}.At(part, r.made.turn/360)
			bent := 1 / (1 + length(at)*length(at)/(farHeard*farHeard))
			for a := range at {
				at[a] *= bent
			}
			out.Places = append(out.Places, at)
		}
	}
	return out.Fitted()
}

// Cycle is the ring picked as a sound, or all of them: across on X, up on Y
// and toward the viewer on Z.
func (r *Rings) Cycle() beampath.Cycle {
	r.lay()
	return r.cycle
}
