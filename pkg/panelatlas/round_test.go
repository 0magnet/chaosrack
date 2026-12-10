package panelatlas

import (
	"image"
	"math"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1.5/255 }

func TestCSSColorsReadAsTheBrowserWritesThem(t *testing.T) {
	cases := []struct {
		in         string
		r, g, b, a float64
	}{
		{"rgb(136, 136, 136)", 136.0 / 255, 136.0 / 255, 136.0 / 255, 1},
		{"rgba(58, 123, 255, 0.4)", 58.0 / 255 * 0.4, 123.0 / 255 * 0.4, 0.4, 0.4},
		{"rgb(255 59 48 / 50%)", 0.5, 59.0 / 255 * 0.5, 48.0 / 255 * 0.5, 0.5},
		{"color(srgb 1 0 0.5)", 1, 0, 0.5, 1},
		{"#ff3b30", 1, 59.0 / 255, 48.0 / 255, 1},
		{"#fff", 1, 1, 1, 1},
		{"transparent", 0, 0, 0, 0},
	}
	for _, c := range cases {
		p, err := cssColorParse(c.in)
		if err != nil {
			t.Fatalf("%s: %v", c.in, err)
		}
		if !near(p.r, c.r) || !near(p.g, c.g) || !near(p.b, c.b) || !near(p.a, c.a) {
			t.Errorf("%s = %+v", c.in, p)
		}
	}
	if _, err := cssColorParse("color-mix(in srgb, red, blue)"); err == nil {
		t.Error("an unread color was taken")
	}
}

func TestUnsetStopsAreSpreadBetweenTheirNeighbors(t *testing.T) {
	g, err := gradientParse("linear-gradient(rgb(255, 0, 0), rgb(0, 255, 0), rgb(0, 0, 255) 80%, rgb(255, 255, 255))")
	if err != nil {
		t.Fatal(err)
	}
	at, _ := gradientStopsPx(g.stops, 100)
	want := []float64{0, 40, 80, 100}
	for i := range want {
		if math.Abs(at[i]-want[i]) > 1e-9 {
			t.Fatalf("stops at %v, want %v", at, want)
		}
	}
}

func TestAStopBeforeTheOneBeforeItIsMovedUpToIt(t *testing.T) {
	g, err := gradientParse("repeating-linear-gradient(45deg, rgb(23, 23, 23), rgb(23, 23, 23) 2px, rgb(35, 35, 35) 1px, rgb(35, 35, 35) 4px)")
	if err != nil {
		t.Fatal(err)
	}
	at, _ := gradientStopsPx(g.stops, 50)
	if at[2] != 2 {
		t.Fatalf("stops at %v", at)
	}
}

func TestARadialGradientIsItsFirstColorAtItsCenter(t *testing.T) {
	g, err := gradientParse("radial-gradient(circle at 35% 28%, rgb(136, 136, 136), rgb(58, 58, 58) 68%, rgb(34, 34, 34))")
	if err != nil {
		t.Fatal(err)
	}
	b := g.layout(76, 76)
	if c := b.colorAt(0.35*76, 0.28*76); !near(c.r, 136.0/255) {
		t.Fatalf("center %+v", c)
	}
	// The farthest corner from (35%, 28%) is the bottom right, at 100%.
	if c := b.colorAt(76, 76); !near(c.r, 34.0/255) {
		t.Fatalf("farthest corner %+v", c)
	}
}

func TestALinearGradientRunsCornerToCornerAt45Degrees(t *testing.T) {
	g, err := gradientParse("linear-gradient(45deg, rgb(0, 0, 0), rgb(255, 255, 255))")
	if err != nil {
		t.Fatal(err)
	}
	b := g.layout(10, 10)
	if c := b.colorAt(0, 10); !near(c.r, 0) {
		t.Errorf("bottom left %+v", c)
	}
	if c := b.colorAt(10, 0); !near(c.r, 1) {
		t.Errorf("top right %+v", c)
	}
	if c := b.colorAt(5, 5); !near(c.r, 0.5) {
		t.Errorf("middle %+v", c)
	}
}

func TestBoxShadowsReadAsTheBrowserWritesThem(t *testing.T) {
	s, err := boxShadowParse("rgba(58, 123, 255, 0.4) 0px 0px 0px 2px, rgb(0, 0, 0) 0px 1px 2px 0px, rgb(154, 154, 154) 0px 1px 1px 0px inset")
	if err != nil {
		t.Fatal(err)
	}
	if len(s) != 3 || s[0].spread != 2 || s[1].y != 1 || s[1].blur != 2 || !s[2].inset || s[2].inset == s[1].inset {
		t.Fatalf("%+v", s)
	}
	if s, err := boxShadowParse("none"); err != nil || s != nil {
		t.Fatalf("none: %v %v", s, err)
	}
}

// pixel is img's premultiplied pixel at x, y as floats.
func pixel(img *image.RGBA, x, y int) premul {
	i := img.PixOffset(x, y)
	return premul{float64(img.Pix[i]) / 255, float64(img.Pix[i+1]) / 255, float64(img.Pix[i+2]) / 255, float64(img.Pix[i+3]) / 255}
}

// The page's own default knob cap (panel.css .knob) as Brave computes it.
var capDefault = Round{
	Diameter:        80,
	Border:          2,
	BorderColor:     "rgb(17, 17, 17)",
	BackgroundColor: "rgba(0, 0, 0, 0)",
	BackgroundImage: "radial-gradient(circle at 35% 28%, rgb(136, 136, 136), rgb(58, 58, 58) 68%, rgb(34, 34, 34))",
	BoxShadow:       "rgb(0, 0, 0) 0px 1px 2px 0px, rgb(154, 154, 154) 0px 1px 1px 0px inset, rgb(0, 0, 0) 0px -2px 3px 0px inset",
}

func TestACapIsItsGradientInsideItsBorderAndClearOutside(t *testing.T) {
	img, err := capDefault.Draw(1, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	side := img.Bounds().Dx()
	c := side / 2
	if got := pixel(img, 0, 0); got.a != 0 {
		t.Errorf("corner %+v", got)
	}
	// The border, 1.5 px in from the left edge of the 80 px box.
	if got := pixel(img, c-40, c); !near(got.r, 17.0/255) || !near(got.a, 1) {
		t.Errorf("border %+v", got)
	}
	// The gradient's center, clear of the inset shadows.
	at := pixel(img, c-38+26, c-38+21)
	if math.Abs(at.r-136.0/255) > 4.0/255 {
		t.Errorf("highlight %+v", at)
	}
	// The drop shadow reaches below the cap and not above it.
	below, above := pixel(img, c, c+41), pixel(img, c, c-42)
	if below.a <= above.a {
		t.Errorf("shadow below %+v above %+v", below, above)
	}
}

func TestACapIsDrawnAtItsScale(t *testing.T) {
	one, err := capDefault.Draw(1, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	two, err := capDefault.Draw(2, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if d := two.Bounds().Dx() - 2*one.Bounds().Dx(); d < -3 || d > 3 {
		t.Fatalf("sides %d and %d", one.Bounds().Dx(), two.Bounds().Dx())
	}
}

func TestAnUnreadStyleIsAnError(t *testing.T) {
	r := capDefault
	r.BackgroundImage = "conic-gradient(red, blue)"
	if _, err := r.Draw(1, 0, 0); err == nil {
		t.Fatal("a conic gradient was drawn")
	}
}

func TestAnLEDsMasksShareTheirCenter(t *testing.T) {
	m := LED{Diameter: 4, Band: 1, GlowBlur: 4}.Draw(2, 0, 0)
	if m.Dot.Bounds() != m.Band.Bounds() || m.Dot.Bounds() != m.Glow.Bounds() {
		t.Fatal("masks of different sizes")
	}
	c := m.Dot.Bounds().Dx() / 2
	if pixel(m.Dot, c, c).a != 1 {
		t.Error("the dot is not solid at its center")
	}
	if pixel(m.Band, c, c).a != 0 || pixel(m.Band, c-4, c).a == 0 {
		t.Error("the band is not a ring at the dot's edge")
	}
	if pixel(m.Glow, c, c).a != 0 || pixel(m.Glow, c-6, c).a == 0 {
		t.Error("the glow is not outside the dot")
	}
}

func TestASheetKeepsEverySpriteWhereItSaid(t *testing.T) {
	s := SheetNew()
	img, err := capDefault.Draw(1, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	var rects []image.Rectangle
	for range 40 {
		rects = append(rects, s.Add(img))
	}
	for _, r := range rects {
		if !r.In(image.Rect(0, 0, sheetWidth, s.Height())) {
			t.Fatalf("%v outside the sheet", r)
		}
		mid := r.Min.Add(r.Size().Div(2))
		if pixel(s.Image, mid.X, mid.Y) != pixel(img, img.Bounds().Dx()/2, img.Bounds().Dy()/2) {
			t.Fatalf("sprite at %v lost", r)
		}
	}
}

// A character's masks: its lit dots where the font lights them, its dark
// dots everywhere else, and the glow only round the lit ones.
func TestADotGlyphLightsTheFontsDots(t *testing.T) {
	const pitch = 10
	m := DotGlyph{Rune: '1', Pitch: pitch, GlowDeviation: 0.1}.Draw(1, 0, 0)
	if m.Blank {
		t.Fatal("'1' drawn blank")
	}
	at := func(img *image.RGBA, col, row int) uint8 {
		x, y := m.Margin+col*pitch+pitch/2, m.Margin+row*pitch+pitch/2
		return img.Pix[img.PixOffset(x, y)+3]
	}
	// '1' is 00100 on its first row.
	if at(m.Lit, 2, 0) != 255 || at(m.Dark, 2, 0) != 0 {
		t.Errorf("the lit dot: lit %d, dark %d", at(m.Lit, 2, 0), at(m.Dark, 2, 0))
	}
	if at(m.Lit, 0, 0) != 0 || at(m.Dark, 0, 0) != 255 {
		t.Errorf("a dark dot: lit %d, dark %d", at(m.Lit, 0, 0), at(m.Dark, 0, 0))
	}
	beside := m.Glow.Pix[m.Glow.PixOffset(m.Margin+2*pitch, m.Margin+pitch/2)+3]
	if beside == 0 || at(m.Glow, 0, 6) != 0 {
		t.Errorf("the glow: beside a lit dot %d, far from one %d", beside, at(m.Glow, 0, 6))
	}
	// Between two dots, nothing.
	if v := m.Dark.Pix[m.Dark.PixOffset(m.Margin+pitch, m.Margin+pitch/2)+3]; v != 0 {
		t.Errorf("the gap between dots is %d", v)
	}
	if !(DotGlyph{Rune: ' ', Pitch: pitch}.Draw(1, 0, 0).Blank) {
		t.Error("a space is not blank")
	}
}
