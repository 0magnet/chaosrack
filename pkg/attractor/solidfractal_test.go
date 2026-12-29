package attractor

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/solidfractal"
)

// A press picks the place of the solid that is under the hand, one beside it is
// left to turn the view, and a hand drawn off holds the last place.
func TestSolidPicked(t *testing.T) {
	for _, key := range []string{"mandelbulb", "mandelbox", "quatjulia"} {
		f := NewSoundFigure(key).(solidFractal)
		f.Side = 128
		s, c := math.Sincos(0.6)
		view := beampath.View{Across: beampath.Point{c, 0, -s}, Up: beampath.Point{0, 1, 0}, Toward: beampath.Point{s, 0, c}}
		f.SeenFrom(view)
		for range 20 {
			f.FigureNext(1.0 / 60)
		}
		on := func(a, p beampath.Point) float64 { return a[0]*p[0] + a[1]*p[1] + a[2]*p[2] }
		see := func(p [3]float64) (sx, sy, near float64) {
			return 200 + 50*on(view.Across, p), 200 - 50*on(view.Up, p), on(view.Toward, p)
		}
		if !f.Touch(see, 206, 194, "down") {
			t.Errorf("%s: nothing is picked in the middle", key)
			continue
		}
		knobs := f.KnobsTouched()
		at := [3]float64{}
		for i, k := range knobs {
			at[i] = solidfractal.Extent * k.Value
		}
		if x, y, near := see(at); math.Abs(x-206) > 1 || math.Abs(y-194) > 1 || near < 0 {
			t.Errorf("%s: a press at 206, 194 picks what is seen at %.1f, %.1f, %.2f toward the eye", key, x, y, near)
		}
		if !f.Touch(see, 390, 10, "move") || f.KnobsTouched()[0] != knobs[0] {
			t.Errorf("%s: drawn off the solid the hand does not hold", key)
		}
		f.Touch(see, 390, 10, "up")
		if f.Touch(see, 390, 10, "down") {
			t.Errorf("%s: a press beside it picks", key)
		}
		f.Set(key+"-hand", 1)
		if f.Touch(see, 206, 194, "down") {
			t.Errorf("%s: it picks with HAND at turn", key)
		}
	}
}

// Knobs turned far past their ranges, as an endless one can be, leave a frame that
// is made in time and a beam within the ball.
func TestSolidKnobsFarOut(t *testing.T) {
	for _, key := range []string{"mandelbulb", "mandelbox", "quatjulia"} {
		for _, k := range ModelOf(key).Knobs {
			for _, far := range []float32{k.Min - 6*(k.Max-k.Min), k.Max + 6*(k.Max-k.Min)} {
				f := NewSoundFigure(key)
				f.Set(k.ID, far)
				g := f.FigureNext(1.0 / 60)
				for _, p := range g.Points {
					if r := math.Sqrt(p[0]*p[0] + p[1]*p[1] + p[2]*p[2]); !(r < 1.9*solidfractal.Extent) {
						t.Errorf("%s at %v: the beam goes to %v", k.ID, far, p)
						break
					}
				}
			}
		}
	}
}
