//go:build !sceneplayer

package rackhost

import (
	"bytes"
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

// A backdrop with nothing new in it is the same picture, which is neither drawn
// nor uploaded again.
func TestABackdropIsDrawnAgainOnlyWhenItChanges(t *testing.T) {
	r := newRack(t)
	set(t, r, "bg-visual", "terminal")
	term := newVterm(20, 5, false)
	quad := func() *image.RGBA {
		of := backdropOf{kind: "terminal", size: image.Pt(60, 40), palette: r.backPalette(), ground: sceneBack}
		return r.backdropFlat(of, termQuad(term.picture()))
	}
	last := quad()
	if quad() != last {
		t.Error("the same screen is drawn again")
	}
	for name, change := range map[string]func(){
		"a letter": func() { term.put([]byte("\x1b[42mhello")) },
		"MAP":      func() { set(t, r, "edit-back", "1", "gradient-source", "0", "gradient-colors", "8") },
		"the ground": func() {
			was := sceneBack
			t.Cleanup(func() { SceneBackgroundSet(was) })
			SceneBackgroundSet(color.RGBA{R: 90, A: 255})
		},
	} {
		change()
		now := quad()
		if now == last {
			t.Errorf("%s changes and the backdrop is the old one", name)
		}
		if last = now; quad() != last {
			t.Errorf("%s: the same screen is drawn again after", name)
		}
	}
	set(t, r, "bg-visual", "spectrogram")
	a, b := r.backdrop("lorenz", 40, 20), r.backdrop("lorenz", 41, 20)
	if a == b || b.Rect.Dx() != 41 {
		t.Error("another size is given the old picture")
	}
}

// A screen painted from the last one is as one painted afresh.
func TestAChangedScreenIsPaintedAsAFreshOne(t *testing.T) {
	term := newVterm(20, 5, false)
	term.put([]byte("one \x1b[31mtwo\r\n\x1b[44m \u2580\u2588\u2502 three"))
	first := term.picture()
	before := append([]byte(nil), first.Pix...)
	term.put([]byte("\x1b[2;3H\x1b[33mX\r\n\x1b[1;1H "))
	got := term.picture()
	term.screen = cellScreen{}
	if want := term.picture(); !bytes.Equal(got.Pix, want.Pix) {
		t.Error("the cells painted over differ from a fresh picture")
	}
	if !bytes.Equal(first.Pix, before) {
		t.Error("the picture given before was painted into")
	}
}
