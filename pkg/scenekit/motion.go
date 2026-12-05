package scenekit

import (
	"math"
	"sort"
)

// The helpers below that take a phase are periodic in it: a value at phase
// 1 equals the value at phase 0, so a loop built from them has no seam.

// Lerp is a to b at fraction f.
func Lerp(a, b, f float64) float64 { return a + (b-a)*f }

// Ease is f, 0..1, eased in and out on a cosine.
func Ease(f float64) float64 {
	f = min(max(f, 0), 1)
	return (1 - math.Cos(math.Pi*f)) / 2
}

// Wrap is a phase brought into 0 up to 1.
func Wrap(phase float64) float64 { return phase - math.Floor(phase) }

// Sine is a sine of the phase, cycles times per loop, from -1 to 1.
func Sine(phase float64, cycles int) float64 {
	return math.Sin(2 * math.Pi * float64(cycles) * phase)
}

// Swing is 0 at phase 0, 1 halfway and 0 again at the end, eased: there and
// back once per loop.
func Swing(phase float64) float64 { return (1 - math.Cos(2*math.Pi*Wrap(phase))) / 2 }

// Tri is 0 at phase 0, 1 halfway and 0 again at the end, in straight lines.
func Tri(phase float64) float64 {
	p := Wrap(phase)
	if p < 0.5 {
		return 2 * p
	}
	return 2 - 2*p
}

// Turn is a pose turned by turns whole turns about each axis over the loop,
// from start. Whole turns bring it back to start at the end.
func Turn(phase float64, start [3]float64, turns [3]int) *[3]float64 {
	var p [3]float64
	for i := range p {
		p[i] = start[i] + 2*math.Pi*float64(turns[i])*phase
	}
	return &p
}

// Key is one keyframe: value V at time At, in seconds or as a phase.
type Key struct {
	At, V float64
}

// Keys is the value at t between keyframes, eased from one to the next,
// held at the first before it and at the last after it.
func Keys(t float64, keys ...Key) float64 {
	if len(keys) == 0 {
		return 0
	}
	ks := append([]Key(nil), keys...)
	sort.Slice(ks, func(i, j int) bool { return ks[i].At < ks[j].At })
	if t <= ks[0].At {
		return ks[0].V
	}
	for i := 1; i < len(ks); i++ {
		if t <= ks[i].At {
			a, b := ks[i-1], ks[i]
			if b.At == a.At {
				return b.V
			}
			return Lerp(a.V, b.V, Ease((t-a.At)/(b.At-a.At)))
		}
	}
	return ks[len(ks)-1].V
}

// Envelope follows a level: it rises at Rise and falls at Fall, each the
// share of the distance it moves a frame, so a control can jump on a beat
// and settle slowly. It keeps state, so call Next once a frame.
type Envelope struct {
	Rise, Fall float64
	v          float64
}

// Next moves the envelope toward x and returns where it is.
func (e *Envelope) Next(x float64) float64 {
	k := e.Fall
	if x > e.v {
		k = e.Rise
	}
	e.v += (x - e.v) * min(max(k, 0), 1)
	return e.v
}

// Level is channel ch's average over bands lo to hi inclusive, 0..1: for
// example in.Level("mono", 0, 1) for the bass.
func (in In) Level(ch string, lo, hi int) float64 {
	b := in.Audio[ch]
	lo, hi = max(lo, 0), min(hi, len(b)-1)
	if hi < lo {
		return 0
	}
	var s float64
	for _, v := range b[lo : hi+1] {
		s += float64(v)
	}
	return s / float64(hi-lo+1)
}
