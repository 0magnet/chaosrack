package keysynth

import (
	"math"
	"testing"
)

// A chord slides from one place, the last note before it, and a glide of 0 is
// none.
func TestAChordSlidesFromTheNoteBeforeIt(t *testing.T) {
	var g GlideNote
	if s := g.Struck(60, 0, 0.5); s != (Slide{}) {
		t.Errorf("the first note slides %+v", s)
	}
	for i, m := range []int{64, 67} {
		if s := g.Struck(m, 1+0.01*float64(i), 0.5); s != (Slide{float64(100 * (60 - m)), 0.5}) {
			t.Errorf("note %d of the chord slides %+v", m, s)
		}
	}
	if s := g.Struck(72, 2, 0); s != (Slide{}) {
		t.Errorf("a glide of 0 slides %+v", s)
	}
	s := Slide{-1200, 2}
	if s.Cents(-1) != -1200 || s.Cents(1) != -600 || s.Cents(2) != 0 {
		t.Error("the slide is not a straight line to the note")
	}
}

func TestTouchAtZeroChangesNothing(t *testing.T) {
	var e Expression
	for x := 0.0; x <= 1; x += 0.1 {
		if e.TouchVelocity(x) != 1 || e.TouchBright(x) != 1 {
			t.Fatalf("at %v the key is struck at %v and as bright as %v", x, e.TouchVelocity(x), e.TouchBright(x))
		}
	}
	e.Touch = 1
	if e.TouchVelocity(1) != 1 || math.Abs(e.TouchVelocity(0)-math.Pow(0.2, 1.5)) > 1e-12 || e.TouchBright(1) != 1 {
		t.Error("the foot of a key is not a full strike, or its top not a soft one")
	}
	if b := e.TouchBright(VelocityGain(64)); b > 0.3 || b < 0.2 {
		t.Errorf("half a velocity opens the filter %v", b)
	}
}
