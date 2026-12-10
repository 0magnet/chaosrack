package panelatlas

import (
	"bytes"
	"image"
	"testing"
)

func catalogPanel(t *testing.T) (*Panel, []Control) {
	t.Helper()
	controls, err := ControlsFromCatalog()
	if err != nil {
		t.Fatal(err)
	}
	return PanelNew(controls), controls
}

func TestTheCatalogFillsThePanel(t *testing.T) {
	_, controls := catalogPanel(t)
	if len(controls) != Count {
		t.Fatalf("%d dials in the catalog, want %d", len(controls), Count)
	}
	for _, c := range controls {
		if c.Legend == "" || !(c.Max > c.Min) {
			t.Errorf("%+v has no legend or no range", c)
		}
	}
}

func TestEveryReadoutFitsItsDisplay(t *testing.T) {
	for _, v := range []float64{0, -1, 0.05, 360, -12.5, 999.99, 12345, 1e6} {
		if s := readoutOf(v); len(s) > readoutChars {
			t.Errorf("readoutOf(%v) = %q, over %d characters", v, s, readoutChars)
		}
	}
}

func TestTheAtlasHoldsEverySpriteALayoutAsksFor(t *testing.T) {
	p, controls := catalogPanel(t)
	for _, size := range []image.Point{{Width, Height}, {1920, 1080}, {640, 480}} {
		sprites, a := p.Layout(nil, size, 7.3)
		for _, s := range sprites {
			if s.Source.Empty() || !s.Source.In(a.Image.Bounds()) {
				t.Fatalf("%v: sprite %v is not in the atlas %v", size, s.Source, a.Image.Bounds())
			}
			// A sprite's size rounds up, so at a fractional scale it may
			// reach one pixel past the edge.
			if !s.Bounds().In(image.Rectangle{Max: size.Add(image.Pt(1, 1))}) {
				t.Errorf("%v: sprite at %v leaves the window", size, s.Bounds())
			}
		}
		if len(sprites) < 6*len(controls) {
			t.Errorf("%v: %d sprites for %d dials", size, len(sprites), len(controls))
		}
	}
	for _, c := range controls {
		for _, r := range c.Legend {
			if _, ok := p.atlas.legendGlyphs[r]; !ok && r != ' ' {
				t.Errorf("legend %q: no glyph for %q", c.Legend, r)
			}
		}
	}
}

func TestTheAtlasIsBuiltOncePerScale(t *testing.T) {
	p, _ := catalogPanel(t)
	a := p.AtlasFor(image.Pt(Width, Height))
	if p.AtlasFor(image.Pt(Width, Height+100)) != a {
		t.Error("a taller window at the same scale built the atlas again")
	}
	if p.AtlasFor(image.Pt(2*Width, 2*Height)) == a {
		t.Error("twice the size kept the scale 1 atlas")
	}
}

// A canvas drawn frame after frame must hold what a fresh one draws at the
// last moment: redrawing only what changed may not leave anything stale.
func TestACanvasRedrawingOnlyWhatChangedMatchesAFreshOne(t *testing.T) {
	p, _ := catalogPanel(t)
	size := image.Pt(1100, 640)
	c := CanvasNew(p)
	changed := c.Draw(nil, size, 0)
	if len(changed) != 1 || changed[0] != image.Rect(0, 0, size.X, size.Y) {
		t.Fatalf("the first frame changed %v, want the whole window", changed)
	}
	if again := c.Draw(nil, size, 0); len(again) != 0 {
		t.Fatalf("the same moment again changed %d rectangles", len(again))
	}
	var last float64
	for frame := 1; frame <= 30; frame++ {
		last = float64(frame) / 7
		changed = c.Draw(changed[:0], size, last)
		if len(changed) == 0 {
			t.Fatalf("frame %d changed nothing", frame)
		}
	}
	fresh := CanvasNew(PanelNew(p.controls))
	fresh.Draw(nil, size, last)
	if !bytes.Equal(c.Image.Pix, fresh.Image.Pix) {
		t.Fatal("the canvas differs from a fresh one drawn at the same moment")
	}
}

func TestACanvasLightsTheLEDs(t *testing.T) {
	p, _ := catalogPanel(t)
	c := CanvasNew(p)
	c.Draw(nil, image.Pt(Width, Height), 3)
	red := 0
	for i := 0; i < len(c.Image.Pix); i += 4 {
		if c.Image.Pix[i] > 0xc0 && c.Image.Pix[i+1] < 0x80 {
			red++
		}
		if c.Image.Pix[i+3] != 0xff {
			t.Fatalf("pixel %d is not opaque", i/4)
		}
	}
	if red < Count*10 {
		t.Errorf("%d bright red pixels on a panel of %d dials", red, Count)
	}
}

func TestComposeLaysPremultipliedPixelsOver(t *testing.T) {
	atlas := image.NewRGBA(image.Rect(0, 0, 2, 1))
	copy(atlas.Pix, []byte{0x80, 0, 0, 0x80, 0, 0, 0, 0})
	dst := image.NewRGBA(image.Rect(0, 0, 2, 1))
	copy(dst.Pix, []byte{0, 0, 0xff, 0xff, 0, 0xff, 0, 0xff})
	compose(dst, atlas, Sprite{Source: atlas.Bounds()}, dst.Bounds())
	want := []byte{0x80, 0, 0x7f, 0xff, 0, 0xff, 0, 0xff}
	if !bytes.Equal(dst.Pix, want) {
		t.Errorf("got % x, want % x", dst.Pix, want)
	}
}

func BenchmarkCanvasFrame(b *testing.B) {
	controls, err := ControlsFromCatalog()
	if err != nil {
		b.Fatal(err)
	}
	c := CanvasNew(PanelNew(controls))
	size := image.Pt(Width, Height)
	c.Draw(nil, size, 0)
	var changed []image.Rectangle
	b.ResetTimer()
	for i := range b.N {
		changed = c.Draw(changed[:0], size, float64(i+1)/60)
	}
}
