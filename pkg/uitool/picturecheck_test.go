package uitool

import (
	"image"
	"image/color"
	"math"
	"path/filepath"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// TestPicturesOfModels holds every picture of a model in the repository to
// what pictureFault asks: there, not black, not almost empty, not small and
// not cut off.
func TestPicturesOfModels(t *testing.T) {
	dir := filepath.Join("..", "..", "docs", "img", "model")
	for _, key := range attractor.CatalogKeys() {
		names := []string{key}
		for _, v := range modelVariants[key] {
			names = append(names, key+"-"+v.suffix)
		}
		for _, name := range names {
			img, err := pictureRead(filepath.Join(dir, name+".jpg"))
			if err != nil {
				t.Errorf("%s: %v", name, err)
				continue
			}
			if err := pictureFault(img, fullFrame[key]); err != nil {
				t.Errorf("%s.jpg is %v", name, err)
			}
			if err := stillColorFault(name, img); err != nil {
				t.Errorf("%s.jpg is %v", name, err)
			}
		}
		for _, f := range modelForms[key] {
			if err := stillFileFault(key+"-form-"+f.name, formStill(dir, key, f.name)); err != nil {
				t.Error(err)
			}
		}
	}
}

// TestStillColorsOwnAreStills asks that every still excused from the rainbow
// is there, and says why.
func TestStillColorsOwnAreStills(t *testing.T) {
	for name, why := range stillColorsOwn {
		if why == "" || !fileExists(filepath.Join("..", "..", "docs", "img", "model", name+".jpg")) {
			t.Errorf("%s: no such still, or no reason given", name)
		}
	}
}

// TestStillColorFault draws a rainbow, two colors blended into each other and
// one color, of which only the first will do.
func TestStillColorFault(t *testing.T) {
	bars := func(at func(part float64) color.RGBA) *image.RGBA {
		img := image.NewRGBA(image.Rect(0, 0, 260, 260))
		for y := range 260 {
			for x := range 260 {
				img.SetRGBA(x, y, at(float64(x)/260))
			}
		}
		return img
	}
	wave := func(part, from float64) uint8 { return uint8(127 + 127*math.Cos(2*math.Pi*(part-from))) }
	for _, c := range []struct {
		name string
		img  *image.RGBA
		good bool
	}{
		{"rainbow", bars(func(p float64) color.RGBA { return color.RGBA{wave(p, 0), wave(p, 1.0/3), wave(p, 2.0/3), 255} }), true},
		{"two colors", bars(func(p float64) color.RGBA { return color.RGBA{uint8(255 * (1 - p)), 0, uint8(255 * p), 255} }), false},
		{"red", bars(func(float64) color.RGBA { return color.RGBA{255, 0, 0, 255} }), false},
	} {
		if err := stillColorFault(c.name, c.img); (err == nil) != c.good {
			t.Errorf("%s: %v", c.name, err)
		}
	}
}

// TestLoopsShowTheModel asks that a figure which does not move by itself, a
// curve or a wireframe, has a loop in rackPortraits that moves it, or is
// named as one that only turns.
func TestLoopsShowTheModel(t *testing.T) {
	for _, key := range attractor.CatalogKeys() {
		f, ok := attractor.StaticFigure(key, 2)
		if !ok || f.Kind == attractor.FigurePoints || key == "sprottmorph" {
			continue // a flow or a map is drawn as it runs
		}
		p, own := rackPortraitOf(key)
		if turnOnly[key] == "" && (!own || p.move == nil && !movesItself[key]) {
			t.Errorf("%s: its loop would only turn the figure", key)
		}
	}
}

// movesItself are the static figures the rack animates without a knob turned.
var movesItself = map[string]bool{"turtle": true, "graphicartist": true}

func TestPictureFault(t *testing.T) {
	disc := func(r int) *image.RGBA {
		img := image.NewRGBA(image.Rect(0, 0, 100, 100))
		for y := range 100 {
			for x := range 100 {
				if (x-50)*(x-50)+(y-50)*(y-50) <= r*r {
					img.SetRGBA(x, y, color.RGBA{200, 80, 20, 255})
				}
			}
		}
		return img
	}
	for _, c := range []struct {
		name string
		r    int
		good bool
	}{{"black", -1, false}, {"small", 20, false}, {"good", 42, true}, {"cut off", 60, false}} {
		if err := pictureFault(disc(c.r), false); (err == nil) != c.good {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	if err := loopFault([]*image.RGBA{disc(40), disc(40), disc(40)}, loopLit); err == nil {
		t.Error("a loop whose frames are all the same passed")
	}
	if err := loopFault([]*image.RGBA{disc(30), disc(35), disc(40)}, loopLit); err != nil {
		t.Error(err)
	}
}
