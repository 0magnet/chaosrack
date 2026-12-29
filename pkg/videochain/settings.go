// Package videochain is the live effects on a moving picture: its levels, a mirror, a
// key, a turn of the colors, the edges, a feedback and a trail, in that order, and then
// a magnet on the tube that shows it.
//
// The page runs it on the graphics card (Script) and a native rack on its
// processor (Chain). Both take the same numbers a picture (Settings.Step), and
// "uitool videochain" compares the two.
//
// The feedback and the trail each mix the picture before into the new one where it
// was brighter, and the brighter of the two is kept. What comes out is never
// brighter than what went in, so neither can run away to white, and both die out
// once the picture they came from is gone.
//
// The feedback's FOCUS blurs the picture before, and NEGATIVE lays a negative of it over
// it that is blurred twice as wide, as in the darkroom's unsharp mask. A small patch
// then gains on what is round it, which is how a camera at its own monitor grows cells,
// stripes and spirals (Crutchfield, Space-time dynamics in video feedback, Physica D 10,
// 1984). The picture comes back at most as the gray in the middle, never as its own
// negative, which would flash at every picture. These patterns live on by themselves.
package videochain

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/tubemagnet"
)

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
	FeedbackUp
	FeedbackFocus
	FeedbackNegative

	TrailsOn
	TrailsTime
	TrailsHue

	MagnetStrength // percent, above 0 a north pole, and 0 is off
	MagnetX        // percent of the way from the middle to the picture's edge
	MagnetY
	MagnetDistance // percent of half the picture's height
	MagnetTilt     // degrees
	MagnetTurn

	LevelsInvert   // 0 the picture, 1 its negative
	LevelsBright   // added, 1 is from black to white
	LevelsContrast // 0 gray, 1 as it is, 2 black and white
	LevelsGamma    // above 1 the middle is brighter
	LevelsSteps    // how many shades, StepsOff for all
	LevelsColor    // how much of the color, 1 as it is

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

// Settings is how the effects are set, a switch as 0 or 1. Rest is them with none on.
type Settings struct{ Knobs [KnobCount]float64 }

func (s *Settings) on(k int) bool { return s.Knobs[k] > 0.5 }

// Up reports whether any effect is on.
func (s *Settings) Up() bool {
	return s.on(MirrorOn) || s.on(KeyOn) || s.on(ColorOn) || s.on(EdgesOn) || s.Remembers() || s.Magnetized() || s.Leveled()
}

// Magnetized reports whether there is a magnet at the tube.
func (s *Settings) Magnetized() bool { return s.Knobs[MagnetStrength] != 0 }

// grows reports whether the feedback makes patterns that live on by themselves.
func (s *Settings) grows() bool { return s.on(FeedbackOn) && s.Knobs[FeedbackNegative] > 0 }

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
	stepUp

	stepBlur     // the feedback's blur, and the negative's, in rows of the small picture
	stepBlurWide // 0 for neither
	stepNegative // how much of the negative
	stepCatch    // how much of the way there it goes in this picture

	stepPole // the magnet's pole at the glass, and then the other: X, Y, distance and strength

	// The levels: how much of the negative, what is added, the contrast's gain, the
	// power, how far apart the shades are, how much of the color, and 1 while they do
	// anything.
	stepLevels = stepPole + 8

	StepCount = stepLevels + 8 // a whole number of four
)

// The blur is made on a picture of this many rows, or its own if it has fewer.
const smallHigh = 180

// smallSize is the size of the small picture of one w by h.
func smallSize(w, h int) (int, int) {
	high := min(h, smallHigh)
	return max((w*high+h/2)/h, 1), high
}

const (
	// focusBlur is the blur of FOCUS at its most, of the picture's height.
	focusBlur = 0.03
	// The negative's blur is maskRatio times as wide, and maskLeast at the least.
	maskRatio, maskLeast = 2.25, 0.012
	// maskContrast is how much the negative adds to what stands out from it.
	maskContrast = 3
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
		put(stepUp, k[FeedbackUp]*dt)
		turn(stepFeedbackHueCos, k[FeedbackHue]*dt)
		if focus, negative := k[FeedbackFocus], k[FeedbackNegative]; focus > 0 || negative > 0 {
			_, high := smallSize(w, h)
			blur := focus * focusBlur * float64(high)
			put(stepBlur, blur)
			put(stepBlurWide, math.Hypot(maskLeast*float64(high), maskRatio*blur))
			put(stepNegative, max(negative, 0))
			put(stepCatch, min(dt*feedbackRate, 1))
		}
	}
	if s.on(TrailsOn) {
		put(stepTrail, math.Exp2(-dt/math.Max(k[TrailsTime], 0.01)))
		turn(stepTrailHueCos, k[TrailsHue]*dt)
	}
	if s.Leveled() {
		s.levelsPut(&out)
	}
	if s.Magnetized() {
		m := tubemagnet.Magnet{
			Strength: k[MagnetStrength] / 100, X: k[MagnetX] / 100 * float64(out[stepAspect]), Y: k[MagnetY] / 100,
			Distance: k[MagnetDistance] / 100, Tilt: k[MagnetTilt] * math.Pi / 180, Turn: k[MagnetTurn] * math.Pi / 180,
		}
		for i, p := range m.Poles() {
			for j, v := range [4]float64{p.X, p.Y, p.Distance, p.Strength} {
				put(stepPole+4*i+j, v)
			}
		}
	}
	return out
}

// leveled reports whether the levels do anything.
func (s *Step) leveled() bool { return s[stepLevels+6] > 0 }

// blurred reports whether the feedback needs the picture before blurred.
func (s *Step) blurred() bool { return s[stepBlurWide] > 0 }

// magnetized reports whether a magnet bends the picture.
func (s *Step) magnetized() bool { return s[stepPole+3] != 0 }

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
// change comes to rest by then, and there is nothing more to work out. With NEGATIVE it
// never does.
func (s *Settings) StillSeconds() float64 {
	if s.grows() {
		return math.Inf(1)
	}
	seconds := 0.0
	if gain := s.Knobs[FeedbackGain]; s.on(FeedbackOn) && gain > 0 {
		seconds = math.Log(stillLeft) / (feedbackRate * math.Log(min(gain, 0.999)))
	}
	if s.on(TrailsOn) {
		seconds = max(seconds, -math.Log2(stillLeft)*s.Knobs[TrailsTime])
	}
	return seconds + secondsMost
}
