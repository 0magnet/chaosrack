package rasterview

import (
	"math"
	"testing"
)

// Place is where on its ramp colorAt takes a color from.
func TestPlaceIsWhereTheColorIsFrom(t *testing.T) {
	g := Gradient{Source: SourceTrail, Colors: 2, Top: [3]float32{1, 1, 1}, Freq: 1}
	for _, shift := range []float32{0, 0.3, -0.7} {
		for _, reverse := range []bool{false, true} {
			g.Shift, g.Reverse, g.Drift = shift, reverse, 0.45
			for v := float32(0); v <= 1; v += 0.05 {
				got, want := g.Place(v), g.colorAt(0, 0, 0, [3]float32{}, [3]float32{}, v)[0]
				if math.Abs(float64(got-want)) > 1e-5 {
					t.Fatalf("shift %g reverse %v at %g: %g, the color is %g", shift, reverse, v, got, want)
				}
			}
		}
	}
	hue := Gradient{Colors: 4, Freq: 1}
	if a, b, c := hue.Place(0), hue.Place(0.5), hue.Place(1); a != 0 || b != 1 || c != 0 {
		t.Errorf("round the hues %g %g %g", a, b, c)
	}
}
