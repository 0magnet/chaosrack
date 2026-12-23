//go:build !js

package uitool

import (
	"image"
	"image/color"
	"testing"
)

// A round white spot is a dot; a bar, a ring and a colored spot are not.
func TestWhiteDots(t *testing.T) {
	m := image.NewRGBA(image.Rect(0, 0, 200, 100))
	spot := func(cx, cy, in, out int, c color.Color) {
		for y := range 100 {
			for x := range 200 {
				if d := (x-cx)*(x-cx) + (y-cy)*(y-cy); d <= out*out && d >= in*in {
					m.Set(x, y, c)
				}
			}
		}
	}
	spot(40, 50, 0, 8, color.White)
	spot(90, 50, 8, 10, color.White)
	spot(140, 50, 0, 8, color.RGBA{255, 80, 80, 255})
	for x := 160; x < 190; x++ {
		for y := range 6 {
			m.Set(x, 20+y, color.White)
		}
	}
	dots := whiteDots(m, 2)
	if len(dots) != 1 || dots[0].to(dragsPoint{20.25, 25.25}) > 0.5 {
		t.Errorf("dots at %v", dots)
	}
}
