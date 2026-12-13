package rackcanvas

import (
	"image"
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// The page's typefaces come out of the WOFF2 the page serves.
func TestThePagesFacesLoad(t *testing.T) {
	for _, face := range []string{"dseg", "b612"} {
		if panelFont(face, false) == nil {
			t.Errorf("no %s", face)
		}
	}
	if panelFont("b612", true) == panelFont("b612", false) {
		t.Error("B612's bold is its regular")
	}
}

// A plate is shaded from its gradient's top color to its bottom one, with
// its corners cut round.
func TestAPlateIsShadedAndRounded(t *testing.T) {
	c := canvasLookNew(t, true)
	c.scale = 1 // the radius in pixels, not as the catalog's width fits the window
	border, top, bottom := 0x2a333c, 0x15191e, 0x0d1013
	it := &rackpic.Item{W: 100, H: 60, Border: &border, Gradient: []int{top, bottom}, CornerRadius: 6}
	r := image.Rect(10, 10, 110, 70)
	fill(c.Image, c.Image.Rect, rackpic.RGB(0xffffff))
	c.pageBox(it, r, c.Image.Rect)
	if got := c.Image.RGBAAt(10, 10); got.R != 0xff {
		t.Errorf("the corner was painted %v", got)
	}
	hi, lo := c.Image.RGBAAt(60, 12), c.Image.RGBAAt(60, 67)
	if hi.R <= lo.R {
		t.Errorf("the top %v is no lighter than the bottom %v", hi, lo)
	}
	if got := c.Image.RGBAAt(60, 10); got != rackpic.RGB(border) {
		t.Errorf("the border is %v", got)
	}
}

// A dot-matrix display lights its characters' dots and leaves the rest of
// its dots faint.
func TestADotMatrixLightsItsDots(t *testing.T) {
	c := canvasLookNew(t, true)
	ink := 0xff3b30
	it := &rackpic.Item{W: 80, H: 24, Ink: &ink, FontFace: "dmd", DotPitch: 4, DotChars: 3, Text: "I"}
	r := image.Rect(0, 0, int(80*c.scale), int(24*c.scale))
	fill(c.Image, r, rackpic.RGB(0))
	c.dotMatrix(it, it.Text, rackpic.RGB(ink), r, r)
	lit, faint := 0, 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			switch p := c.Image.RGBAAt(x, y); {
			case p.R > 200:
				lit++
			case p.R > 0:
				faint++
			}
		}
	}
	if lit == 0 || faint <= lit {
		t.Errorf("%d pixels lit and %d faint", lit, faint)
	}
}

// The page's Chakra Petch is its Latin subset, so the titles are drawn in
// it, in both weights.
func TestChakraPetchHasLatinLetters(t *testing.T) {
	if panelFont("chakra", false) == nil || panelFont("chakra", true) == panelFont("chakra", false) {
		t.Error("Chakra Petch's Latin faces are not both there")
	}
}

// A left-aligned text sits in by the padding the page gave it, as a
// module's name does from its plate's edge.
func TestALeftTextSitsInByItsPadding(t *testing.T) {
	c := canvasLookNew(t, true)
	leftmost := func(pad float64) int {
		ink := 0xffffff
		it := &rackpic.Item{X: 0, Y: 0, W: 200, H: 20, Text: "VISUAL", Ink: &ink, FontFace: "chakra", FontSize: 10, FontBold: 1, PadLeft: pad}
		r := image.Rect(100, 600, 300, 620)
		fill(c.Image, r, colorBackground)
		c.pageTextStyled(-1, it, it.Text, r, r)
		for x := r.Min.X; x < r.Max.X; x++ {
			for y := r.Min.Y; y < r.Max.Y; y++ {
				if c.Image.RGBAAt(x, y).R > 128 {
					return x
				}
			}
		}
		return -1
	}
	want := int(math.Round(8 * c.scale))
	if a, b := leftmost(0), leftmost(8); a < 0 || b-a < want-1 || b-a > want+1 {
		t.Errorf("the text starts at %d unpadded and %d padded 8", a, b)
	}
}

// A text with the page's -webkit-text-stroke is heavier than without, as
// the lit word on a selector's ring is.
func TestAStrokedTextIsHeavier(t *testing.T) {
	c := canvasLookNew(t, true)
	ink := func(stroke float64) int {
		white := 0xffffff
		it := &rackpic.Item{W: 60, H: 12, Text: "attr", Ink: &white, FontFace: "b612", FontSize: 8, TextStroke: stroke}
		r := image.Rect(100, 600, 160, 612)
		fill(c.Image, r, colorBackground)
		c.pageTextStyled(-1, it, it.Text, r, r)
		sum := 0
		for x := r.Min.X; x < r.Max.X; x++ {
			for y := r.Min.Y; y < r.Max.Y; y++ {
				sum += int(c.Image.RGBAAt(x, y).G)
			}
		}
		return sum
	}
	if a, b := ink(0), ink(0.35); b <= a {
		t.Errorf("stroked text has %d ink, plain %d", b, a)
	}
}
