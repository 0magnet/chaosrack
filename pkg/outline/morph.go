package outline

import (
	"math"
	"math/cmplx"

	"github.com/0magnet/go-dsp/fft"
)

// Between two outlines every point goes straight from its place on the one to
// its place on the other, so each harmonic does too, and what is between is
// again a closed curve. Which places belong together is chosen first: gone
// round the same way, from where the two are nearest.

const (
	towardPlaces = 2048 // places round that are tried
	towardSteps  = 4    // of Newton's method, from the best of them
	towardAlike  = 1e-6 // of all there is in common, how much better is no better
)

// Toward is c gone round the way from is, begun where the two are nearest all
// the way round, and as loud as from is.
func (c *Cycle) Toward(from *Cycle) *Cycle {
	every, common := c.common(from)
	forward, whole := make([]complex128, len(common)), 0.0
	back := make([]complex128, len(common))
	for i, k := range common {
		a, b := &from.Harmonics[k[0]-1], &c.Harmonics[k[1]-1]
		for axis := range a {
			forward[i] += cmplx.Conj(a[axis]) * b[axis]
			back[i] += cmplx.Conj(a[axis]) * cmplx.Conj(b[axis])
			whole += cmplx.Abs(a[axis]) * cmplx.Abs(b[axis])
		}
	}
	at, near := towardNearest(forward, whole)
	backAt, backNear := towardNearest(back, whole)
	turned := backNear > near+towardAlike*whole
	if turned {
		at = backAt
	}
	out := &Cycle{Harmonics: make([][3]complex128, len(c.Harmonics)), Note: c.Note}
	loud, to := from.Loudness(), c.Loudness()
	size := 1.0
	if to.whole() > 0 && loud.whole() > 0 {
		size = math.Sqrt(loud.whole() / to.whole())
	}
	for k, h := range c.Harmonics {
		on := cmplx.Rect(size, 2*math.Pi*math.Mod(float64(k+1)*at/float64(every), 1))
		for axis, x := range h {
			if turned {
				x = cmplx.Conj(x)
			}
			out.Harmonics[k][axis] = x * on
		}
	}
	return out
}

// common is the harmonics of from and of c that sound at one pitch when both
// play one key, in pairs, and how many of c's lie from one to the next.
func (c *Cycle) common(from *Cycle) (every int, pairs [][2]int) {
	a, b := max(from.Note, 1), max(c.Note, 1)
	shared := a
	for rest := b; rest != 0; {
		shared, rest = rest, shared%rest
	}
	a, b = a/shared, b/shared
	for i := 1; i*a <= len(from.Harmonics) && i*b <= len(c.Harmonics); i++ {
		pairs = append(pairs, [2]int{i * a, i * b})
	}
	return b, pairs
}

// towardNearest is where the sum of x[i-1]·e^(2πi·i·at) has its largest real
// part, the first place of those as good, and that part.
func towardNearest(x []complex128, whole float64) (at, near float64) {
	if !(whole > 0) {
		return 0, 0
	}
	n := towardPlaces
	for n < 4*len(x) {
		n *= 2
	}
	bins := make([]complex128, n)
	copy(bins[1:], x)
	round := fft.IFFT(bins)
	best := 0
	for i, y := range round {
		if real(y) > real(round[best])+towardAlike*whole/float64(n) {
			best = i
		}
	}
	first := float64(best) / float64(n)
	at = first
	for range towardSteps {
		slope, bend := 0.0, 0.0
		for i, y := range x {
			w := 2 * math.Pi * float64(i+1)
			y *= cmplx.Rect(1, w*at)
			slope -= w * imag(y)
			bend -= w * w * real(y)
		}
		if !(bend < 0) {
			break
		}
		at -= slope / bend
	}
	if !(math.Abs(at-first) <= 1/float64(n)) {
		at = first
	}
	for i, y := range x {
		near += real(y * cmplx.Rect(1, 2*math.Pi*float64(i+1)*at))
	}
	return at, near
}

// whole is the loudness of all three axes.
func (l *Loudness) whole() float64 { return l[0][0] + l[1][1] + l[2][2] }

// PairLoudness is the loudness of everything between two outlines, the second
// as Toward has it: of each, and of what they have in common.
type PairLoudness struct{ from, to, both Loudness }

// NewPairLoudness is from's and to's.
func NewPairLoudness(from, to *Cycle) *PairLoudness {
	l := &PairLoudness{from: from.Loudness(), to: to.Loudness()}
	weights := levelWeights(max(from.Note, 1), len(from.Harmonics))
	_, common := to.common(from)
	for _, k := range common {
		a, b := &from.Harmonics[k[0]-1], &to.Harmonics[k[1]-1]
		for i := range a {
			for j := range b {
				x := weights[k[0]-1] * real(a[i]*cmplx.Conj(b[j])) / 2
				l.both[i][j] += x
				l.both[j][i] += x
			}
		}
	}
	return l
}

// Turned is the first two rows of turn at a size that PairGain makes level.
func (l *PairLoudness) Turned(turn [3][3]float64) (m Mix) {
	whole := l.from.whole()
	if !(whole > 0) {
		return m
	}
	for side := range m {
		for a := range m[side] {
			m[side][a] = math.Sqrt(2*levelPower/whole) * turn[side][a]
		}
	}
	return m
}

// Seen is how much of the first outline, of the second and of what they have
// in common is seen, turned by turn: shares of all of the first.
func (l *PairLoudness) Seen(turn [3][3]float64) (seen [3]float64) {
	whole := l.from.whole()
	if !(whole > 0) {
		return seen
	}
	for i, part := range []*Loudness{&l.from, &l.to, &l.both} {
		seen[i] = part.seen(&turn) / whole
	}
	return seen
}

// seen is what is left across and up, turned by turn.
func (l *Loudness) seen(turn *[3][3]float64) (seen float64) {
	for a := range l {
		for b := range l {
			seen += l[a][b] * (turn[0][a]*turn[0][b] + turn[1][a]*turn[1][b])
		}
	}
	return seen
}

// PairShares is how much each part of Seen counts at morph, from 0, the first
// outline, to 1, the second.
func PairShares(morph float64) [3]float64 {
	return [3]float64{(1 - morph) * (1 - morph), morph * morph, morph * (1 - morph)}
}

// PairGain levels a blend of which seen is left. A line seen nearly end on
// fades, as Loudness.Mix has it.
func PairGain(seen float64) float64 { return 1 / math.Sqrt(max(seen, 1.0/(levelBoost*levelBoost))) }

// pairWay is how much of each outline there is at morph.
func pairWay(seen *[3]float64, morph float64) [2]float64 {
	left := 0.0
	for i, share := range PairShares(morph) {
		left += share * seen[i]
	}
	gain := PairGain(left)
	return [2]float64{(1 - morph) * gain, morph * gain}
}

// AxisSilent reports whether nothing of c is along axis.
func (c *Cycle) AxisSilent(axis int) bool {
	for _, h := range c.Harmonics {
		if h[axis] != 0 {
			return false
		}
	}
	return true
}
