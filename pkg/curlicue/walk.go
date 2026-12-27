// Package curlicue walks equal steps whose turn grows by the same amount every
// time: the partial sums of exp(i pi theta n^2), which curl up into spirals
// that are strung together into larger ones.
package curlicue

import "math"

// StepsMin and StepsMax are the ends of how many steps are walked.
const (
	StepsMin = 10
	StepsMax = 5000
)

// Way is which way step n goes, from 0, as a part of a full turn: half of theta
// times n squared. From one step to the next it turns by theta more each time.
func Way(theta float64, n int) float64 {
	way := math.Mod(theta*float64(n)*float64(n)/2, 1)
	if way < 0 {
		way++
	}
	return way
}

// Walk is the places from the start on, one step apart.
func Walk(theta float64, steps int) [][2]float64 {
	out := make([][2]float64, 1, steps+1)
	var at [2]float64
	for n := range steps {
		sin, cos := math.Sincos(2 * math.Pi * Way(theta, n))
		at[0], at[1] = at[0]+cos, at[1]+sin
		out = append(out, at)
	}
	return out
}
