// Package differentialmotion is John Whitney's differential motion: while the
// first dot goes round once, the second goes round twice, the third three
// times, and so on. The stars it passes through are the fractions of a round.
//
// It is from J. Whitney, Digital Harmony, 1980, page 50 and the listing for
// its Column B. That dots play a note where they started is J. Bumgardner's
// Whitney Music Box, https://jbum.com/papers/whitney_paper.pdf.
package differentialmotion

import "math"

// DotsMin and DotsMax are how many dots there can be, and LobesMost how many
// lobes a rose is given.
const (
	DotsMin   = 2
	DotsMax   = 120
	LobesMost = 8
)

// Pattern is where the dots stand.
type Pattern struct {
	Count int
	// Round is how far round dot 1 is, 1 for once.
	Round float64
	// Spread is how the distance from the middle follows a dot's speed: at 1
	// the fastest is outermost, at -1 the slowest, at 0 they share a circle.
	Spread float64
	// Lobes has the distance swing that often in a round, 0 for not.
	Lobes int
}

// Turned is how far round a dot of that speed is, in rounds.
func (p Pattern) Turned(speed float64) float64 { return speed * p.Round }

// Radius is how far out a dot of that speed starts, up to 1.
func (p Pattern) Radius(speed float64) float64 {
	part := speed / float64(p.Count)
	if p.Spread < 0 {
		part = (float64(p.Count) + 1 - speed) / float64(p.Count)
	}
	return 1 - math.Abs(p.Spread)*(1-part)
}

// Place is where a dot of that speed is, from the right and counterclockwise.
func (p Pattern) Place(speed float64) (x, y float64) {
	sin, cos := math.Sincos(2 * math.Pi * p.Turned(speed))
	r := p.Radius(speed)
	if p.Lobes > 0 {
		r *= math.Cos(2 * math.Pi * float64(p.Lobes) * p.Turned(speed))
	}
	return r * cos, r * sin
}

// armBend is how far apart, in rounds, two dots next to one another in an arm
// are at most.
const armBend = 1.0 / 24

// Arms is how many arms the dots stand in, or 0 when no arms are seen: the
// least number for which dots that far apart in speed are nearly in line.
func (p Pattern) Arms() int {
	for arms := 1; arms <= p.Count/3; arms++ {
		if bend := p.Round * float64(arms); math.Abs(bend-math.Round(bend)) <= armBend {
			return arms
		}
	}
	return 0
}

// Crossing is a dot going over the line it started from, Part of the way
// through a move.
type Crossing struct {
	Speed int
	Part  float64
}

// Crossings are the dots that come onto the line, or go over it, when Round
// goes from one value to the other, each once: a dot already on it does not
// count.
func (p Pattern) Crossings(from, to float64) []Crossing {
	const rounding = 1e-9 // of a round, which sums of fractions are off by
	var out []Crossing
	if from == to {
		return nil
	}
	for speed := 1; speed <= p.Count; speed++ {
		a, b := float64(speed)*from, float64(speed)*to
		mark := math.Floor(a+rounding) + 1
		if to < from {
			mark = math.Ceil(a-rounding) - 1
		}
		if to > from && mark <= b+rounding || to < from && mark >= b-rounding {
			out = append(out, Crossing{speed, min(max((mark-a)/(b-a), 0), 1)})
		}
	}
	return out
}
