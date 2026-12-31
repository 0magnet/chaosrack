package controlhand

import (
	"math"
	"time"
)

// What a finger does to a selector's knob, where a mouse is exact and a
// finger is not. The page and the native rack share it.

// FingerTapMost is how far, in screen pixels, a finger wanders in a tap. A
// press that never goes further turns nothing.
const FingerTapMost = 8

// FingerRingReach is how far past a knob's rim, in screen pixels, a finger
// still takes hold of it.
const FingerRingReach = 14

// FingerSettle is how long a turning finger rests before what it turned to is
// taken up, where every step on the way would cost too much.
const FingerSettle = 180 * time.Millisecond

// FingerRowHeight is a list's row for a finger, in screen pixels.
const FingerRowHeight = 44

const (
	// fingerStepArc is how far along the rim one step is, at least.
	fingerStepArc = 6
	// fingerStepMostDeg holds a step on a tiny knob to an eighth of a turn.
	fingerStepMostDeg = 45
	// fingerHubShare is the middle of a knob, as a share of its radius, where
	// a finger's bearing swings too fast to be meant.
	fingerHubShare = 0.5
	// fingerJumpMost is the most one move turns, in radians: more is a finger
	// that crossed the middle.
	fingerJumpMost = math.Pi / 2
	// fingerRestMost is how far, in screen pixels, a finger strays and still rests.
	fingerRestMost = 2
)

// FingerDetentDeg is how far a finger turns a selector of n options a step,
// on a knob of radius screen pixels: the mouse's detent, or one a finger can
// stop at where that is finer.
func FingerDetentDeg(n int, radius float64) float64 {
	least := float64(fingerStepMostDeg)
	if radius > 0 {
		least = math.Min(least, fingerStepArc/radius*180/math.Pi)
	}
	return math.Max(SelectorDetentDeg(n), least)
}

// FingerTurn is a finger on a knob, from its press. It is a tap until it has
// gone further than FingerTapMost.
type FingerTurn struct {
	radius float64
	from   [2]float64
	last   [2]float64
	turned float64
	moving bool
	rest   [2]float64 // where it last rested
}

// FingerPress is a finger down at dx, dy screen pixels from the middle of a
// knob, on a ring of radius.
func FingerPress(dx, dy, radius float64) FingerTurn {
	return FingerTurn{radius: radius, from: [2]float64{dx, dy}, last: [2]float64{dx, dy}, rest: [2]float64{dx, dy}}
}

// Moving reports whether the finger has gone further than a tap.
func (f *FingerTurn) Moving() bool { return f.moving }

// Strayed reports whether the finger has gone on from where it rested, which
// is where it is now. A turn settles once it has not for FingerSettle.
func (f *FingerTurn) Strayed() bool {
	if math.Hypot(f.last[0]-f.rest[0], f.last[1]-f.rest[1]) <= fingerRestMost {
		return false
	}
	f.rest = f.last
	return true
}

// Move takes the finger to dx, dy, on the knob or off it, and gathers the turn.
func (f *FingerTurn) Move(dx, dy float64) {
	at := [2]float64{dx, dy}
	f.turned += fingerBearing(f.last, at, f.radius*fingerHubShare) * 180 / math.Pi
	f.last = at
	if math.Hypot(dx-f.from[0], dy-f.from[1]) > FingerTapMost {
		f.moving = true
	}
}

// Step takes one step of detent degrees out of the turn: 1 or -1, and 0 once
// less is left or while the finger may still be tapping.
func (f *FingerTurn) Step(detent float64) int {
	switch {
	case !f.moving || detent <= 0:
		return 0
	case f.turned >= detent:
		f.turned -= detent
		return 1
	case f.turned <= -detent:
		f.turned += detent
		return -1
	}
	return 0
}

// CapBearing is the turn, in radians, of a mouse from one place to another round the
// middle of a knob whose cap, radius wide each way, it holds. Within the cap it counts
// for less, as a pixel there is many degrees.
func CapBearing(from, to [2]float64, radius float64) float64 {
	return fingerBearing(from, to, radius)
}

// fingerBearing is the turn from one point to another round the middle, in
// radians, less the nearer the middle within hub.
func fingerBearing(from, to [2]float64, hub float64) float64 {
	near := math.Min(math.Hypot(from[0], from[1]), math.Hypot(to[0], to[1]))
	d := AngleStep(math.Atan2(from[1], from[0]), math.Atan2(to[1], to[0]))
	if math.Abs(d) > fingerJumpMost {
		return 0
	}
	if hub > 0 && near < hub {
		d *= near * near / (hub * hub)
	}
	return d
}
