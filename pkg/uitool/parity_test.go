//go:build !js

package uitool

import (
	"image"
	"image/color"
	"path/filepath"
	"testing"
)

// parityStripes is a panel of horizontal stripes, a different gray each row,
// so any vertical offset shows.
func parityStripes(h, shift int) *parityPanel {
	p := parityPanelNew(h)
	for y := range h {
		v := uint8((y + shift) * 37 % 251) //nolint:gosec // a test pattern
		for x := range parityW {
			p.img.SetRGBA(x, y, color.RGBA{v, v, v, 255})
		}
		p.rows[y] = true
	}
	return p
}

func TestParityRegisterFindsTheScroll(t *testing.T) {
	page := parityStripes(400, 0)
	shot := image.NewRGBA(image.Rect(0, 0, parityW, 300))
	// The frame's top at screen row 100-60: screen row y shows panel row y-40.
	native := parityStripes(400, 0)
	for y := 100; y < 300; y++ {
		copy(shot.Pix[y*shot.Stride:(y+1)*shot.Stride], native.img.Pix[(y-40)*native.img.Stride:(y-39)*native.img.Stride])
	}
	if top, mean := parityRegister(page, shot, 100, 300, 0, 80); top != 40 || mean != 0 {
		t.Fatalf("parityRegister = %d, %.2f; want 40, 0", top, mean)
	}
}

func TestParityCompareSeesAPixelsShift(t *testing.T) {
	page := parityStripes(100, 0)
	same := parityStripes(100, 0)
	moved := parityStripes(100, 1)
	boxes := map[string]image.Rectangle{"knob": image.Rect(10, 10, 40, 40)}
	still := make([]bool, parityW*100)
	if s := parityCompare(page, same, still, boxes); len(s) != 1 || s[0].Mean != 0 {
		t.Fatalf("the same panel scores %+v", s)
	}
	s := parityCompare(page, moved, still, boxes)
	if len(s) != 1 || s[0].Mean < 10 || s[0].Shift != 0 || s[0].DY != -1 {
		t.Fatalf("a panel a row down scores %+v", s)
	}
}

func TestParityLiveLeavesOutWhatMoves(t *testing.T) {
	a, b := parityStripes(50, 0), parityStripes(50, 0)
	b.img.SetRGBA(20, 20, color.RGBA{255, 0, 0, 255})
	live := parityLive(a, b, a, a)
	if !live[20*parityW+20] || !live[22*parityW+22] || live[23*parityW+20] {
		t.Fatal("the moved pixel and two around it should be live, and no further")
	}
	nat := parityStripes(50, 0)
	nat.img.SetRGBA(20, 20, color.RGBA{0, 255, 0, 255})
	s := parityCompare(a, nat, live, map[string]image.Rectangle{"meter": image.Rect(15, 15, 26, 26)})
	if len(s) != 1 || s[0].Mean != 0 || s[0].Live == 0 {
		t.Fatalf("a difference in a live pixel scores %+v", s)
	}
}

func TestParityBaselineRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "parity.tsv")
	old := map[string]parityBaselineEntry{
		"knob":  {Limit: 9, Note: "glyph weight"},
		"meter": {Limit: parityLimitLive, Note: "a readout"},
	}
	scores := []parityScore{{ID: "knob", Mean: 4}, {ID: "meter", Mean: 30}, {ID: "pin", Mean: 0.2}}
	if err := parityBaselineWrite(path, scores, old); err != nil {
		t.Fatal(err)
	}
	got, err := parityBaselineRead(path)
	if err != nil {
		t.Fatal(err)
	}
	if e := got["knob"]; e.Limit != parityBaselineFor(4) || e.Note != "glyph weight" {
		t.Errorf("knob = %+v", e)
	}
	if e := got["meter"]; e.Limit != parityLimitLive {
		t.Errorf("meter = %+v, want live kept", e)
	}
	if e := got["pin"]; e.Limit != *parityLimit {
		t.Errorf("pin = %+v, want the default limit", e)
	}
	scores[0].Mean = parityBaselineFor(4) + 0.1
	if n := parityJudge(scores, got); n != 1 {
		t.Errorf("parityJudge = %d, want the knob over its limit", n)
	}
}
