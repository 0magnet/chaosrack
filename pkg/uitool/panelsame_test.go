//go:build !js

package uitool

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
)

func panelSameFilled(c color.Color, parts ...image.Rectangle) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, 80, 80))
	draw.Draw(m, m.Rect, image.Black, image.Point{}, draw.Src)
	for _, r := range parts {
		draw.Draw(m, r, image.NewUniform(c), image.Point{}, draw.Src)
	}
	return m
}

func TestPanelSameFindsWhatIsNotPainted(t *testing.T) {
	lit := image.Rect(8, 8, 40, 40)
	black, bars := panelSameFilled(color.White), panelSameFilled(color.White, lit)
	far := blocksFar(black, bars, black, black.Rect)
	if len(far) != 16 {
		t.Fatalf("%d pieces of the 16 missing were found", len(far))
	}
	if n := blocksCounted(far, []image.Rectangle{lit}); n != 16 {
		t.Errorf("a screen that stays black is %d faults, want 16", n)
	}
	if n := blocksCounted(far[:2], []image.Rectangle{lit}); n != 0 {
		t.Errorf("a trace that moved is %d faults, want none", n)
	}
	if n := blocksCounted(far[:2], nil); n != 2 {
		t.Errorf("two pieces of the panel are %d faults, want 2", n)
	}
	if far := blocksFar(black, bars, bars, black.Rect); len(far) != 0 {
		t.Errorf("%d pieces that changed by themselves are called far", len(far))
	}
}
