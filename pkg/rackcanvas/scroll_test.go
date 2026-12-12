package rackcanvas

import (
	"image"
	"testing"
)

// A scroll moves what was drawn and paints only what came into view, and
// the image is then the one a whole redraw at the new place gives.
func TestAScrollMovesThePixelsAndMatchesARedraw(t *testing.T) {
	c := canvasLookNew(t, true)
	size := c.Image.Rect.Size()
	for _, step := range [][2]float64{{0, 37}, {0, 160}, {0, -23}, {0, 1}} {
		c.offset[0] += step[0]
		c.offset[1] += step[1]
		got := c.Draw(size, 1)
		if len(got) == 0 || got[0] == c.Image.Rect {
			t.Fatalf("a scroll by %v redrew %v, want the rack moved", step, got)
		}
		shifted := image.NewRGBA(c.Image.Rect)
		copy(shifted.Pix, c.Image.Pix)
		c.drawnView = viewKey{}
		c.Draw(size, 1)
		bad, at := 0, image.Point{}
		for y := c.content.Min.Y; y < c.content.Max.Y; y++ {
			for x := c.content.Min.X; x < c.content.Max.X; x++ {
				if a, b := shifted.RGBAAt(x, y), c.Image.RGBAAt(x, y); absDiff(a.R, b.R) > 2 || absDiff(a.G, b.G) > 2 || absDiff(a.B, b.B) > 2 {
					if bad == 0 {
						at = image.Pt(x, y)
					}
					bad++
				}
			}
		}
		if bad > 0 {
			t.Errorf("after a scroll by %v, %d pixels differ from a redraw, the first at %v", step, bad, at)
		}
	}
}

func absDiff(a, b uint8) int { return abs(int(a) - int(b)) }
