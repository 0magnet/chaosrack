// Package padic is the other way of measuring whole numbers: by how many
// times a prime divides them. Numbers whose difference has many factors of
// the prime are close, and that closeness is a tree.
//
// See R. Paterson, Introduction to the p-adic numbers, Bristol 2024, sections
// 1.1 and 1.2, and for the tree arXiv:1110.0496, section 3.3 and figure 6.
package padic

import "math"

// Primes are the ones the model offers.
var Primes = []int{2, 3, 5, 7}

// Valuation is how many times p divides n. Zero is divided by p without end,
// and most is what it counts as.
func Valuation(n, p, most int) int {
	if n == 0 {
		return most
	}
	v := 0
	for n%p == 0 && v < most {
		n /= p
		v++
	}
	return v
}

// Size is the p-adic absolute value of n, p to the minus Valuation, 0 for 0.
func Size(n, p int) float64 {
	if n == 0 {
		return 0
	}
	return math.Pow(float64(p), -float64(Valuation(n, p, 64)))
}

// Steps is how many branches lie between numbers m and n on a tree of so many
// levels: up from m to where they part, and down again to n.
func Steps(m, n, p, levels int) int {
	return 2 * (levels - Valuation(m-n, p, levels))
}

// Power is p to the k.
func Power(p, k int) int {
	n := 1
	for range k {
		n *= p
	}
	return n
}

// harmonics are the whole numbers nearest the twelve notes from C up, taking
// C as 16: the harmonics 16 to 30 of a C four octaves down. G is 24, a factor
// of 3; E is 20, a factor of 5; A sharp is 28, a factor of 7.
var harmonics = [12]int{16, 17, 18, 19, 20, 21, 23, 24, 25, 27, 28, 30}

// harmonicOctave is the octave of keys harmonics are the numbers of, middle
// C's.
const harmonicOctave = 60 / 12

// KeyNumber is the number the MIDI key plays. An octave up is twice the
// number, and an octave down half of it while that is whole.
func KeyNumber(key int) int {
	n := harmonics[(key%12+12)%12]
	octave := int(math.Floor(float64(key)/12)) - harmonicOctave
	for ; octave > 0; octave-- {
		n *= 2
	}
	for ; octave < 0 && n%2 == 0; octave++ {
		n /= 2
	}
	return n
}
