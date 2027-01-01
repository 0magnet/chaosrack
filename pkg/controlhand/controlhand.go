// Package controlhand is what a hand does to a control: a knob turned by a
// drag round its middle or by the wheel, a fine cap, a color's hue ring and a
// selector stepped through its options, and a quantity's step knob. The
// page's knobs (pkg/attractor) and the native rack (pkg/rackcanvas,
// pkg/controlsurface, pkg/rackhost) all move their controls through it, so
// the two cannot drift apart.
package controlhand

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/skirt"
)

// FineRatio is the share of a step the fine cap, or Shift, moves.
const FineRatio = 0.1

// oneTurn are the knobs that sweep a whole turn rather than skirt.SweepDeg:
// the View module's position knobs, which sit beside the angle knobs and
// wear the same degree dial. One turn, not endless: the middle is the
// default, and either end is half a turn away, at the bottom.
var oneTurn = map[string]bool{
	"pan-x": true, "pan-y": true, "camera-zoom": true,
	"layer-pan-x": true, "layer-pan-y": true, "layer-zoom": true, // those of the layer inside
}

// SweepDeg is how many degrees the knob for control id turns across its
// range.
func SweepDeg(id string) float64 {
	if oneTurn[id] {
		return 360
	}
	return skirt.SweepDeg
}

// AngleStep is the turn from angle from to angle to, in radians, the short
// way round.
func AngleStep(from, to float64) float64 {
	d := to - from
	for d > math.Pi {
		d -= 2 * math.Pi
	}
	for d < -math.Pi {
		d += 2 * math.Pi
	}
	return d
}

// DialTurned is v, on a knob over lo..hi sweeping sweepDeg, turned by turn
// radians, scale times as far (FineRatio on the fine cap). It is not held
// to the range.
func DialTurned(v, lo, hi, sweepDeg, turn, scale float64) float64 {
	return v + turn/(sweepDeg*math.Pi/180)*(hi-lo)*scale
}

// Clamp is v held to lo..hi.
func Clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

// Nudged is v moved one step by a wheel notch or an arrow key: up adds.
// It is not held to the range.
func Nudged(v, step float64, up bool) float64 {
	if up {
		return v + step
	}
	return v - step
}

// AngleNotch is how far a notch of the wheel over one of the model's angle knobs
// turns it, in radians.
const AngleNotch = math.Pi / 36

// HueNotchDeg is how far a notch of the wheel turns a color's hue ring.
const HueNotchDeg = 6

// HueAt is the hue a press or drag at dx, dy from the middle of a hue ring
// sets: the pointer's angle in whole degrees, clockwise from the top.
func HueAt(dx, dy float64) float64 {
	return math.Round(hueWrap(math.Atan2(dy, dx)*180/math.Pi + 90))
}

// HueNudged is hue h after notches of the wheel, round and round.
func HueNudged(h float64, notches int) float64 {
	return math.Round(hueWrap(h + float64(notches*HueNotchDeg)))
}

func hueWrap(h float64) float64 {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	return h
}

// SelectorDetentDeg is how far a selector of n options turns a step: one
// whole turn passes through them all.
func SelectorDetentDeg(n int) float64 {
	if n <= 0 {
		return 24
	}
	return 360 / float64(n)
}

// ModelDetents is how many steps the knob of the models has a turn, of which there are
// too many for one turn to pass them all.
const ModelDetents = 24

// SelectorTurn is a drag on a selector, gathering the turn into its steps.
type SelectorTurn struct {
	turned float64
}

// Reset starts the turn again, at a press or once the drag has nothing
// more to step.
func (s *SelectorTurn) Reset() { s.turned = 0 }

// Add gathers a turn of deg degrees.
func (s *SelectorTurn) Add(deg float64) { s.turned += deg }

// Step takes one step out of what was gathered for a selector of n options:
// 1 or -1, and 0 once less than a detent is left.
func (s *SelectorTurn) Step(n int) int {
	detent := SelectorDetentDeg(n)
	switch {
	case s.turned >= detent:
		s.turned -= detent
		return 1
	case s.turned <= -detent:
		s.turned += detent
		return -1
	}
	return 0
}

// SelectorWheelStep is the step a wheel notch or arrow key gives a selector:
// up goes to the earlier option.
func SelectorWheelStep(up bool) int {
	if up {
		return -1
	}
	return 1
}

// SelectorStepped is option at of n stepped by dir: round if wrap (a drag,
// or an endless ring), otherwise held at the ends (the wheel and the keys).
// past says it went past an end, or came from no option (at < 0), where a
// selector that runs on into another (the bay's model ring) takes over.
func SelectorStepped(at, dir, n int, wrap bool) (idx int, past bool) {
	if n == 0 {
		return at, false
	}
	idx = at + dir
	if idx >= 0 && idx < n && at >= 0 {
		return idx, false
	}
	switch {
	case wrap:
		idx = ((idx % n) + n) % n
	case idx < 0:
		idx = 0
	default:
		idx = n - 1
	}
	return idx, true
}
