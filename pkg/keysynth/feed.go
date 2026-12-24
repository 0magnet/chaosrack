package keysynth

import "math"

// The feedback patch: Model Out's X and Y through the Voice module's drive,
// fold and mouth and out of the Keys, never louder than its guard lets it be.
//
// The guard follows the mean square m of what comes, x², keeping a share a of it
// every sample, and lets T²·x²/max(m, T²) through, where T is feedLoud. Let p be
// m a sample before and F(m) = m/T² up to T² and 1 + ln(m/T²) over it, which
// is concave with the slope 1/max(m, T²). So F(m) - F(p) is at least
// (m-p)/max(m, T²), and as (1-a)·x² = m - a·p and p is at most m/a,
//
//	(1-a)·x²/max(m, T²) <= F(m) - F(p) + (1-a)/a.
//
// Over any N samples the mean square let through is then at most
//
//	T²·(1/a + F(M)/(N·(1-a))),
//
// where M is the most m can be, from the clamp before it: whatever the knobs do
// and whatever comes. A second gain, down in the very sample that would be over
// FeedPeak, bounds each one. FEED comes after both and only turns down.

const (
	// FeedPeak is the most either side ever is.
	FeedPeak = 0.25
	// feedLoud is the level of the two sides together it holds a lasting sound
	// to, about -24 LUFS.
	feedLoud = 0.068
	// feedMean and feedPeakBack are the time constants of the two followers.
	feedMean     = 0.05
	feedPeakBack = 0.05
	// feedClamp is the most that goes in, and feedClampBent what the drive, the
	// fold and the mouth may make of it.
	feedClamp     = 2
	feedClampBent = 8
	// feedBlockHz is the corner of the highpass before it all.
	feedBlockHz = 10
	// FeedOn is the seconds it takes to come.
	FeedOn = 0.05
	// FeedOff is the seconds it takes to be gone.
	FeedOff = 0.005
	// FeedSwitch is the id of the patch's switch.
	FeedSwitch = "syn-fdsw"
	// FeedDefault is FEED's reset.
	FeedDefault = 0.5
)

// FeedPowerMost is the most the mean square of the two sides together can be
// over any n samples at sr a second.
func FeedPowerMost(n int, sr float64) float64 {
	a := math.Exp(-1 / (feedMean * sr))
	most := 2 * feedClampBent * feedClampBent / (feedLoud * feedLoud)
	return feedLoud * feedLoud * (1/a + (1+math.Log(most))/(float64(n)*(1-a)))
}

// FeedSound is the patch at work. The page runs the same steps in its audio
// thread (attractor's keysfeed_js.go).
type FeedSound struct {
	rate   float64
	step   FeedSteps
	tone   *ToneSound
	open   float64 // 0 off to 1 on, on a straight line
	amount float64
	blocks [2]struct{ x, y float64 }
	mean   float64
	peak   float64
	levels []float64
}

// FeedSteps is what a sample moves each part by.
type FeedSteps struct{ On, Off, Mean, Peak, Block, Glide float64 }

// FeedStepsAt are the steps at sr samples a second.
func FeedStepsAt(sr float64) FeedSteps {
	return FeedSteps{On: 1 / (FeedOn * sr), Off: 1 / (FeedOff * sr), Mean: math.Exp(-1 / (feedMean * sr)), Peak: math.Exp(-1 / (feedPeakBack * sr)),
		Block: math.Exp(-2 * math.Pi * feedBlockHz / sr), Glide: LevelGlideShare(sr, ToneGlide)}
}

// FeedLimits are the guard's numbers for the page: feedLoud, FeedPeak and the
// two clamps.
func FeedLimits() (loud, peak, clamp, clampBent float64) {
	return feedLoud, FeedPeak, feedClamp, feedClampBent
}

// NewFeedSound is the patch, off, at sr samples a second.
func NewFeedSound(sr float64) *FeedSound {
	return &FeedSound{rate: sr, step: FeedStepsAt(sr), tone: NewToneSound(sr)}
}

// Sounding reports whether anything comes out of it with its switch at on.
func (f *FeedSound) Sounding(on bool) bool { return on || f.open > 0 }

// within is x between -most and most, and 0 when it is no number.
func within(x, most float64) float64 {
	if math.IsNaN(x) {
		return 0
	}
	return min(max(x, -most), most)
}

// Run puts the patch of x and y in l and r, as long as they are.
func (f *FeedSound) Run(on bool, amount float64, p Voicing, x, y, l, r []float32) {
	if !f.Sounding(on) {
		if f.mean > 0 || f.peak > 0 {
			*f = *NewFeedSound(f.rate)
		}
		clear(l)
		clear(r)
		return
	}
	for len(f.levels) < len(l) {
		f.levels = append(f.levels, 1)
	}
	if f.open == 0 {
		f.amount = amount
	}
	for i := range l {
		for side, in := range [2]float64{float64(x[i]), float64(y[i])} {
			b := &f.blocks[side]
			in = within(in, feedClamp)
			b.x, b.y = in, in-b.x+f.step.Block*b.y
		}
		l[i], r[i] = float32(f.blocks[0].y), float32(f.blocks[1].y)
	}
	f.tone.Run(p, f.levels, l, r)
	for i := range l {
		a, b := within(float64(l[i]), feedClampBent), within(float64(r[i]), feedClampBent)
		f.mean = f.step.Mean*f.mean + (1-f.step.Mean)*(a*a+b*b)
		gain := feedLoud / max(math.Sqrt(f.mean), feedLoud)
		f.peak = max(gain*math.Abs(a), gain*math.Abs(b), f.step.Peak*f.peak, FeedPeak)
		gain *= FeedPeak / f.peak
		if on {
			f.open = min(f.open+f.step.On, 1)
		} else {
			f.open = max(f.open-f.step.Off, 0)
		}
		f.amount = stereoToward(f.amount, min(max(amount, 0), 1), f.step.Glide)
		gain *= f.open * f.amount
		l[i], r[i] = float32(gain*a), float32(gain*b)
	}
}
