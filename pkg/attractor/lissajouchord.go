package attractor

import (
	"math"
	"slices"
)

// LissajousChordMax is the largest number a chord's ratio may hold.
const LissajousChordMax = 20

// lissajousChordCents is how far a note may sit from its ratio and still be
// read as it. Equal temperament puts the major third 14 cents off 5:4.
const lissajousChordCents = 20

// LissajousChord reduces held notes, MIDI numbers, to the beam's a:b:c, the
// nearest small whole numbers to their frequencies within 20 cents, no
// number over 20. A major triad is 4:5:6 and a minor one 10:12:15. The
// lowest three notes count. One note is 1:1:2, and two are their ratio p:q
// with c the lower note an octave up. ok is false with no notes.
func LissajousChord(notes []int) (a, b, c int, ok bool) {
	ns := slices.Clone(notes)
	slices.Sort(ns)
	ns = slices.Compact(ns)
	if len(ns) > 3 {
		ns = ns[:3]
	}
	for i := 1; i < len(ns); i++ {
		for ns[i]-ns[0] > 48 { // over 20 times the lowest: fold it down
			ns[i] -= 12
		}
	}
	slices.Sort(ns)
	ns = slices.Compact(ns)
	switch len(ns) {
	case 0:
		return 0, 0, 0, false
	case 1:
		return 1, 1, 2, true
	}
	k := chordRatio(ns)
	if len(k) == 2 {
		c := 2 * k[0]
		if c > LissajousChordMax {
			c = k[0]
		}
		return k[0], k[1], c, true
	}
	return k[0], k[1], k[2], true
}

// chordRatio is the smallest whole numbers in the ratio of ns's frequencies,
// ns sorted and distinct: the first within the tolerance, or the closest.
func chordRatio(ns []int) []int {
	f := make([]float64, len(ns))
	for i, n := range ns {
		f[i] = math.Exp2(float64(n-ns[0]) / 12)
	}
	var best []int
	bestOff := math.Inf(1)
	for q := 1; float64(q)*f[len(f)-1] <= LissajousChordMax+0.5; q++ {
		k := make([]int, len(f))
		off := 0.0
		for i, fi := range f {
			k[i] = max(int(math.Round(float64(q)*fi)), 1)
			off = max(off, math.Abs(1200*math.Log2(float64(k[i])/(float64(q)*fi))))
		}
		if k[len(k)-1] > LissajousChordMax {
			break
		}
		if off <= lissajousChordCents {
			return k
		}
		if off < bestOff {
			best, bestOff = k, off
		}
	}
	return best
}

// LissajousKeysID is the Lissajous model's KEYS switch, the first of the
// head's switches while it is on show, and LissajousKeysLink its link key.
const (
	LissajousKeysID   = "lissajou-keys"
	LissajousKeysLink = "ljk"
)
