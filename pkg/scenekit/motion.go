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

// Curve is how a keyframe's value moves to the next one's, as a sync
// tracker's keys do (GNU Rocket, https://github.com/rocket/rocket).
type Curve int

// Curves a Key may take. Smooth, the zero value, eases in and out.
const (
	CurveSmooth Curve = iota
	CurveLinear
	CurveStep    // holds until the next key
	CurveRamp    // starts slowly and speeds up
	CurveEaseOut // starts quickly and slows into the next key
	// CurveExp moves by a constant ratio, so a frequency or a zoom changes
	// evenly to the eye and ear. Across zero, or to or from it, it is linear.
	CurveExp
)

// Key is one keyframe: value V at At, in seconds, beats or a phase, moving
// to the next key along Curve.
type Key struct {
	At    float64 `json:"at"`
	V     float64 `json:"v"`
	Curve Curve   `json:"curve,omitempty"`
}

// Keys is the value at t between keyframes, held at the first before it and
// at the last after it.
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
		if t < ks[i].At {
			a, b := ks[i-1], ks[i]
			f := (t - a.At) / (b.At - a.At)
			switch a.Curve {
			case CurveStep:
				return a.V
			case CurveLinear:
			case CurveEaseOut:
				f = 1 - (1-f)*(1-f)
			case CurveExp:
				if a.V*b.V > 0 {
					return a.V * math.Pow(b.V/a.V, f)
				}
			case CurveRamp:
				f *= f
			default:
				f = f * f * (3 - 2*f)
			}
			return Lerp(a.V, b.V, f)
		}
	}
	return ks[len(ks)-1].V
}

// Envelope follows a level: it rises with time constant Rise and falls with
// Fall, in seconds, so a control can jump on a beat and settle slowly at
// any frame rate. It keeps state, so call Next once a frame.
type Envelope struct {
	Rise, Fall float64
	v          float64
}

// Next moves the envelope toward x over dt seconds and returns where it is.
func (e *Envelope) Next(x, dt float64) float64 {
	tau := e.Fall
	if x > e.v {
		tau = e.Rise
	}
	if tau <= 0 {
		e.v = x
		return e.v
	}
	e.v += (x - e.v) * (1 - math.Exp(-dt/tau))
	return e.v
}

// Band is the average of vs from band lo to hi inclusive, for Sound's
// per-band values: s.Band(s.Hits, 0, 1) is how hard the bass hit.
func (s Sound) Band(vs []float64, lo, hi int) float64 {
	lo, hi = max(lo, 0), min(hi, len(vs)-1)
	if hi < lo {
		return 0
	}
	var sum float64
	for _, v := range vs[lo : hi+1] {
		sum += v
	}
	return sum / float64(hi-lo+1)
}

// Bass is the level of the bands below about 160 Hz.
func (s Sound) Bass() float64 { return s.Band(s.Bands, 0, 1) }

// Mid is the level from about 160 Hz to 2 kHz.
func (s Sound) Mid() float64 { return s.Band(s.Bands, 2, 4) }

// High is the level above about 2 kHz.
func (s Sound) High() float64 { return s.Band(s.Bands, 5, 7) }

// Sine is a sine at the beat, once every beats beats, from -1 to 1, peaking
// on the beat.
func (b Beat) Sine(beats float64) float64 {
	if beats <= 0 {
		return 0
	}
	return math.Cos(2 * math.Pi * b.Count / beats)
}

// Of is how far into a bar of beats beats it is, 0 up to 1.
func (b Beat) Of(beats float64) float64 {
	if beats <= 0 {
		return 0
	}
	return Wrap(b.Count / beats)
}

// Control is the value of the control named, or def when the host gave
// none.
func (in In) Control(name string, def float64) float64 {
	if v, ok := in.Controls[name]; ok {
		return v
	}
	return def
}
