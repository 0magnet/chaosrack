package controlhand

import (
	"math"
	"testing"
)

// fingerSteps is the steps a finger makes going round at radius r through deg
// degrees, two degrees a move.
func fingerSteps(f *FingerTurn, r, from, deg, detent float64) int {
	n, dir := 0, 1.0
	if deg < 0 {
		dir = -1
	}
	for a := 2.0; a <= math.Abs(deg); a += 2 {
		s, c := math.Sincos((from + dir*a) * math.Pi / 180)
		f.Move(r*c, r*s)
		for d := f.Step(detent); d != 0; d = f.Step(detent) {
			n += d
		}
	}
	return n
}

func TestAFingersTapTurnsNothing(t *testing.T) {
	f := FingerPress(4, 0, 15)
	for _, p := range [][2]float64{{4, 4}, {-1, 3}, {0, -4}, {5, -2}} {
		f.Move(p[0], p[1])
		if f.Step(3) != 0 || f.Moving() {
			t.Fatalf("a wobble to %v turned the knob", p)
		}
	}
}

func TestAFingersTurnStepsByItsAngle(t *testing.T) {
	for _, r := range []float64{10, 15, 40} {
		for _, deg := range []float64{180, -180} {
			f := FingerPress(r, 0, r)
			want := int(deg / 30)
			if n := fingerSteps(&f, r, 0, deg, 30); n != want {
				t.Errorf("%v degrees at radius %v made %d steps, want %d", deg, r, n, want)
			}
		}
	}
}

// Off the knob a turn goes on, by the angle and so with finer control.
func TestAFingerOffTheKnobGoesOnTurning(t *testing.T) {
	f := FingerPress(12, 0, 12)
	n := fingerSteps(&f, 12, 0, 64, 30)
	s, c := math.Sincos(64 * math.Pi / 180)
	f.Move(80*c, 80*s)
	n += fingerSteps(&f, 80, 64, 64, 30)
	if n != 4 {
		t.Errorf("128 degrees, half of it off the knob, made %d steps, want 4", n)
	}
}

func TestAFingerAcrossTheMiddleTurnsLittle(t *testing.T) {
	f := FingerPress(-14, 1, 15)
	for x := -13.0; x <= 14; x++ {
		f.Move(x, 1)
	}
	if math.Abs(f.turned) > 60 {
		t.Errorf("a straight line past the middle turned it %v degrees", f.turned)
	}
}

func TestAFingersDetentIsWideEnough(t *testing.T) {
	if d := FingerDetentDeg(112, 10.5); d < 30 || d > 45 {
		t.Errorf("112 options on a knob 21 pixels wide step every %v degrees", d)
	}
	if d := FingerDetentDeg(4, 10.5); d != 90 {
		t.Errorf("4 options step every %v degrees, want the mouse's 90", d)
	}
}

func TestFingerStrayed(t *testing.T) {
	f := FingerPress(10, 0, 12)
	for _, at := range []struct {
		x, y    float64
		strayed bool
	}{{11, 0, false}, {11, 1, false}, {10, 3, true}, {10, 4, false}, {10, 6, true}} {
		f.Move(at.x, at.y)
		if got := f.Strayed(); got != at.strayed {
			t.Errorf("at %v, %v strayed is %v", at.x, at.y, got)
		}
	}
}
