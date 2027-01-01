package rasterview

import (
	"image"
	"image/color"
	"testing"
)

// The picture through a porthole is where the lines that are colored by it have it, and
// the negative is through the back.
func TestThePortholeHasThePictureBehindTheLines(t *testing.T) {
	pic := image.NewRGBA(image.Rect(0, 0, 32, 20))
	for i := range pic.Pix {
		pic.Pix[i] = uint8(i * 37 % 256) //nolint:gosec // a byte
	}
	for _, fit := range []*CameraFit{nil, {Scale: [2]float32{2, 1.5}, Middle: [2]float32{0.7, 0.5}, Screen: true}} {
		g := Gradient{Source: SourceCamera, Camera: pic, CameraFit: fit}
		at := image.Rect(10, 5, 50, 35)
		mask, out := image.NewRGBA(image.Rect(0, 0, 60, 40)), image.NewRGBA(image.Rect(0, 0, 60, 40))
		mask.SetRGBA(30, 20, color.RGBA{255, 0, 0, 255})
		mask.SetRGBA(41, 9, color.RGBA{0, 255, 0, 255})
		out.SetRGBA(12, 7, color.RGBA{1, 2, 3, 255})
		g.PortholeDraw(out, mask, at)
		want := func(x, y int) [3]float32 {
			if fit == nil {
				return cameraAt(pic, float64(x-10)+0.5, float64(y-5)+0.5, 40, 30)
			}
			return fit.behind(pic, float64(x-10)+0.5, float64(y-5)+0.5, 40, 30)
		}
		if c, w := out.RGBAAt(30, 20), want(30, 20); c.R != uint8(w[0]*255+0.5) || c.B != uint8(w[2]*255+0.5) {
			t.Errorf("the front has %v, want %v", c, w)
		}
		if c, w := out.RGBAAt(41, 9), want(41, 9); c.R != 255-uint8(w[0]*255+0.5) {
			t.Errorf("the back has %v, want the negative of %v", c, w)
		}
		if c := out.RGBAAt(12, 7); c != (color.RGBA{1, 2, 3, 255}) {
			t.Errorf("beside it there is %v", c)
		}
	}
}

// The half that is turned away has its colors inverted, and no other.
func TestTheBackIsNegative(t *testing.T) {
	v := View{Scale: 0.5, PixelAspect: 1, Points: [2]int{0, 2}}
	points := []float32{-1, 0, 1, 1, 0, -1}
	drawn := func(g Gradient) (near, far color.RGBA) {
		out := image.NewRGBA(image.Rect(0, 0, 40, 40))
		v.RenderColors(out, points, nil, g, nil, nil)
		for y := range 40 {
			for x := range 40 {
				if c := out.RGBAAt(x, y); c.R|c.G|c.B != 0 && x < 20 {
					near = c
				} else if c.R|c.G|c.B != 0 {
					far = c
				}
			}
		}
		return near, far
	}
	g := Gradient{Colors: 1, Base: [3]float32{1, 0, 0}}
	if near, far := drawn(g); near != far || near.R != 255 {
		t.Fatalf("they are %v and %v", near, far)
	}
	g.BackNegative = true
	if near, far := drawn(g); near.R != 255 || near.G != 0 || far.R != 0 || far.G != 255 {
		t.Errorf("the near one is %v and the far one %v", near, far)
	}
	g.Source = SourceMask
	if near, far := drawn(g); near.R != 255 || far.G != 255 || far.R != 0 {
		t.Errorf("in the mask the near one is %v and the far one %v", near, far)
	}
}
