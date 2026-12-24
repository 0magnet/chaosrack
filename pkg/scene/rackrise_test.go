//go:build !js

package scene

import (
	"context"
	"image"
	"image/color"
	"testing"

	"github.com/0magnet/chaosrack/pkg/rackhost"
)

// The panel comes up over the picture as far as the scene has it, its lowest
// rows still dark, and the key the scene plays is heard.
func TestTheRackComesUpUnderTheScene(t *testing.T) {
	mod := sceneBuilt(t, "testdata/rackrise")
	ctx := context.Background()
	const fps, w, h = 20, 96, 54
	p, err := NewPlayer(ctx, mod, Options{FPS: fps, Width: w, Height: h})
	if err != nil {
		t.Fatal(err)
	}
	module := ""
	p.PanelPaintSet(func(_ *rackhost.Rack, m string) (PanelPaint, error) {
		module = m
		return func(w, h int) (*image.RGBA, error) {
			img := image.NewRGBA(image.Rect(0, 0, w, h))
			for i := range w * h {
				img.SetRGBA(i%w, i/w, color.RGBA{R: 200, A: 255})
			}
			return img, nil
		}, nil
	})
	if p.Frames() != 2*fps {
		t.Fatalf("%d frames, want the plan's two seconds", p.Frames())
	}
	depth := RackPanelDepth(w, h)
	red := func(px []byte, y int) byte { return px[(y*w+1)*3] }
	heard := false
	for f := range p.Frames() {
		px, l, _, err := p.Frame(ctx, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		heard = heard || loudness(l) > 0
		switch f {
		case fps:
			if red(px, h-1) != 0 {
				t.Error("the panel is there before it is raised")
			}
		case fps + fps/4: // half way up
			if red(px, h-depth/2-2) != 0 || red(px, h-depth/2+1) == 0 {
				t.Error("the panel's edge is not half way up")
			}
			if lo, hi := red(px, h-1), red(px, h-depth/2+1); lo >= hi {
				t.Errorf("the lowest row is lit %d, the highest %d", lo, hi)
			}
		case 2*fps - 1:
			if red(px, h-depth) != 200 || red(px, h-1) != 200 {
				t.Errorf("up, the panel is lit %d at the top and %d at the bottom", red(px, h-depth), red(px, h-1))
			}
		}
	}
	if module != "Keys" {
		t.Errorf("the panel opened on %q", module)
	}
	if !heard {
		t.Error("the key was not heard")
	}
}

func TestTheShadeIsNeverDeeperThanThePanelIsUp(t *testing.T) {
	for _, up := range []float64{-1, 0, 0.2, 0.5, 0.9, 1, 2} {
		if s := RackShade(up); s < 0 || s > min(max(up, 0), 1) {
			t.Errorf("up %v shades %v", up, s)
		}
	}
	if RackShade(1) != 0 {
		t.Error("a panel that is up is not all lit")
	}
}
