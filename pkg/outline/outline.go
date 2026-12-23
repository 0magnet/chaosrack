// Package outline makes a waveform of a closed curve in space. Once round the
// curve is one cycle of the sound, and where it is across and up, as it is
// turned, are the left and the right. An oscilloscope with the left across and
// the right up draws the curve back.
//
// The curve is kept as the Fourier series of its three coordinates. Turning
// it only mixes the three, so a turn is heard as it is made, and a note can
// leave out the harmonics too high for it.
package outline

import (
	"math"
	"math/cmplx"

	"github.com/0magnet/chaosrack/pkg/meters"
)

// Point is a place in space: across, up, and towards the viewer.
type Point = [3]float64

// HarmonicsMost is the most harmonics of a model's outline that are played:
// 7 kHz on the lowest key, and all there is to hear on the rest.
const HarmonicsMost = 256

// Cycle is a closed curve as its harmonics: at t of the way round it is at the
// sum over k of the real part of Harmonics[k-1]·e^(2πikt). It has no middle,
// so its sound has no constant part.
type Cycle struct {
	Harmonics [][3]complex128
	// Note is the harmonic that sounds at the key's own pitch: 1, but for the
	// figure of a chord, whose lowest note goes round several times in one
	// cycle.
	Note int
}

// At is where the curve is, t of the way round.
func (c *Cycle) At(t float64) (p Point) {
	for k, h := range c.Harmonics {
		s, cs := math.Sincos(2 * math.Pi * float64(k+1) * t)
		for a := range p {
			p[a] += real(h[a])*cs - imag(h[a])*s
		}
	}
	return p
}

// Points is n places round the curve, the first not said again.
func (c *Cycle) Points(n int) []Point {
	out := make([]Point, n)
	for i := range out {
		out[i] = c.At(float64(i) / float64(n))
	}
	return out
}

// CyclePolygon is the closed polygon through corners, gone round at an even
// speed. Its series is worked out exactly, so none of its corners folds back.
// False with nothing to go round.
func CyclePolygon(corners []Point) (*Cycle, bool) {
	n := len(corners)
	at := make([]float64, n+1)
	for i, p := range corners {
		at[i+1] = at[i] + distance(p, corners[(i+1)%n])
	}
	if n < 2 || !(at[n] > 1e-9) {
		return nil, false
	}
	c := &Cycle{Harmonics: make([][3]complex128, HarmonicsMost), Note: 1}
	for i, p := range corners {
		span := (at[i+1] - at[i]) / at[n]
		if span <= 0 {
			continue
		}
		var slope Point
		for a := range slope {
			slope[a] = (corners[(i+1)%n][a] - p[a]) / span
		}
		// The series of a line's piece, by parts: the ends cancel round the
		// curve and the slope is left.
		step0 := cmplx.Rect(1, -2*math.Pi*at[i]/at[n])
		step1 := cmplx.Rect(1, -2*math.Pi*at[i+1]/at[n])
		turn0, turn1 := step0, step1
		for k := range c.Harmonics {
			e, w := turn1-turn0, 2*math.Pi*float64(k+1)
			for a, m := range slope {
				m *= 2 / (w * w)
				c.Harmonics[k][a] += complex(m*real(e), m*imag(e))
			}
			turn0, turn1 = turn0*step0, turn1*step1
		}
	}
	return c, true
}

// CycleSampled is the closed curve through points taken at even times, the
// first not said again, with as many harmonics as they settle.
func CycleSampled(points []Point) *Cycle {
	n := len(points)
	c := &Cycle{Harmonics: make([][3]complex128, min(HarmonicsMost, max((n-1)/2, 0))), Note: 1}
	for i, p := range points {
		step := cmplx.Rect(1, -2*math.Pi*float64(i)/float64(n))
		turn := step * complex(2/float64(n), 0)
		for k := range c.Harmonics {
			for a, x := range p {
				c.Harmonics[k][a] += complex(x*real(turn), x*imag(turn))
			}
			turn *= step
		}
	}
	return c
}

func distance(a, b Point) float64 {
	return math.Sqrt((a[0]-b[0])*(a[0]-b[0]) + (a[1]-b[1])*(a[1]-b[1]) + (a[2]-b[2])*(a[2]-b[2]))
}

// levelHz is the key a cycle is leveled at, middle C, and levelRate the sample
// rate its weighting is worked out for.
const (
	levelHz   = 261.6256
	levelRate = 48000
	levelMost = 20000 // hertz: nothing over this is heard
)

// levelWeights is how much harmonic k of middle C over note counts towards how
// loud it is heard, in power against middle C itself (ITU-R BS.1770).
func levelWeights(note, harmonics int) []float64 {
	out, middle := make([]float64, harmonics), meters.KWeightingGainDB(levelHz, levelRate)
	for k := range out {
		if hz := levelHz * float64(k+1) / float64(note); hz < levelMost {
			out[k] = math.Pow(10, (meters.KWeightingGainDB(hz, levelRate)-middle)/10)
		}
	}
	return out
}

// Loudness is how loud each pair of axes is together: what a turn needs to
// level what it makes.
type Loudness [3][3]float64

// Loudness is c's.
func (c *Cycle) Loudness() (l Loudness) {
	for k, w := range levelWeights(max(c.Note, 1), len(c.Harmonics)) {
		h := &c.Harmonics[k]
		for a := range l {
			for b := range l {
				l[a][b] += w * real(h[a]*cmplx.Conj(h[b])) / 2
			}
		}
	}
	return l
}

// levelPower is the power each side is leveled to: a circle's, which is a
// sine of height 1 on each.
const levelPower = 0.5

// levelBoost is the most a turn is made louder than the curve's own size would
// have it, as an amplitude: a flat curve seen along its edge, which is only a
// line then, is heard as loud, and a straight line seen end on fades away.
const levelBoost = 8

// Mix is how much of each axis goes to the left and to the right.
type Mix [2][3]float64

// Mix is the curve turned by turn, its rows across, up and towards the
// viewer: leveled, so that it is as loud whatever the curve and the turn.
func (l *Loudness) Mix(turn [3][3]float64) Mix {
	whole, seen := 0.0, 0.0
	for a := range l {
		whole += l[a][a]
		for b := range l {
			seen += l[a][b] * (turn[0][a]*turn[0][b] + turn[1][a]*turn[1][b])
		}
	}
	if !(whole > 0) {
		return Mix{}
	}
	gain := math.Sqrt(2 * levelPower / max(seen, whole/(levelBoost*levelBoost)))
	var m Mix
	for side := range m {
		for a := range m[side] {
			m[side][a] = gain * turn[side][a]
		}
	}
	return m
}

// Facing is no turn: the curve as it is.
var Facing = [3][3]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}

// Of is the left and the right of the curve at p.
func (m *Mix) Of(p Point) (l, r float64) {
	return m[0][0]*p[0] + m[0][1]*p[1] + m[0][2]*p[2], m[1][0]*p[0] + m[1][1]*p[1] + m[1][2]*p[2]
}

// ShareUnder is how much of the curve, as a share of its power, is in the
// harmonics up to most.
func (c *Cycle) ShareUnder(most int) float64 {
	each, whole := c.strengths()
	under := 0.0
	for _, x := range each[:min(most, len(each))] {
		under += x
	}
	if whole == 0 {
		return 0
	}
	return under / whole
}
