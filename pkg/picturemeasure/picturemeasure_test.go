package picturemeasure

import (
	"math"
	"testing"
)

// picture is a w by h picture of color c, with the pixels lit by on set to
// white instead.
func picture(w, h int, c [3]byte, on func(x, y int) bool) []byte {
	px := make([]byte, 3*w*h)
	for y := range h {
		for x := range w {
			i := 3 * (y*w + x)
			v := c
			if on != nil && on(x, y) {
				v = [3]byte{255, 255, 255}
			}
			copy(px[i:i+3], v[:])
		}
	}
	return px
}

func near(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

func TestABlackPictureIsDark(t *testing.T) {
	m := Of(picture(64, 32, [3]byte{}, nil), 64, 32, nil)
	if m.Lit != 0 || m.Clipped != 0 || m.HueEntropy != 0 || m.Detail != 0 || m.X != 0.5 || m.Y != 0.5 || m.Spread != 0 || m.Change != 0 {
		t.Errorf("black: %+v", m)
	}
}

func TestAWhiteSquareIsWhereItIs(t *testing.T) {
	// A 16 by 16 square in a 100 by 100 picture, its center at (30, 70).
	px := picture(100, 100, [3]byte{}, func(x, y int) bool { return x >= 22 && x < 38 && y >= 62 && y < 78 })
	m := Of(px, 100, 100, nil)
	if !near(m.Lit, 0.0256, 1e-9) || !near(m.Clipped, 0.0256, 1e-9) {
		t.Errorf("lit %g clipped %g", m.Lit, m.Clipped)
	}
	if !near(m.X, 0.30, 1e-9) || !near(m.Y, 0.70, 1e-9) {
		t.Errorf("centroid %g, %g", m.X, m.Y)
	}
	// A uniform square's RMS distance from its center is side/sqrt(6).
	if !near(m.Spread, 0.16/math.Sqrt(6), 0.002) {
		t.Errorf("spread %g", m.Spread)
	}
	if m.Detail <= 0 || m.HueEntropy != 0 {
		t.Errorf("detail %g, hue entropy %g", m.Detail, m.HueEntropy)
	}
}

func TestChangeIsTheDifferenceFromBefore(t *testing.T) {
	a := picture(10, 10, [3]byte{}, nil)
	b := picture(10, 10, [3]byte{}, func(x, _ int) bool { return x < 5 })
	if m := Of(b, 10, 10, a); !near(m.Change, 0.5, 1e-9) {
		t.Errorf("half turned white changed %g", m.Change)
	}
	if m := Of(b, 10, 10, b); m.Change != 0 {
		t.Errorf("the same picture changed %g", m.Change)
	}
}

func TestHueEntropyCountsColors(t *testing.T) {
	red := Of(picture(8, 8, [3]byte{200, 0, 0}, nil), 8, 8, nil)
	if red.HueEntropy != 0 || red.Lit != 1 {
		t.Errorf("red: %+v", red)
	}
	// Every hue alike: a rainbow across.
	const w = HueBins * 4
	px := make([]byte, 3*w)
	for x := range w {
		h := (float64(x) + 0.5) / w * 6
		var c [3]float64
		k := int(h)
		f := h - float64(k)
		switch k {
		case 0:
			c = [3]float64{1, f, 0}
		case 1:
			c = [3]float64{1 - f, 1, 0}
		case 2:
			c = [3]float64{0, 1, f}
		case 3:
			c = [3]float64{0, 1 - f, 1}
		case 4:
			c = [3]float64{f, 0, 1}
		default:
			c = [3]float64{1, 0, 1 - f}
		}
		for i := range 3 {
			px[3*x+i] = byte(c[i] * 255)
		}
	}
	if m := Of(px, w, 1, nil); m.HueEntropy < 0.97 {
		t.Errorf("a rainbow's hue entropy is %g", m.HueEntropy)
	}
	two := picture(8, 8, [3]byte{0, 0, 255}, nil)
	copy(two, picture(8, 4, [3]byte{0, 200, 0}, nil))
	if m := Of(two, 8, 8, nil); !near(m.HueEntropy, math.Log(2)/math.Log(HueBins), 0.01) {
		t.Errorf("two colors' hue entropy is %g", m.HueEntropy)
	}
}

func TestDetailGrowsWithEdges(t *testing.T) {
	coarse := picture(64, 64, [3]byte{}, func(x, _ int) bool { return x >= 32 })
	fine := picture(64, 64, [3]byte{}, func(x, _ int) bool { return x%2 == 0 })
	c, f := Of(coarse, 64, 64, nil).Detail, Of(fine, 64, 64, nil).Detail
	if !(f > 10*c) || f > 1 {
		t.Errorf("one edge %g, an edge every pixel %g", c, f)
	}
}
