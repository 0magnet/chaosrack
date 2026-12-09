package giopanel

import (
	"image"
	"testing"

	"github.com/0magnet/gio/op"
)

func TestTheCatalogFillsThePanel(t *testing.T) {
	controls, err := ControlsFromCatalog()
	if err != nil {
		t.Fatal(err)
	}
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

func TestTheAtlasHoldsEverySpriteADrawAsksFor(t *testing.T) {
	controls, err := ControlsFromCatalog()
	if err != nil {
		t.Fatal(err)
	}
	p := PanelNew(controls)
	var ops op.Ops
	p.Draw(&ops, image.Pt(Width, Height), 7.3)
	a := p.atlas
	inside := func(r image.Rectangle) bool { return !r.Empty() && r.In(a.img.Bounds()) }
	for deg := -135; deg <= 135; deg++ {
		if !inside(a.knobs[deg]) {
			t.Fatalf("no knob for %d degrees", deg)
		}
	}
	for _, c := range controls {
		for _, r := range c.Legend {
			if _, ok := a.legendGlyphs[r]; !ok && r != ' ' {
				t.Errorf("legend %q: no glyph for %q", c.Legend, r)
			}
		}
	}
}
