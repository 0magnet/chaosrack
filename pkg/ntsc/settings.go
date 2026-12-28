package ntsc

import "math"

// Decoder is how the receiver tells the color from the brightness.
type Decoder int

// The decoders. With DecodeUntouched the picture is made into a signal only while
// something is the matter with it, and the receiver has the trap then.
const (
	DecodeUntouched Decoder = iota
	// DecodeTrap takes what is near the subcarrier for color, and the rest for
	// brightness.
	DecodeTrap
	// DecodeComb takes for color what is the other way round in the lines above and
	// below, as the subcarrier is.
	DecodeComb
)

// Settings are the knobs of a broadcast.
type Settings struct {
	Decoder Decoder
	// Snow is the noise, in IRE units RMS.
	Snow float64
	// Ghost is how strong the echo is, below 0 for one the other way up, and Delay
	// how late, in microseconds.
	Ghost, Delay float64
	// HorizontalHold is how far off the line oscillator is by itself, in Hz, and
	// VerticalHold how far off its middle the field oscillator is.
	HorizontalHold, VerticalHold float64
	// Tint is how far the colors turn, in degrees, for a burst that is sent as much late.
	Tint float64
	// Color is how strong the receiver has the colors.
	Color float64
	// Cutoff is where the channel ends, in MHz, or CutoffMost for one that lets all through.
	Cutoff float64
}

// The knobs' ends.
const (
	SnowMost           = 100
	GhostMost          = 0.9
	DelayLeast         = 0.1
	DelayMost          = 20
	HorizontalHoldMost = 1000
	VerticalHoldMost   = 10
	ColorMost          = 2
	CutoffLeast        = 0.5
	// CutoffMost is where a broadcast channel ends (clause 7).
	CutoffMost = 4.2
	delayRest  = 3
)

// Rest is with nothing the matter.
func Rest() Settings { return Settings{Delay: delayRest, Color: 1, Cutoff: CutoffMost} }

// Up reports whether a picture goes through the broadcast at all.
func (s Settings) Up() bool {
	s.Delay = delayRest // no fault without an echo
	return s != Rest()
}

// The numbers of a Step.
const (
	stepComb = iota // 1 for DecodeComb
	stepSnow        // IRE units, before the noise is evened out
	stepGhost
	stepDelay // samples

	stepPeriod // how much longer than a line the line oscillator's is, in samples
	stepField  // how many lines the field oscillator goes without a sync
	stepTintCos
	stepTintSin

	stepColor
	stepOdd    // 1 for every other frame, which begins half a cycle on
	stepSeed   // of the noise
	stepNarrow // 1 for a channel with a filter

	stepTaps // the channel's filter, its middle first

	// StepCount is a whole number of four.
	StepCount = stepTaps + channelReach + 1
)

// Step is what a broadcast does to one frame.
type Step [StepCount]float32

// Receivers' oscillators. The field oscillator is meant to run slow, for the sync to
// end each field early: 56.5 Hz by itself is in the middle of where it holds.
const fieldRest = 56.5

// seeds is how many frames go by before the noise is the same again.
const seeds = 1 << 20

// Step is what they do to frame number frame.
func (s Settings) Step(frame uint64) (out Step) {
	put := func(at int, x float64) { out[at] = float32(x) }
	if s.Decoder == DecodeComb {
		put(stepComb, 1)
	}
	put(stepSnow, s.Snow/noiseKept)
	put(stepGhost, s.Ghost)
	put(stepDelay, min(max(s.Delay, 0), DelayMost)*samplesMicro)
	put(stepPeriod, LineSamples*(LineHertz/(LineHertz+s.HorizontalHold)-1))
	put(stepField, LineHertz/(fieldRest+s.VerticalHold))
	sin, cos := math.Sincos(s.Tint * math.Pi / 180)
	put(stepTintCos, cos)
	put(stepTintSin, sin)
	put(stepColor, s.Color)
	put(stepOdd, float64(frame%2))
	put(stepSeed, float64(frame%seeds))
	if s.Cutoff < CutoffMost {
		put(stepNarrow, 1)
		for i, h := range channelTaps(max(s.Cutoff, CutoffLeast)) {
			put(stepTaps+i, h)
		}
	}
	return out
}
