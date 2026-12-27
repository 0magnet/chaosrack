package rasterview

import (
	"image"
	"image/color"
	"math"
	"testing"
)

// halves is a picture red on the left and blue on the right.
func halves(w, h int) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			c := color.RGBA{R: 200, A: 255}
			if x >= w/2 {
				c = color.RGBA{B: 200, A: 255}
			}
			m.SetRGBA(x, y, c)
		}
	}
	return m
}

func square(pic *image.RGBA) Quad {
	return Quad{Pic: pic, BL: [3]float64{-1, -1, 0}, BR: [3]float64{1, -1, 0}, TL: [3]float64{-1, 1, 0}, Smooth: true}
}

func TestASmoothQuadRunsItsTexelsTogetherButNotRoundItsEdges(t *testing.T) {
	for name, side := range map[string]int{"larger than its texels": 4, "smaller": 400} {
		m := image.NewRGBA(image.Rect(0, 0, 64, 64))
		View{Scale: math.Sqrt2}.RenderQuad(m, square(halves(side, side)), math.Sqrt2)
		if c := m.RGBAAt(0, 32); c != (color.RGBA{R: 200, A: 255}) {
			t.Errorf("%s: the left edge is %v", name, c)
		}
		if c := m.RGBAAt(63, 32); c != (color.RGBA{B: 200, A: 255}) {
			t.Errorf("%s: the right edge is %v", name, c)
		}
	}
	m := image.NewRGBA(image.Rect(0, 0, 64, 64))
	View{Scale: math.Sqrt2}.RenderQuad(m, square(halves(4, 4)), math.Sqrt2)
	if c := m.RGBAAt(32, 32); c.R < 60 || c.B < 60 {
		t.Errorf("the middle is %v, not both colors", c)
	}
}

func TestAQuadWithHolesShowsWhatIsBehind(t *testing.T) {
	pic := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for i := 0; i < len(pic.Pix); i += 4 {
		pic.Pix[i], pic.Pix[i+3] = 100, 128 // half there, premultiplied
	}
	m := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for i := 0; i < len(m.Pix); i += 4 {
		m.Pix[i+1], m.Pix[i+3] = 200, 255
	}
	q := square(pic)
	q.Holes = true
	View{Scale: math.Sqrt2}.RenderQuad(m, q, math.Sqrt2)
	if c := m.RGBAAt(8, 8); c.R != 100 || c.G < 98 || c.G > 101 || c.A != 255 {
		t.Errorf("%v shows half of what is behind", c)
	}
}
