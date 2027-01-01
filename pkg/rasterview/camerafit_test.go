package rasterview

import (
	"image"
	"image/color"
	"testing"
)

// A fitted picture is the right way up on the figure, whose middle has the picture's, and
// repeats past its edge.
func TestCameraFit(t *testing.T) {
	pic := image.NewRGBA(image.Rect(0, 0, 2, 2))
	pic.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	pic.SetRGBA(1, 0, color.RGBA{G: 255, A: 255})
	pic.SetRGBA(0, 1, color.RGBA{B: 255, A: 255})
	red, green, blue := [3]float32{1}, [3]float32{0, 1}, [3]float32{0, 0, 1}
	lo, hi := [3]float32{-2, -2}, [3]float32{2, 2}
	once := &CameraFit{Scale: [2]float32{1, 1}, Middle: [2]float32{0.5, 0.5}}
	twice := &CameraFit{Scale: [2]float32{2, 2}, Middle: [2]float32{0.5, 0.5}}
	for _, c := range []struct {
		fit  *CameraFit
		x, y float32
		want [3]float32
	}{{once, -1, 1, red}, {once, 1, 1, green}, {once, -1, -1, blue}, {twice, 1.5, 0.5, red}} {
		if got := c.fit.at(pic, c.x, c.y, lo, hi); got != c.want {
			t.Errorf("at %v, %v it is %v, want %v", c.x, c.y, got, c.want)
		}
	}
}

// With Screen the picture stands still behind the figure, and is smaller with a larger Scale.
func TestCameraFitBehind(t *testing.T) {
	pic := image.NewRGBA(image.Rect(0, 0, 4, 4))
	pic.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	for _, c := range []struct{ scale, middle, x, y float32 }{{1, 0.5, 10, 10}, {2, 0.5, 30, 30}, {1, 0.75, 85, 10}} {
		f := &CameraFit{Scale: [2]float32{c.scale, c.scale}, Middle: [2]float32{c.middle, 0.5}, Screen: true}
		if got := f.behind(pic, float64(c.x), float64(c.y), 100, 100); got != [3]float32{1} {
			t.Errorf("at %v, %v of scale %v about %v it is %v, not red", c.x, c.y, c.scale, c.middle, got)
		}
	}
}
