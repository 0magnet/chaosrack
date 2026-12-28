package fractalfigure

import "math"

// WaveKinds are the waves, in the order of the TYPE knob, and WaveRing what the
// dial says.
var (
	WaveKinds = []string{"Weierstrass function", "Takagi's blancmange", "random walk", "Cantor's staircase"}
	WaveRing  = []string{"weier", "takagi", "walk", "stair"}
)

// The ends of a Wave's knobs.
const (
	TimesMin = 2
	TimesMax = 7
	TermsMax = 10
)

// waveParts is how many lines a wave is drawn with.
const waveParts = 4096

// Wave is a sum of waves, each Times as fast as the last and Rough as high, or
// a staircase, at a panel's knobs.
type Wave struct {
	Drawing
	Kind, Times, Terms int
	Rough              float64

	made waveMade
}

type waveMade struct {
	kind, times, terms int
	rough              float64
}

// NewWave is a Wave that has heard nothing.
func NewWave() *Wave {
	w := &Wave{Drawing: newDrawing(), Times: 3, Terms: TermsMax, Rough: 0.7}
	w.remake = w.draw
	return w
}

func (w *Wave) draw() {
	now := waveMade{min(max(w.Kind, 0), len(WaveKinds)-1), min(max(w.Times, TimesMin), TimesMax), min(max(w.Terms, 1), TermsMax), min(max(w.Rough, 0), 0.95)}
	if now == w.made && w.ends != nil {
		return
	}
	w.made = now
	line := make([]complex128, waveParts+1)
	lo, hi := math.Inf(1), math.Inf(-1)
	for i := range line {
		x := float64(i) / waveParts
		y := waveHeight(now, x)
		line[i] = complex(x, y)
		lo, hi = min(lo, y), max(hi, y)
	}
	for i, p := range line {
		line[i] = complex(Extent*1.56*(real(p)-0.5), Extent*1.2*((imag(p)-lo)/max(hi-lo, 1e-9)-0.5))
	}
	w.lined(line)
	w.sound()
}

// waveHeight is the wave's height at x, from 0 to 1 across the picture.
func waveHeight(w waveMade, x float64) float64 {
	if w.kind == 3 {
		return staircase(x, w.times, w.terms, w.rough)
	}
	sum, high, fast := 0.0, 1.0, 1.0
	for n := 0; n < w.terms && fast <= waveParts/4; n++ {
		turns := fast * x
		switch w.kind {
		case 0:
			sum += high * math.Cos(2*math.Pi*turns)
		case 1:
			sum += high * math.Abs(turns-math.Round(turns))
		default:
			i := math.Floor(turns)
			a, b := dice(n, int(i)%int(fast)), dice(n, int(i+1)%int(fast))
			sum += high * (a + (b-a)*(turns-i))
		}
		high *= w.rough
		fast *= float64(w.times)
	}
	return sum
}

// dice is a number from -1 to 1 that is always the same for the same place.
func dice(n, i int) float64 {
	h := uint64(n+1)*0x9e3779b97f4a7c15 ^ uint64(i+1)*0xbf58476d1ce4e5b9 //nolint:gosec // both are small and positive
	h ^= h >> 30
	h *= 0x94d049bb133111eb
	h ^= h >> 31
	return float64(h>>11)/(1<<52) - 1
}

// staircase rises in rising parts as wide as each other and is level between
// them, over and over in each. The level parts have flat of the width: two
// rising parts and a third of it are Cantor's.
func staircase(x float64, rising, terms int, flat float64) float64 {
	low, high := 0.0, 1.0
	wide, gap := (1-flat)/float64(rising), flat/float64(rising-1)
	for range terms {
		i := min(int(x/(wide+gap)), rising-1)
		x = (x - float64(i)*(wide+gap)) / wide
		high /= float64(rising)
		low += float64(i) * high
		if x >= 1 {
			return low + high
		}
	}
	return low + high*x
}
