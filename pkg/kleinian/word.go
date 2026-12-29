package kleinian

import (
	"slices"
	"strings"
)

// letters are the maps in a word: A is a undone, and B b.
const letters = "abAB"

// back is the letter that undoes letter x.
func back(x int) int { return (x + 2) % 4 }

// A ring is the order of the letters round the set. ringTorus is that of a group
// whose commutator leaves one place, and ringTrousers that of one made by two maps
// that do so themselves.
type ring [4]int

var (
	ringTorus    = ring{0, 3, 2, 1}
	ringTrousers = ring{0, 2, 3, 1}
)

func (r ring) place(x int) int { return slices.Index(r[:], x) }

// next is the letter that comes turn-th after x, from 0 to 2, along the set.
func (r ring) next(x, turn int) int { return r[(r.place(back(x))+1+turn)%4] }

// turn is which of them y is.
func (r ring) turn(x, y int) int { return (r.place(y) - r.place(back(x)) + 3) % 4 }

// word is a word's letters.
func word(s string) (out []int) {
	for _, l := range s {
		out = append(out, strings.IndexRune(letters, l))
	}
	return out
}

func wordInverse(w []int) []int {
	out := make([]int, len(w))
	for i, x := range w {
		out[len(w)-1-i] = back(x)
	}
	return out
}

// edge is the word that goes on from x with always the first turn, or the last,
// and so ends where the places of the words that begin with x do.
func (r ring) edge(x, turn int) []int {
	out := []int{x}
	for y := r.next(x, turn); y != x; y = r.next(y, turn) {
		out = append(out, y)
	}
	return out
}

// share is how far along the set the word that repeats w for ever is, from 0 to 1.
func (r ring) share(w []int) float64 {
	at, wide := float64(r.place(w[0]))/4, 1.0/4
	for i := 1; i < 60; i++ {
		wide /= 3
		at += wide * float64(r.turn(w[(i-1)%len(w)], w[i%len(w)]))
	}
	return at
}

// repeats are the words that some place of each part of the set is at the end of:
// the parts' ends, the letters alone, and special and special undone from each of
// their letters on. They are in the set's order, by their first letter.
func (r ring) repeats(special string) (out [4][][]int) {
	words := [][]int{}
	for x := range 4 {
		words = append(words, r.edge(x, 0), r.edge(x, 2), []int{x})
	}
	if special != "" {
		w := word(special)
		for _, w := range [][]int{w, wordInverse(w)} {
			for i := range w {
				words = append(words, slices.Concat(w[i:], w[:i]))
			}
		}
	}
	for _, w := range words {
		out[w[0]] = append(out[w[0]], w)
	}
	for x := range out {
		slices.SortStableFunc(out[x], func(v, w []int) int {
			if a, b := r.share(v), r.share(w); a < b-1e-12 {
				return -1
			} else if a > b+1e-12 {
				return 1
			}
			return 0
		})
		out[x] = slices.CompactFunc(out[x], func(v, w []int) bool { d := r.share(v) - r.share(w); return d < 1e-12 && d > -1e-12 })
	}
	return out
}

// FareyWord is the word of slope p / q in a torus, p times a letter b undone and q
// times an a, as evenly mixed as can be: 1 / 15 is a fifteen times and one B.
func FareyWord(p, q int) string {
	out := make([]byte, 0, p+q)
	for i := range p + q {
		if (i+1)*p/(p+q) > i*p/(p+q) {
			out = append(out, 'B')
		} else {
			out = append(out, 'a')
		}
	}
	return string(out)
}

// RileyWord is the word of slope p / q between two maps that leave one place each,
// after L. Keen and C. Series, The Riley slice of Schottky space, 1994, section 2.
func RileyWord(p, q int) string {
	out := make([]byte, 2*q)
	for i := range out {
		letter := i % 2
		if (i+1)*p/q%2 == 1 {
			letter += 2
		}
		out[i] = letters[letter]
	}
	return string(out)
}

// wordMap is the word as one map.
func wordMap(w []int, maps *[4]moebius) moebius {
	m := moebius{1, 0, 0, 1}
	for _, x := range w {
		m = m.times(maps[x])
	}
	return m
}
