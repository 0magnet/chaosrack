package outline

import (
	"errors"
	"math"
	"math/cmplx"
)

// The figure of a sound is a curve that goes round and round, and comes back
// exactly only if the sound repeats exactly. Heard finds how long once round
// takes and makes the closed curve nearest to it.
//
// A chord in equal temperament never repeats: its third comes round a little
// early. Every sine in the figure is then moved to the nearest whole number of
// turns in the cycle, which is a few cents, and keeps its strength and its
// place in the turn where the sound repeats best.

const (
	heardShortest = 1.0 / 4000 // seconds, the shortest cycle looked for
	heardLongest  = 0.08       // and the longest
	heardClosed   = 0.05       // of the power, how far off a cycle may come back and be the one
	heardOpen     = 0.35       // and past this there is no cycle
	heardAlike    = 1.3        // how much worse than the best a shorter cycle may be
	heardCoarse   = 12000      // samples a second it is first looked for at
	heardTurns    = 4          // cycles the harmonics are measured over
	heardSparse   = 5          // one sample in this many is looked at once the place is about known
	heardShare    = 0.08       // of the strongest's power, the lowest note's at least
	heardQuiet    = 1e-9       // the power of silence
)

// Why a sound's figure is not made an outline.
var (
	ErrHeardSilent = errors.New("the model hears no sound: send the Keys to RACK L and R in the Mixer, and hold a chord")
	ErrHeardOpen   = errors.New("the figure does not close: the sound does not repeat")
)

// Closing is what was done to a figure to close it.
type Closing struct {
	Seconds float64 // once round
	// Cents is how far the strongest harmonics were moved, at most.
	Cents float64
}

// Heard is the closed outline of a figure drawn by sound: points of it at rate
// a second, in the order they were heard.
func Heard(points []Point, rate float64) (*Cycle, Closing, error) {
	x := centered(points)
	if len(x) < 64 {
		return nil, Closing{}, ErrHeardSilent
	}
	whole := 0.0
	for _, p := range x {
		whole += dot(p, p)
	}
	if whole/float64(len(x)) < heardQuiet {
		return nil, Closing{}, ErrHeardSilent
	}
	period, ok := heardPeriod(x, rate)
	if !ok {
		return nil, Closing{}, ErrHeardOpen
	}
	c, cents := heardCycle(x, period)
	c.Note = c.lowestStrong(heardShare)
	return c, Closing{Seconds: period / rate, Cents: cents}, nil
}

func dot(a, b Point) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

// centered is points about their middle.
func centered(points []Point) []Point {
	var mid Point
	for _, p := range points {
		for a := range mid {
			mid[a] += p[a] / float64(len(points))
		}
	}
	out := make([]Point, len(points))
	for i, p := range points {
		out[i] = Point{p[0] - mid[0], p[1] - mid[1], p[2] - mid[2]}
	}
	return out
}

// apart is how far x is from itself lag samples later, of its power: 0 where it
// is the same, 1 where it has nothing to do with it. One sample in every is
// looked at.
func apart(x []Point, lag float64, every int) float64 {
	whole := int(lag)
	f := lag - float64(whole)
	gap, power := 0.0, 0.0
	for i := 0; i+whole+1 < len(x); i += every {
		a, b, c := &x[i], &x[i+whole], &x[i+whole+1]
		for k := range a {
			y := b[k] + (c[k]-b[k])*f
			gap += (a[k] - y) * (a[k] - y)
			power += a[k]*a[k] + y*y
		}
	}
	if power == 0 {
		return 1
	}
	return gap / power
}

// heardPeriod is how long once round x is, in samples: the shortest that comes
// back all but exactly, or while none does the shortest of about the best.
func heardPeriod(x []Point, rate float64) (float64, bool) {
	every := max(int(rate/heardCoarse), 1)
	coarse := make([]Point, 0, len(x)/every)
	for i := 0; i+every <= len(x); i += every {
		var p Point
		for _, q := range x[i : i+every] {
			for a := range p {
				p[a] += q[a] / float64(every)
			}
		}
		coarse = append(coarse, p)
	}
	r := rate / float64(every)
	longest := min(int(heardLongest*r), len(coarse)/2-1)
	off := make([]float64, longest+2)
	for lag := range off {
		off[lag] = apart(coarse, float64(lag), 1)
	}
	// The places it is most like itself, once it has first been unlike.
	type place struct{ lag, off float64 }
	var places []place
	best, left := math.Inf(1), false
	for lag := max(int(heardShortest*r), 1); lag <= longest; lag++ {
		left = left || off[lag] > heardOpen
		if !left || off[lag] > off[lag-1] || off[lag] > off[lag+1] || off[lag] > heardOpen {
			continue
		}
		at, gap := heardFinest(x, float64(lag*every), float64(every))
		places = append(places, place{at, gap})
		best = min(best, gap)
	}
	for _, p := range places {
		if p.off <= heardClosed {
			return p.lag, true
		}
	}
	for _, p := range places {
		if p.off <= heardAlike*best+0.01 {
			return p.lag, true
		}
	}
	return 0, false
}

// heardFinest is the lag within reach of about at which x is most like itself.
func heardFinest(x []Point, about, reach float64) (lag, off float64) {
	lo, hi := max(about-1.5*reach, 1), about+1.5*reach
	for range 30 {
		a, b := lo+(hi-lo)*0.382, lo+(hi-lo)*0.618
		if apart(x, a, heardSparse) <= apart(x, b, heardSparse) {
			hi = b
		} else {
			lo = a
		}
		if hi-lo < 1e-3 {
			break
		}
	}
	lag = (lo + hi) / 2
	return lag, apart(x, lag, heardSparse)
}

// heardSteadiest is where the turns cycles begin that repeat best. A page
// misses a few milliseconds of its own sound now and then, and a cycle
// measured across the gap would lose notes.
func heardSteadiest(x []Point, period, turns float64) float64 {
	room := float64(len(x)) - turns*period
	if turns < 2 || room < period/2 {
		return room / 2
	}
	lag := int(math.Round(period))
	sums := make([]float64, len(x)-lag+1)
	for i := range len(x) - lag {
		gap := 0.0
		for a := range x[i] {
			d := x[i][a] - x[i+lag][a]
			gap += d * d
		}
		sums[i+1] = sums[i] + gap
	}
	best, least := 0.0, math.Inf(1)
	for from := 0.0; from <= room; from += period / 4 {
		end := min(int(from+turns*period)-lag, len(sums)-1)
		if gap := sums[end] - sums[int(from)]; gap < least {
			best, least = from, gap
		}
	}
	return best
}

// heardCycle is the harmonics of the cycle period samples long that x repeats
// best, and how far in cents the strongest were from it.
func heardCycle(x []Point, period float64) (*Cycle, float64) {
	turns := min(math.Floor(float64(len(x)-1)/period), heardTurns)
	from := heardSteadiest(x, period, turns)
	c := &Cycle{Harmonics: heardHarmonics(x, from, turns, period, HarmonicsMost), Note: 1}
	each, _ := c.strengths()
	loudest := 0.0
	for _, s := range each {
		loudest = max(loudest, s)
	}
	var strong []int
	for k, s := range each {
		if s > 0 && s >= codeNamed*loudest {
			strong = append(strong, k)
		}
	}
	if len(strong) == 0 {
		return c, 0
	}
	// A sine that is a little off a whole number of turns has moved on, a
	// while later.
	turns = max(turns-1, 1)
	most := strong[len(strong)-1] + 1
	before := heardHarmonics(x, from, turns, period, most)
	after := heardHarmonics(x, from+min(period, float64(len(x))-from-turns*period), turns, period, most)
	cents := 0.0
	for _, k := range strong {
		if k >= len(before) || k >= len(after) {
			break
		}
		axis := 0
		for a, h := range c.Harmonics[k] {
			if cmplx.Abs(h) > cmplx.Abs(c.Harmonics[k][axis]) {
				axis = a
			}
		}
		off := cmplx.Phase(after[k][axis]*cmplx.Conj(before[k][axis])) / (2 * math.Pi)
		cents = max(cents, math.Abs(1200*math.Log2(1+off/float64(k+1))))
	}
	return c, cents
}

// heardHarmonics is the harmonics of a cycle period samples long, measured
// over turns of them from sample from of x on, their turns counted from x's
// beginning. It is the first most of them.
func heardHarmonics(x []Point, from, turns, period float64, most int) [][3]complex128 {
	out := make([][3]complex128, max(min(int(period/2)-1, most), 1))
	n := turns * period
	for i := int(math.Ceil(from)); i < len(x) && float64(i) < from+n; i++ {
		// Under a window that lets each sine be a little off its place, and
		// hears nothing of the ones beside it.
		w := (1 - math.Cos(2*math.Pi*(float64(i)-from)/n)) * 2 / n
		step := cmplx.Rect(1, -2*math.Pi*float64(i)/period)
		turn := step
		for k := range out {
			for a, y := range x[i] {
				out[k][a] += complex(w*y, 0) * turn
			}
			turn *= step
		}
	}
	return out
}
