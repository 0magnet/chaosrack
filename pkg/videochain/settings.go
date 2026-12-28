// Package videochain is the live effects on a moving picture: a mirror, a key, a
// turn of the colors, the edges, a feedback and a trail, in that order.
//
// The page runs it on the graphics card (Script) and a native rack on its
// processor (Chain). Both take the same numbers a picture (Settings.Step), and
// "uitool videochain" compares the two.
//
// The feedback and the trail each mix the picture before into the new one where it
// was brighter, and the brighter of the two is kept. What comes out is never
// brighter than what went in, so neither can run away to white, and both die out
// once the picture they came from is gone.
package videochain

import "math"

// The knobs of Settings, each effect's switch before its own.
const (
	MirrorOn = iota
	MirrorFold
	MirrorAngle

	KeyOn
	KeyHue
	KeyWide

	ColorOn
	ColorHue
	ColorSplit

	EdgesOn
	EdgesGain
	EdgesMix

	FeedbackOn
	FeedbackGain
	FeedbackHue
	FeedbackZoom
	FeedbackTurn
	FeedbackSide

	TrailsOn
	TrailsTime
	TrailsHue

	KnobCount
)

// KnobSwitch reports whether knob k is an effect's switch.
func KnobSwitch(k int) bool {
	switch k {
	case MirrorOn, KeyOn, ColorOn, EdgesOn, FeedbackOn, TrailsOn:
		return true
	}
	return false
}

// Settings is how the effects are set, a switch as 0 or 1.
type Settings struct{ Knobs [KnobCount]float64 }

func (s *Settings) on(k int) bool { return s.Knobs[k] > 0.5 }

// Up reports whether any effect is on.
func (s *Settings) Up() bool {
	return s.on(MirrorOn) || s.on(KeyOn) || s.on(ColorOn) || s.on(EdgesOn) || s.Remembers()
}

// Remembers reports whether an effect that has the pictures before in it is on.
func (s *Settings) Remembers() bool { return s.on(FeedbackOn) || s.on(TrailsOn) }

// Keyed reports whether parts of the picture may be transparent.
func (s *Settings) Keyed() bool { return s.on(KeyOn) }

// The numbers of a Step.
const (
	stepFold      = iota // mirrors, 0 for none
	stepFoldAngle        // radians
	stepSplit            // of the picture's width
	stepAspect

	stepHueCos
	stepHueSin
	stepEdges // gain, below 0 for the picture itself
	stepEdgesMix

	stepKey // 1 while on
	stepKeyU
	stepKeyV
	stepKeyWide // radians

	stepFeedback // how much of the picture before
	stepSmaller  // how much smaller the place it is read from is
	stepTurnCos
	stepTurnSin

	stepSide
	stepFeedbackHueCos
	stepFeedbackHueSin
	stepReach // pixels to an edge's neighbors

	stepTrail // how much of the picture before stays
	stepTrailHueCos
	stepTrailHueSin
	stepUnused

	StepCount // a whole number of four
)

// Step is what the effects do to one picture.
type Step [StepCount]float32

// secondsMost is the longest that one picture counts for, so that a wait before it
// is not a jump.
const secondsMost = 0.1

// feedbackRate is how many times a second the feedback's GAIN is taken.
const feedbackRate = 30

// splitMost is how far apart SPLT draws red and blue, of the picture's width.
const splitMost = 0.06

// Step is what they do to a picture w by h that comes seconds after the last.
func (s *Settings) Step(seconds float64, w, h int) (out Step) {
	k := &s.Knobs
	dt := min(max(seconds, 0), secondsMost)
	put := func(at int, x float64) { out[at] = float32(x) }
	turn := func(at int, degrees float64) {
		sin, cos := math.Sincos(degrees * math.Pi / 180)
		put(at, cos)
		put(at+1, sin)
	}
	put(stepAspect, float64(w)/float64(max(h, 1)))
	put(stepReach, float64(max((h+240)/480, 1)))
	turn(stepHueCos, 0)
	put(stepEdges, -1)
	put(stepSmaller, 1)
	turn(stepTurnCos, 0)
	turn(stepFeedbackHueCos, 0)
	turn(stepTrailHueCos, 0)
	if s.on(MirrorOn) {
		put(stepFold, math.Round(k[MirrorFold]))
		put(stepFoldAngle, k[MirrorAngle]*math.Pi/180)
	}
	if s.on(KeyOn) {
		u, v := chroma(hueColor(k[KeyHue]))
		long := math.Hypot(u, v)
		put(stepKey, 1)
		put(stepKeyU, u/long)
		put(stepKeyV, v/long)
		put(stepKeyWide, k[KeyWide]*math.Pi/2)
	}
	if s.on(ColorOn) {
		turn(stepHueCos, k[ColorHue])
		put(stepSplit, k[ColorSplit]*splitMost)
	}
	if s.on(EdgesOn) {
		put(stepEdges, k[EdgesGain])
		put(stepEdgesMix, k[EdgesMix])
	}
	if s.on(FeedbackOn) {
		put(stepFeedback, math.Pow(k[FeedbackGain], dt*feedbackRate))
		put(stepSmaller, math.Exp2(-k[FeedbackZoom]*dt))
		turn(stepTurnCos, k[FeedbackTurn]*dt)
		put(stepSide, k[FeedbackSide]*dt)
		turn(stepFeedbackHueCos, k[FeedbackHue]*dt)
	}
	if s.on(TrailsOn) {
		put(stepTrail, math.Exp2(-dt/math.Max(k[TrailsTime], 0.01)))
		turn(stepTrailHueCos, k[TrailsHue]*dt)
	}
	return out
}

// hueColor is the full color of a hue in degrees.
func hueColor(degrees float64) (r, g, b float64) {
	part := func(at float64) float64 {
		x := math.Mod(at+degrees/60+12, 6)
		return min(max(math.Abs(x-3)-1, 0), 1)
	}
	return part(0), part(4), part(2)
}

// The weights of the brightness, and of the two numbers of the color beside it
// (ITU-R BT.601's Y, U and V).
const (
	lumaR, lumaG, lumaB = 0.299, 0.587, 0.114
	chromaU, chromaV    = 0.492, 0.877
)

func chroma(r, g, b float64) (u, v float64) {
	y := lumaR*r + lumaG*g + lumaB*b
	return chromaU * (b - y), chromaV * (r - y)
}

// Seconds times a chain's pictures by the clock of the video that they are of.
type Seconds struct {
	last  float64
	known bool
}

// secondsFirst is how long a picture counts for when no other says when it was.
const secondsFirst = 1.0 / feedbackRate

// Next is how long after the last one the picture at place seconds is, and whether
// it is another one at all. After a jump it is as if it came in turn.
func (s *Seconds) Next(place float64) (seconds float64, another bool) {
	since, known := place-s.last, s.known
	if known && since == 0 {
		return 0, false
	}
	s.last, s.known = place, true
	if !known || since < 0 || since > 10*secondsMost {
		return secondsFirst, true
	}
	return since, true
}

// Forget is the next picture being the first.
func (s *Seconds) Forget() { *s = Seconds{} }

// stillLeft is how much of a picture is too little for a step of its 255.
const stillLeft = 1.0 / 512

// StillSeconds is how long a still picture is run for once a knob has moved: until
// what was there before is too faint to show. The feedback of a picture that does not
// change comes to rest by then, and there is nothing more to work out.
func (s *Settings) StillSeconds() float64 {
	seconds := 0.0
	if gain := s.Knobs[FeedbackGain]; s.on(FeedbackOn) && gain > 0 {
		seconds = math.Log(stillLeft) / (feedbackRate * math.Log(min(gain, 0.999)))
	}
	if s.on(TrailsOn) {
		seconds = max(seconds, -math.Log2(stillLeft)*s.Knobs[TrailsTime])
	}
	return seconds + secondsMost
}
