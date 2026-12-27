// Package remaindercircle draws a sequence's remainders as chords of a circle:
// m points stand on it, and the beam joins them in the order the remainders of
// the sequence come up, or joins each point n to k*n.
package remaindercircle

import (
	"math"

	"github.com/0magnet/pisano/pkg/pisano"
)

const (
	// ModMin is the fewest points on the circle.
	ModMin = 2
	// ModMax is the most.
	ModMax = 300
	// TimesMax is the most each point is multiplied by.
	TimesMax = 100
)

// Sequence is what decides which points are joined.
type Sequence int

// The sequences, in the order SEQ has them, the Turtle Path's.
const (
	SequenceFibonacci Sequence = iota
	SequenceLucas
	SequenceTriangular
	SequenceNaturals
	SequencePrimes
	// SequenceTimes is no sequence: each point n is joined to k times n.
	SequenceTimes
)

// SequenceNames are their names.
var SequenceNames = []string{"fib", "lucas", "tri", "nat", "prime", "k times n"}

// sequences are pisano's, of all but SequenceTimes.
var sequences = []func() pisano.Sequence{
	pisano.Fibonacci, pisano.Lucas, pisano.Triangular, pisano.Naturals, pisano.Primes,
}

// Chord is a line across the circle: the places on it that it goes from and to,
// in points from 0, which need not be whole.
type Chord struct{ From, To float64 }

// Remainders are the remainders of s times mul with m, once round where they
// repeat. What m and mul have in common shortens the round, since only the rest
// of m is left to count to. No round of the Fibonacci numbers is longer than 6m
// (P. Freyd and K. Brown, 1992), and the primes, which have none, are followed
// for that long.
func Remainders(s Sequence, m, mul int) pisano.Period {
	common := m
	for a := mul; a != 0; {
		common, a = a, common%a
	}
	rest := m / common
	p := pisano.Compute(sequences[s](), rest, 6*m+1)
	for i := range p.Terms {
		p.Terms[i] = common * (p.Terms[i] * (mul / common) % rest)
	}
	return p
}

// ChordsInOrder join the terms of p one after another, and the last to the
// first where they repeat. A remainder that comes twice running is no line.
func ChordsInOrder(p pisano.Period) (out []Chord) {
	last := len(p.Terms)
	if !p.Bounded {
		last--
	}
	for i := range last {
		if a, b := p.Terms[i], p.Terms[(i+1)%len(p.Terms)]; a != b {
			out = append(out, Chord{float64(a), float64(b)})
		}
	}
	return out
}

// ChordsTimes join each of m points n to k*n, which falls between two points
// when k is no whole number.
func ChordsTimes(m int, k float64) []Chord {
	out := make([]Chord, m)
	for n := range out {
		out[n] = Chord{float64(n), math.Mod(k*float64(n), float64(m))}
	}
	return out
}

// Place is where a place of m is on a circle 1 in radius, as a clock has it:
// 0 at the top and on to the right.
func Place(at float64, m int) (x, y float64) {
	y, x = math.Cos(2*math.Pi*at/float64(m)), math.Sin(2*math.Pi*at/float64(m))
	return x, y
}

// Touch is where the chord from part of the way round to k times as far touches
// the curve that all such chords touch: k parts of the way from its far end to
// its near one, of k+1. That curve is an epicycloid with k-1 cusps.
func Touch(part, k float64) (x, y float64) {
	sin, cos := math.Sincos(2 * math.Pi * part)
	far, up := math.Sincos(2 * math.Pi * part * k)
	return (k*sin + far) / (k + 1), (k*cos + up) / (k + 1)
}
