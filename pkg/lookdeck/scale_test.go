package lookdeck

import (
	"image"
	"image/color"
	"testing"
)

// A picture scaled up runs between its pixels, and one scaled down is their mean, in the
// box alone.
func TestScale(t *testing.T) {
	src := image.NewRGBA(image.Rect(3, 5, 7, 7))
	for x := 3; x < 7; x++ {
		for y := 5; y < 7; y++ {
			src.SetRGBA(x, y, color.RGBA{uint8(80 * (x - 3)), 100, 0, 255})
		}
	}
	up := image.NewRGBA(image.Rect(0, 0, 12, 6))
	Scale(up, image.Rect(2, 1, 10, 5), src, src.Rect)
	if got := up.RGBAAt(2, 1); got.R != 0 || got.G != 100 {
		t.Errorf("the first pixel is %v", got)
	}
	for x := 3; x < 10; x++ {
		if up.RGBAAt(x, 2).R < up.RGBAAt(x-1, 2).R {
			t.Errorf("column %d falls back", x)
		}
	}
	if up.RGBAAt(9, 4).R != 240 || up.RGBAAt(10, 4).A != 0 || up.RGBAAt(5, 0).A != 0 {
		t.Error("the picture does not fill just its box")
	}
	down := image.NewRGBA(image.Rect(0, 0, 1, 1))
	Scale(down, down.Rect, src, src.Rect)
	if got := down.RGBAAt(0, 0); got.R < 118 || got.R > 122 || got.G != 100 {
		t.Errorf("the mean is %v", got)
	}
}
