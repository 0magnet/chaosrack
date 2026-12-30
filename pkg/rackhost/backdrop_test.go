package rackhost

import (
	"image"
	"image/color"
	"image/draw"
	"testing"

	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

// BEHIND's picture is seen round the flat models, on the picture the CPU draws
// and in the frame the GPU is given, but not through a terminal or the plot.
func TestThePictureIsBehindTheFlatModels(t *testing.T) {
	was := sceneBack
	SceneBackgroundSet(color.RGBA{A: 255}) // a terminal's own black
	defer SceneBackgroundSet(was)
	green := color.RGBA{20, 200, 60, 255}
	for _, key := range []string{"rta", "xfer", "recurrence", "terminal", "desk"} {
		r := newRack(t)
		r.shaders.paint = func(_ *sceneframe.Shader, w, h int) (*image.RGBA, error) {
			m := image.NewRGBA(image.Rect(0, 0, w, h))
			draw.Draw(m, m.Rect, image.NewUniform(green), image.Point{}, draw.Src)
			return m, nil
		}
		set(t, r, r.selector, key, "auto-rotate", "0", "bg-visual", "shader")
		m := scenePicture(t, r, 200, 100)
		if at := pixelAt(m, 2, 2); at != [3]uint8{green.R, green.G, green.B} {
			t.Errorf("%s: the corner is %v with the shader behind", key, at)
		}
		if at := pixelAt(m, 100, 60); key != "rta" && key != "xfer" && at[1] == green.G {
			t.Errorf("%s: the shader is seen through it", key)
		}
		if f, err := r.SceneFrame(200, 100); err != nil || f.Shader == nil {
			t.Errorf("%s: the GPU is given no shader (%v)", key, err)
		}
		set(t, r, "bg-visual", "xy")
		if f, err := r.SceneFrame(200, 100); err != nil || f.Backdrop == nil {
			t.Errorf("%s: the GPU is given no backdrop (%v)", key, err)
		}
	}
}
