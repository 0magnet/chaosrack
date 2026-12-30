package rasterview

import (
	"image"
	"math"
	"testing"
)

// The two sides of a cut are the picture between them, neither of them all of it,
// drawn on the CPU and recorded for the GPU alike.
func TestTheSidesOfACutAreTheWholePicture(t *testing.T) {
	var points []float32
	var joined []uint16
	for i := range 400 {
		a := float64(i) / 20
		points = append(points, float32(math.Cos(a)), float32(math.Sin(a)), float32(math.Sin(3*a)))
		if i > 0 {
			joined = append(joined, uint16(i-1), uint16(i)) //nolint:gosec // at most 400
		}
	}
	drawn := func(cut Cut, record bool) (n int) {
		v := View{AngleX: 1, Scale: 0.8, Cut: cut}
		m := image.NewRGBA(image.Rect(0, 0, 120, 120))
		if record {
			v.Record = &Lines{}
			v.Render(m, points, joined, Gradient{Colors: 1, Base: [3]float32{1, 1, 1}})
			return len(v.Record.Segments)
		}
		v.Render(m, points, joined, Gradient{Colors: 1, Base: [3]float32{1, 1, 1}})
		for i := 0; i < len(m.Pix); i += 4 {
			if m.Pix[i] > 0 || m.Pix[i+1] > 0 || m.Pix[i+2] > 0 {
				n++
			}
		}
		return n
	}
	for _, record := range []bool{false, true} {
		whole, near, far := drawn(Cut{}, record), drawn(Cut{Side: 1}, record), drawn(Cut{Side: -1}, record)
		if near == 0 || far == 0 || near >= whole || far >= whole || near+far < whole {
			t.Errorf("recorded %v: near %d and far %d of %d", record, near, far, whole)
		}
	}
}
