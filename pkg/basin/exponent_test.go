package basin

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/harmony"
)

// exponentAt is a word's exponent at a and b from x0, and whether there is one.
func exponentAt(word string, a, b, x0 float64) (float64, bool) {
	v := State{0, x0, a, b}
	return forced(word).exponent(&v)
}

// Exponents that algebra knows: a fixed place's is the log of its slope 2 - r, a
// round of two's half the log of 4 + 2r - r², and that of r = 4 is ln 2 (Ulam and
// von Neumann).
func TestExponentsAreThoseKnown(t *testing.T) {
	for _, c := range []struct {
		word          string
		a, b, x0      float64
		want, atMostB float64
	}{
		{"AB", 4, 4, 0.3, math.Ln2, 0.02},
		{"AABAB", 4, 4, 0.3, math.Ln2, 0.02},
		{"AB", 2.5, 2.5, 0.5, math.Log(0.5), 1e-9},
		{"BBBBBBAAAAAA", 2.5, 2.5, 0.5, math.Log(0.5), 1e-9},
		{"AB", 3.2, 3.2, 0.5, math.Log(4+2*3.2-3.2*3.2) / 2, 1e-9},
		{"AAB", 3.2, 3.2, 0.5, math.Log(4+2*3.2-3.2*3.2) / 2, 1e-3},
		{"AB", 0.5, 0.5, 0.5, math.Log(0.5), 1e-9}, // it dies out
		{"AB", 0.5, 1.5, 0.5, math.Log(0.75) / 2, 1e-9},
		{"AB", 2, 2, 0.5, exponentLow, 0}, // minus infinity
	} {
		got, known := exponentAt(c.word, c.a, c.b, c.x0)
		if !known || math.Abs(got-c.want) > c.atMostB {
			t.Errorf("%s at %v, %v: %v and not %v", c.word, c.a, c.b, got, c.want)
		}
	}
	if _, known := exponentAt("AB", 4.2, 4.2, 0.5); known {
		t.Error("above r = 4 the x go away for good")
	}
}

// Against two million steps counted one by one.
func TestExponentsAgainstLongOnes(t *testing.T) {
	for _, c := range []struct {
		word string
		a, b float64
	}{{"AB", 3.9, 3.6}, {"AABAB", 3.7, 3.95}, {"AABB", 3.95, 3.3}, {"BBBBBBAAAAAA", 3.55, 2.9}, {"ABBBB", 3.1, 3.7}} {
		x, sum, count := 0.5, 0.0, 0
		for i := range 2000000 {
			r := c.a
			if c.word[i%len(c.word)] == 'B' {
				r = c.b
			}
			if i >= 1000 {
				sum, count = sum+math.Log(math.Abs(r*(1-2*x))), count+1
			}
			x = r * x * (1 - x)
		}
		want := sum / float64(count)
		got, _ := exponentAt(c.word, c.a, c.b, 0.5)
		t.Logf("%s at %v, %v: %.4f, and %.4f in the long run", c.word, c.a, c.b, got, want)
		if math.Abs(got-want) > 0.05 {
			t.Errorf("%s at %v, %v: %v and not %v", c.word, c.a, c.b, got, want)
		}
	}
}

// Every word's map has order and chaos, and what it tells of a place is what its
// ticks say.
func TestExponentMapsHaveBoth(t *testing.T) {
	for i := ExponentFirst; Systems[i].Exponent; i++ {
		c := mapped(View{System: i}, 64)
		var kinds [256]int
		for _, end := range c.Ends {
			kinds[end]++
		}
		if kinds[endOrder] < 400 || kinds[endChaos] < 150 || kinds[endOrder]+kinds[endChaos]+kinds[EndGone] != len(c.Ends) {
			t.Errorf("%s: %d in order, %d in chaos", Systems[i].Name, kinds[endOrder], kinds[endChaos])
		}
	}
	v := State{0, 0.5, 3.2, 3.2}
	if _, ticks := forced("AB").settle(&v); math.Abs(ExponentOf(ticks)+0.9163) > 1e-4 {
		t.Errorf("%v ticks", ticks)
	}
}

// The way of a place in order is its round, and is heard at that pitch.
func TestExponentWayIsARound(t *testing.T) {
	e := NewExplorer()
	e.View.System = ExponentFirst
	e.X, e.Y = 0.2, 0.2 // both 3.2, a round of two
	c := e.Cycle()
	if n := len(e.way.states); n != 3 || !e.way.closed {
		t.Fatalf("%d places, a round: %v", n-1, e.way.closed)
	}
	if want := SystemOf(e.View).Pace / 2; c.Hz != want {
		t.Errorf("it sounds at %v, not %v", c.Hz, want)
	}
	e.X, e.Y = 0.9, 0.9 // chaos
	e.Cycle()
	if e.way.closed || len(e.way.states) < exponentShown {
		t.Errorf("chaos goes round in %d", len(e.way.states))
	}
}

// Each of the twelve notes lights a piece of a way, however short, that no other
// note does.
func TestEveryNoteLightsTheWay(t *testing.T) {
	for _, count := range []int{2, 5, 6, 11, 12, 13, 300} {
		for note := range harmony.Classes {
			var level [harmony.Classes]float64
			level[note] = 1
			alone := false
			for i := 1; i < count; i++ {
				for piece := range WayPieces(count) {
					alone = alone || WayLevel(&level, i, piece, count) == 1
				}
			}
			if !alone {
				t.Errorf("note %d lights nothing of %d places", note, count)
			}
		}
	}
}
