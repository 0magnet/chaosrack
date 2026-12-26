package attractor

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/geom"
)

// The models of lines draw the same on the page and natively, at every FORM they
// have and the other knobs a third of the way along.
func TestLineModelsAgreeAcrossBuilds(t *testing.T) {
	for _, c := range []struct {
		key      string
		vertices int
		sum      float64
	}{
		{"soapfilm", 10333, 7281.58},
		{"polychora", 773, 956.63},
		{"onesided", 12485, 11022.05},
		{"knots", 6993, 8029.88},
		{"quasicrystal", 7836, 8750.05},
	} {
		m := ModelOf(c.key)
		n, sum := 0, 0.0
		for form := m.Knobs[0].Min; form <= m.Knobs[0].Max; form++ {
			k := []float64{float64(form)}
			for _, knob := range m.Knobs[1:] {
				k = append(k, float64(knob.Min+(knob.Max-knob.Min)/3))
			}
			l := m.Lines(k, false)
			n += len(l.Vertices) / 3
			for _, v := range l.Vertices {
				sum += math.Abs(float64(v))
			}
		}
		if n != c.vertices || math.Abs(sum-c.sum) > 1e-4*sum {
			t.Errorf("{%q, %d, %.2f},", c.key, n, sum)
		}
	}
}

// No model of lines has more corners than an index can name, however its knobs
// are set, and none is empty.
func TestLineModelsFitTheirIndices(t *testing.T) {
	for _, key := range []string{"soapfilm", "polychora", "onesided", "knots", "quasicrystal"} {
		m := ModelOf(key)
		for form := m.Knobs[0].Min; form <= m.Knobs[0].Max; form++ {
			least, most := []float64{float64(form)}, []float64{float64(form)}
			for _, knob := range m.Knobs[1:] {
				least, most = append(least, float64(knob.Min)), append(most, float64(knob.Max))
			}
			for _, k := range [][]float64{least, most} {
				l := m.Lines(k, false)
				if n := len(l.Vertices) / 3; n == 0 || n > geom.MaxVertices || len(l.Indices) < 2 {
					t.Errorf("%s at %v has %d corners and %d ends of lines", key, k, n, len(l.Indices))
				}
			}
		}
	}
}
