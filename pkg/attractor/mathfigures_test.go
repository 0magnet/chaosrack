package attractor

import (
	"math"
	"testing"
)

// The Math models draw the same picture on the page and natively: these tests
// run in both builds, against one table.
func TestMathFiguresAgreeAcrossBuilds(t *testing.T) {
	for _, c := range []struct {
		key      string
		solid    bool
		vertices int
		sum      float64
	}{
		{"padic", false, 6484, 26444.44},
		{"padic", true, 6504, 31142.74},
		{"bands", false, 3068, 12834.87},
		{"bands", true, 2714, 13143.93},
		{"unitdist", false, 12440, 44696.67},
		{"unitdist", true, 9136, 40183.82},
	} {
		fig := NewSoundFigure(c.key).(SoundSurface)
		for _, k := range ModelOf(c.key).Knobs {
			if !fig.Set(k.ID, k.Def) {
				t.Errorf("%s has no use for its knob %s", c.key, k.ID)
			}
		}
		dim := float32(0)
		if c.solid {
			dim = 1
		}
		fig.Set(c.key+"-dim", dim)
		sum := 0.0
		s := fig.SurfaceNext(0)
		for range 90 {
			s = fig.SurfaceNext(1.0 / 60)
		}
		for _, v := range s.Verts {
			sum += math.Abs(float64(v))
		}
		if n := len(s.Verts) / 5; n != c.vertices || math.Abs(sum-c.sum) > 1e-5*sum {
			t.Errorf("{%q, %v, %d, %.2f},", c.key, c.solid, n, sum)
		}
	}
}
