package rackcanvas

import (
	"image"
	"image/draw"
	"testing"

	"github.com/0magnet/chaosrack/pkg/controlspec"
)

// brightPixels counts the pixels of a lamp's color: bright, and far from gray.
func brightPixels(m *image.RGBA) (n int) {
	for i := 0; i+3 < len(m.Pix); i += 4 {
		most, least := max(m.Pix[i], m.Pix[i+1], m.Pix[i+2]), min(m.Pix[i], m.Pix[i+1], m.Pix[i+2])
		if most > 95 && float64(most-least) > 0.55*float64(most) {
			n++
		}
	}
	return n
}

// The window draws no light without power, and draws the panel as it was
// once it is back, by what the rack says has changed alone.
func TestTheWindowGoesDarkWithThePower(t *testing.T) {
	for _, page := range []bool{true, false} {
		c := canvasLookNew(t, page)
		powerTo := func(v string) *image.RGBA {
			i, ok := c.surf.Index(controlspec.PowerID)
			if !ok {
				t.Fatal("the rack has no Power switch")
			}
			c.set(i, v)
			if _, err := c.surf.Refresh(); err != nil {
				t.Fatal(err)
			}
			c.Draw(image.Pt(900, 700), 1)
			m := *c.Image
			m.Pix = append([]uint8(nil), c.Image.Pix...)
			return &m
		}
		on := powerTo("1")
		if n := brightPixels(on); n < 500 {
			t.Fatalf("page look %t: %d bright pixels with the power on", page, n)
		}
		dark := powerTo("0")
		// Style's dots and wedges are paint, in the colors they stand for.
		for _, id := range []string{"led-color", "phosphor"} {
			if i, ok := c.surf.Index(id); ok && page {
				r := c.pageControlRect(i)
				draw.Draw(dark, r.Inset(-r.Dx()/2), image.Black, image.Point{}, draw.Src)
			}
		}
		if n := brightPixels(dark); n > 0 {
			t.Errorf("page look %t: %d bright pixels without power", page, n)
		}
		back, off := powerTo("1"), 0
		for i := range on.Pix {
			if on.Pix[i] != back.Pix[i] {
				off++
			}
		}
		if off > 0 {
			t.Errorf("page look %t: %d values of the picture are not as before the power went", page, off)
		}
	}
}
