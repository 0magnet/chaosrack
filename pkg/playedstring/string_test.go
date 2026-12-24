package playedstring

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

// flat is a screen of 100 pixels to the unit, face-on.
func flat(p [3]float64) (x, y, near float64) { return 400 + 100*p[0], 300 - 100*p[1], p[2] }

func at(x float64) float64 { return 400 + 100*Half*(2*x-1) }

// partial is how much of x swings at hz.
func partial(x []float32, hz float64) float64 {
	re, im := 0.0, 0.0
	for i, v := range x {
		s, c := math.Sincos(2 * math.Pi * hz * float64(i) / Rate)
		re, im = re+float64(v)*c, im+float64(v)*s
	}
	return math.Hypot(re, im) / float64(len(x)) * 2
}

// TestPluckedInTheMiddleHasNoEvenPartials has the pitch, and what the place
// takes out.
func TestPluckedInTheMiddleHasNoEvenPartials(t *testing.T) {
	s := NewString()
	s.How, s.Stiff = Pluck, 0
	if s.Touch(flat, at(0.5), 300-200, "down") {
		t.Fatal("a press far off the string took it")
	}
	if !s.Touch(flat, at(0.5), 300, "down") || !s.Touch(flat, at(0.5), 300-60, "move") {
		t.Fatal("the string was not taken")
	}
	if h := s.height(0.5, 0); math.Abs(h-0.6) > 0.01 {
		t.Errorf("pulled 0.6, it stands at %v", h)
	}
	if got := s.Stroke(); got.Sound != nil {
		t.Error("it sounds before it is let go")
	}
	if !s.Touch(flat, 0, 0, "up") {
		t.Fatal("no hand to let go")
	}
	x := s.Stroke().Sound[:Rate/2]
	one, two, three := partial(x, s.Hz()), partial(x, 2*s.Hz()), partial(x, 3*s.Hz())
	if one < 0.05 || two > one/100 || three < one/20 {
		t.Errorf("partials %v %v %v", one, two, three)
	}
}

// TestTheWaveTravels strikes near one end and finds the highest place moving
// along to the other, at the string's own speed slowed.
func TestTheWaveTravels(t *testing.T) {
	s := NewString()
	s.How, s.Stiff, s.Ring = Strike, 0, 100
	s.Touch(flat, at(0.1), 300, "down")
	round := s.Slow / s.Hz() // seconds one round trip is seen to take
	front := func(share float64) float64 {
		// The front is where the string goes from moved to still.
		edge := 0.0
		for i := range 1000 {
			x := float64(i) / 1000
			if math.Abs(s.height(x, share*round)) > 0.25 {
				edge = x
			}
		}
		return edge
	}
	for _, share := range []float64{0.1, 0.2, 0.3, 0.4} {
		if got, want := front(share), 0.1+2*share; math.Abs(got-want) > 0.08 {
			t.Errorf("after %v of a round the wave is at %v, want about %v", share, got, want)
		}
	}
}

// TestTheBowsLoopJoins has no step where it goes round.
func TestTheBowsLoopJoins(t *testing.T) {
	s := NewString()
	s.How = Bow
	s.Touch(flat, at(0.15), 300, "down")
	k := s.Stroke()
	if !k.Loop || !k.Held {
		t.Fatalf("a bow gives %+v", Stroke{Loop: k.Loop, Held: k.Held})
	}
	n := len(k.Sound)
	most := 0.0
	for i := 1; i < n; i++ {
		most = math.Max(most, math.Abs(float64(k.Sound[i]-k.Sound[i-1])))
	}
	if join := math.Abs(float64(k.Sound[0] - k.Sound[n-1])); join > most*1.01 {
		t.Errorf("a step of %v where it joins, %v within", join, most)
	}
	if hz := math.Round(s.Hz()/4) * Rate / float64(n); math.Abs(hz/s.Hz()-1) > 0.001 && math.Abs(hz-s.Hz()) > 0.2 {
		t.Errorf("the loop is at %v Hz, want %v", hz, s.Hz())
	}
	s.Advance(2)
	before := s.height(0.3, s.since)
	s.Touch(flat, 0, 0, "up")
	if after := s.height(0.3, s.since); math.Abs(after-before) > 1e-9 {
		t.Errorf("letting go moves it from %v to %v", before, after)
	}
	if s.Stroke().Held {
		t.Error("still held")
	}
}

// TestOffAndAtRest has the string still, one line, and the hand free to turn it.
func TestOffAndAtRest(t *testing.T) {
	s := NewString()
	if s.Touch(flat, at(0.5), 300, "down") {
		t.Error("with PLAY off a press takes the string")
	}
	var a, b beampath.Path
	s.Beam(&a)
	s.Advance(1)
	s.Beam(&b)
	for i := range a.Vertices {
		if a.Vertices[i] != b.Vertices[i] {
			t.Fatal("it moves by itself")
		}
	}
	for i, l := range a.Lights {
		if l == 0 && i > 1 {
			t.Fatal("the beam is lifted")
		}
	}
	for _, press := range [][2][]int{{nil, {60}}, {{60}, nil}} { // struck, and held by a player
		s := NewString()
		s.Press(press[0], press[1])
		if s.height(0.3, s.Slow/400) == 0 {
			t.Error("a key does not move it")
		}
	}
}

// TestATouchEndsAsItBegan has PLAY turned while the string is held.
func TestATouchEndsAsItBegan(t *testing.T) {
	for _, to := range []How{Off, Bow, Strike} {
		s := NewString()
		s.How = Pluck
		s.Touch(flat, at(0.3), 300, "down")
		s.Touch(flat, at(0.3), 250, "move")
		s.How = to
		s.Touch(flat, at(0.3), 250, "up")
		if s.pulled || s.Stroke().Sound == nil {
			t.Errorf("PLAY turned to %s: the string is still held", Names[to])
		}
	}
}
