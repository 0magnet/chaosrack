package hearing

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// The beat tracker's grid and range.
const (
	beatRate    = 100 // onset strength samples a second, one each fluxHop
	beatHistory = 8   // seconds of it kept
	beatMinBPM  = 60  // the slowest tempo looked for
	beatMaxBPM  = 200 // the fastest
	beatPrior   = 120 // the tempo a doubtful choice leans toward
	beatEvery   = 0.5 // seconds between estimates
	beatOnFall  = 0.08
	beatPull    = 0.3 // how much of a phase error is corrected per estimate
)

// BeatTracker finds the tempo and the beat in a sound's onset strength.
type BeatTracker struct {
	onsets  []float64 // on the beatRate grid, oldest first
	since   float64   // seconds since the last estimate
	bpm     float64
	conf    float64
	phase   float64 // where the last estimate put the beat, in beats, 0 up to 1
	count   float64
	adjust  float64 // beats to gain or lose over the next beatEvery seconds
	on      float64
	elapsed float64 // seconds heard, to count the beats before the first estimate
}

// GridBeat is the beat of a fixed tempo counted from offset seconds: a
// scene's Plan.BPM.
func GridBeat(bpm, offset, t, dt float64) scenekit.Beat {
	count := (t - offset) * bpm / 60
	prev := (t - dt - offset) * bpm / 60
	b := scenekit.Beat{BPM: bpm, Confidence: 1, Count: count}
	if math.Floor(count) != math.Floor(prev) {
		b.On = 1
	} else {
		since := (count - math.Floor(count)) * 60 / bpm
		b.On = math.Exp(-since / beatOnFall)
	}
	return b
}

// Next takes in the onset strengths measured over a frame of dt seconds and
// returns the beat.
func (bt *BeatTracker) Next(onsets []float64, dt float64) scenekit.Beat {
	if dt <= 0 {
		return bt.Beat()
	}
	bt.onsets = append(bt.onsets, onsets...)
	if over := len(bt.onsets) - beatHistory*beatRate; over > 0 {
		bt.onsets = bt.onsets[over:]
	}
	bt.since += dt
	bt.elapsed += dt
	if bt.since >= beatEvery && len(bt.onsets) >= 3*beatRate {
		bt.since = 0
		bt.estimate()
	}
	prev := bt.count
	if bt.bpm > 0 {
		bt.count += dt * max(bt.bpm/60+bt.adjust/beatEvery, 0)
	}
	bt.on *= math.Exp(-dt / beatOnFall)
	if math.Floor(bt.count) != math.Floor(prev) {
		bt.on = 1
	}
	return bt.Beat()
}

// Beat is the beat as last counted.
func (bt *BeatTracker) Beat() scenekit.Beat {
	return scenekit.Beat{BPM: bt.bpm, Confidence: bt.conf, Count: bt.count, On: bt.on}
}

// estimate finds the tempo by the onsets' autocorrelation and the beat's
// phase by the comb of that period that sums the most onset, then pulls
// the count toward it.
func (bt *BeatTracker) estimate() {
	x := bt.onsets
	var mean float64
	for _, v := range x {
		mean += v
	}
	mean /= float64(len(x))
	minLag := int(math.Floor(beatRate * 60 / beatMaxBPM))
	maxLag := int(math.Ceil(beatRate * 60 / beatMinBPM))
	acf := make([]float64, maxLag+2)
	for lag := range acf {
		var s float64
		for i := lag; i < len(x); i++ {
			s += (x[i] - mean) * (x[i-lag] - mean)
		}
		acf[lag] = s / float64(len(x)-lag)
	}
	if acf[0] <= 1e-12 {
		bt.conf = 0
		return
	}
	best, bestScore := 0, math.Inf(-1)
	var sum float64
	for lag := minLag; lag <= maxLag; lag++ {
		sum += acf[lag]
		bpm := beatRate * 60 / float64(lag)
		// A log-normal lean toward beatPrior, about an octave wide.
		w := math.Exp(-0.5 * math.Pow(math.Log2(bpm/beatPrior)/1.0, 2))
		if s := acf[lag] * w; s > bestScore {
			best, bestScore = lag, s
		}
	}
	// A beat correlates as strongly at twice its period, and the lean can
	// pick that half tempo; a beat at half the period nearly as strong is the
	// real one. A true slow beat has nothing at half its period.
	// The half period seldom falls on a whole grid step, so its strongest
	// neighbor stands for it.
	if half := int(math.Round(float64(best) / 2)); half > minLag {
		top := half
		for _, h := range []int{half - 1, half + 1} {
			if acf[h] > acf[top] {
				top = h
			}
		}
		if acf[top] > 0.5*acf[best] {
			best = top
		}
	}
	avg := sum / float64(maxLag-minLag+1)
	bt.conf = min(max((acf[best]-avg)/(acf[0]-avg)*2, 0), 1)
	lag := float64(best)
	if best > minLag && best < maxLag {
		a, b, c := acf[best-1], acf[best], acf[best+1]
		if d := a - 2*b + c; d < 0 {
			lag += 0.5 * (a - c) / d
		}
	}
	bt.bpm = beatRate * 60 / lag
	// The phase: the offset back from now whose comb holds the most onset.
	period := int(math.Round(lag))
	bestOff, bestSum := 0, -1.0
	for off := range period {
		var s float64
		for i := len(x) - 1 - off; i >= 0; i -= period {
			s += x[i]
		}
		if s > bestSum {
			bestOff, bestSum = off, s
		}
	}
	// A beat was bestOff steps ago, so now is that far into a beat.
	bt.phase = float64(bestOff) / lag
	if bt.count == 0 {
		// The first estimate: count the beats already heard, landing on the
		// phase it found.
		bt.count = bt.phase + math.Round(bt.elapsed*bt.bpm/60-bt.phase)
		return
	}
	err := bt.phase - (bt.count - math.Floor(bt.count))
	err -= math.Round(err)
	// Gained over the next estimate's time rather than at once, so the count
	// never steps back and no beat is counted twice.
	bt.adjust = err * beatPull
}
