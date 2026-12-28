package vibration

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/bodymode"
)

// Leissa's table 2.5, a free round plate with Poisson's ratio 0.33: k² for so
// many still diameters and circles.
func TestTheRoundPlatesPitches(t *testing.T) {
	for mode, want := range map[Mode]float64{
		{2, 0}: 5.253, {0, 1}: 9.084, {3, 0}: 12.23, {1, 1}: 20.52, {4, 0}: 21.6, {2, 1}: 35.25, {0, 2}: 38.55,
	} {
		if got := RoundPlate.Pitch(mode); math.Abs(got-want) > 0.01*want {
			t.Errorf("%v: k² = %.3f, want %.3f", mode, got, want)
		}
	}
}

// changes counts how often f changes sign.
func changes(f func(at float64) float64) (n int) {
	was := 0.0
	for i := range 2000 {
		if now := f((float64(i) + 0.5) / 2000); now != 0 {
			if was*now < 0 {
				n++
			}
			was = now
		}
	}
	return n
}

func TestTheModesHaveTheirLinesAndCircles(t *testing.T) {
	for lines := range LinesMax + 1 {
		for circles := range CirclesMax + 1 {
			m := Mode{lines, circles}
			if RoundPlate.allowed(m) == m {
				if got := changes(func(r float64) float64 { return bodymode.PlateBentAt(bodymode.Mode(m), r) }); got != circles {
					t.Errorf("the plate %v has %d circles", m, got)
				}
			}
			if got := changes(func(at float64) float64 { return bodymode.Legendre(lines, circles, 2*at-1) }); got != circles {
				t.Errorf("the ball %v has %d circles", m, got)
			}
		}
	}
	// P₂¹ is 3x√(1-x²), and here 3 less.
	if got := bodymode.Legendre(1, 1, 0.6); math.Abs(got-3*0.6*0.8/1) > 1e-12 {
		t.Errorf("P(1, 1) at 0.6 is %v", got)
	}
}

func TestTheModeIsChosenByPitch(t *testing.T) {
	for b := range NumBodies {
		modes := byPitch[b]()
		if modes[0].up != 0 || modes[len(modes)-1].up < 46 {
			t.Errorf("%s goes from %.1f to %.1f", BodyNames[b], modes[0].up, modes[len(modes)-1].up)
		}
		for i, m := range modes {
			if got := b.ModeNear(m.up); math.Abs(b.Pitch(got)-b.Pitch(m.Mode)) > 1e-9*b.Pitch(got) {
				t.Errorf("%s: %d is %v, want %v", BodyNames[b], i, got, m.Mode)
			}
		}
	}
	if got := RoundPlate.ModeNear(0); got != (Mode{2, 0}) {
		t.Errorf("the round plate's lowest is %v", got)
	}
}

func TestThePlatesLowestModesAreTheLowest(t *testing.T) {
	modes := byPitch[RoundPlate]()
	for i, m := range bodymode.PlateModesLowest {
		if modes[i].Mode != Mode(m) {
			t.Errorf("number %d is %v, want %v", i+1, modes[i].Mode, m)
		}
	}
}
