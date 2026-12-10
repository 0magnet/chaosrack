package panelatlas

import (
	"image"
	"testing"
)

func TestADialPlacedAnywhereTurnsItsKnobAndLightsItsRing(t *testing.T) {
	a := AtlasMake(1, []Control{{Legend: "σ"}})
	low := a.DialSprites(nil, 100, 40, Dial{Legend: "freq", Readout: "440", Turn: 0})
	high := a.DialSprites(nil, 100, 40, Dial{Legend: "freq", Readout: "440", Turn: 1})
	knob, ring := len(low)-1, len(low)-2
	if low[knob].Source != a.knobs[0] || high[knob].Source != a.knobs[len(a.knobs)-1] {
		t.Errorf("knob sprites %v and %v, want the left and right stops", low[knob].Source, high[knob].Source)
	}
	if low[ring].Source != a.rings[0] || high[ring].Source != a.rings[leds-1] {
		t.Errorf("ring sprites %v and %v, want one and all LEDs lit", low[ring].Source, high[ring].Source)
	}
	// A sprite's size rounds up, so it may reach a pixel past the cell.
	cell := image.Rect(100, 40, 101+int(DialWidth), 41+int(DialHeight))
	for _, s := range low {
		if !s.Bounds().In(cell) {
			t.Errorf("sprite %v leaves its cell %v", s.Bounds(), cell)
		}
	}
	if got := len(low); got != 2+4+3+2 {
		t.Errorf("%d sprites for two windows, 7 characters, a ring and a knob", got)
	}
}

func TestEveryPrintableCharacterHasAGlyph(t *testing.T) {
	a := AtlasMake(1, []Control{{Legend: "ρβ"}})
	for _, r := range printable() {
		if _, ok := a.readoutGlyphs[r]; !ok {
			t.Errorf("no readout glyph for %q", r)
		}
		if _, ok := a.legendGlyphs[r]; !ok {
			t.Errorf("no legend glyph for %q", r)
		}
	}
	for _, r := range "ρβ" {
		if _, ok := a.legendGlyphs[r]; !ok {
			t.Errorf("no legend glyph for the control's %q", r)
		}
	}
}

func TestASwitchAndAPinShowTheirState(t *testing.T) {
	a := AtlasMake(1, nil)
	off := a.SwitchSprites(nil, 0, 0, "run", "off", false)
	on := a.SwitchSprites(nil, 0, 0, "run", "on", true)
	if off[len(off)-1].Source == on[len(on)-1].Source {
		t.Error("a switch looks the same on and off")
	}
	if a.PinSprite(0, 0, true).Source == a.PinSprite(0, 0, false).Source {
		t.Error("a pin looks the same on and off")
	}
	for _, s := range append(off, a.PinSprite(3, 4, true)) {
		if s.Source.Empty() || !s.Source.In(a.Image.Bounds()) {
			t.Errorf("sprite %v is not in the atlas %v", s.Source, a.Image.Bounds())
		}
	}
}

func TestALegendOnThePanelIsAsWideAsItsText(t *testing.T) {
	a := AtlasMake(1, nil)
	if got := a.LegendSprites(nil, 10, 10, "a b"); len(got) != 2 {
		t.Errorf("%d sprites for two lit characters", len(got))
	}
	if LegendWidth("") != 0 || LegendWidth("ab") <= LegendWidth("a") {
		t.Errorf("LegendWidth does not grow with the text")
	}
}
