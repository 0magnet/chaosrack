package reveal

import (
	"bytes"
	"image"
	"image/color"
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/videoin"
)

const (
	testWide = 160
	testHigh = 120
)

func plain(c ...uint8) *videoin.Frame {
	return &videoin.Frame{W: 8, H: 6, Pix: bytes.Repeat(append(c, 255), 48)}
}

var (
	redPicture  = plain(200, 0, 0)
	bluePicture = plain(0, 0, 200)
)

// bench draws one frame after another, each a twentieth of a second.
type bench struct {
	clock  Clock
	raster Raster
	first  *videoin.Frame
	second *videoin.Frame
	over   bool
}

func (b *bench) frame(s Settings, mask func(m *image.RGBA)) *image.RGBA {
	m, out := image.NewRGBA(image.Rect(0, 0, testWide, testHigh)), image.NewRGBA(image.Rect(0, 0, testWide, testHigh))
	if mask != nil {
		mask(m)
	}
	var st Step
	st, b.over = b.clock.Next(s, 0.05, testWide, testHigh)
	b.raster.Draw(out, m, []image.Rectangle{out.Rect}, b.first, b.second, st)
	return out
}

// line has a line across at y, near of 255.
func line(y int, near uint8) func(*image.RGBA) {
	return func(m *image.RGBA) {
		for x := range testWide {
			m.SetRGBA(x, y, color.RGBA{255, 0, near, 255})
		}
	}
}

func count(m *image.RGBA, of func(c color.RGBA) bool) (n int) {
	for y := range testHigh {
		for x := range testWide {
			if of(m.RGBAAt(x, y)) {
				n++
			}
		}
	}
	return n
}

func red(c color.RGBA) bool  { return c.R > 150 && c.B < 50 }
func blue(c color.RGBA) bool { return c.B > 150 && c.R < 50 }

// The first picture is all there is until it is started, the second shows where the lines
// are, more and more, and at the end it is all there is.
func TestIrisOpensFromTheLinesToAllOfThePicture(t *testing.T) {
	for _, amount := range []float64{0, 1} {
		b := &bench{first: redPicture, second: bluePicture}
		s := Settings{Effect: Iris, Seconds: 1, Amount: amount}
		for range 3 {
			if m := b.frame(s, line(60, 200)); count(m, red) != testWide*testHigh || b.over {
				t.Fatal("it goes before it is started")
			}
		}
		b.clock.Start()
		was, frames := 0, 0
		for !b.over {
			m := b.frame(s, line(60, 200))
			now := count(m, func(c color.RGBA) bool { return c.B > 20 })
			if now < was {
				t.Errorf("amount %v, frame %d: %d are open, and %d were", amount, frames, now, was)
			}
			if frames == 1 && (now == 0 || now > testWide*testHigh/4) {
				t.Errorf("amount %v: %d are open as it begins", amount, now)
			}
			was = now
			frames++
			if frames > 30 {
				t.Fatal("it does not end")
			}
			if b.over && count(m, blue) != testWide*testHigh {
				t.Errorf("amount %v: at the end %d of %d have the second", amount, count(m, blue), testWide*testHigh)
			}
		}
		if frames < 19 || frames > 21 {
			t.Errorf("it took %d frames of a twentieth of its second", frames)
		}
		if b.clock.Running() {
			t.Error("it goes on")
		}
	}
}

func TestFilmsHaveAPictureOnEachHalf(t *testing.T) {
	b := &bench{first: redPicture, second: bluePicture}
	m := b.frame(Settings{Effect: Films, Amount: 0.5}, func(m *image.RGBA) { line(30, 200)(m); line(90, 50)(m) })
	if c := m.RGBAAt(80, 30); !red(c) {
		t.Errorf("the near half has %v", c)
	}
	if c := m.RGBAAt(80, 90); !blue(c) {
		t.Errorf("the far half has %v", c)
	}
	if c := m.RGBAAt(80, 60); c != (color.RGBA{}) {
		t.Errorf("beside the lines there is %v", c)
	}
}

// What the lines open goes over the time, and with the rack keeping it, never.
func TestWhatIsOpenCloses(t *testing.T) {
	for _, kept := range []bool{false, true} {
		b := &bench{first: redPicture}
		s := Settings{Effect: Films, Amount: 1, Seconds: 1, Kept: kept}
		b.frame(s, line(60, 200))
		var half, end color.RGBA
		for i := range 21 {
			m := b.frame(s, nil)
			if i == 9 {
				half = m.RGBAAt(80, 60)
			}
			end = m.RGBAAt(80, 60)
		}
		if kept && end.R != 200 || !kept && (half.R < 80 || half.R > 120 || end.R != 0) {
			t.Errorf("kept %v: %v halfway and %v at the end", kept, half, end)
		}
	}
}

// A width opens beside the lines.
func TestWidthOpensBesideTheLines(t *testing.T) {
	lit := func(width float64) int {
		b := &bench{first: redPicture}
		return count(b.frame(Settings{Effect: Films, Amount: 1, Width: width}, line(60, 200)), red)
	}
	if thin, wide := lit(0), lit(1); thin != testWide || wide < 12*testWide {
		t.Errorf("%d are open at 0 and %d at the most", thin, wide)
	}
}

func TestDepthHasOlderPictures(t *testing.T) {
	b := &bench{first: redPicture}
	s := Settings{Effect: Depth, Seconds: 2, Amount: 0.5}
	lines := func(m *image.RGBA) { line(20, 255)(m); line(60, 128)(m); line(100, 0)(m) }
	for range 50 {
		b.frame(s, lines)
	}
	b.first = bluePicture
	var m *image.RGBA
	for range 10 {
		m = b.frame(s, lines)
	}
	if c := m.RGBAAt(80, 20); !blue(c) {
		t.Errorf("the nearest has %v half a second after", c)
	}
	if c := m.RGBAAt(80, 60); !red(c) {
		t.Errorf("the middle has %v half a second after", c)
	}
	for range 20 {
		m = b.frame(s, lines)
	}
	if near, far := m.RGBAAt(80, 60), m.RGBAAt(80, 100); !blue(near) || !red(far) {
		t.Errorf("a second and a half after, the middle has %v and the farthest %v", near, far)
	}
}

func TestBurnOpensWhereItIsBright(t *testing.T) {
	half := plain(255, 255, 255)
	for y := range half.H {
		clear(half.Pix[4*y*half.W:][:4*half.W/2])
	}
	b := &bench{first: half}
	s := Settings{Effect: Burn, Amount: 0.5, Seconds: 5}
	b.frame(s, line(60, 200))
	b.first = plain(255, 255, 255)
	m := b.frame(s, nil)
	if dark, bright := m.RGBAAt(20, 60), m.RGBAAt(140, 60); dark.R != 0 || bright.R < 200 {
		t.Errorf("it has %v where it was dark and %v where it was bright", dark, bright)
	}
}

// In silence the lines are all there is, loudness keeps them, and a beat opens more.
func TestSoundKeepsItOpenAndABeatOpensIt(t *testing.T) {
	run := func(level func(i int) float64) (open []int) {
		b := &bench{first: redPicture}
		for i := range 40 {
			b.clock.Ear.Hear(level(i), 0.05)
			m := b.frame(Settings{Effect: Sound, Amount: 0.5, Seconds: 1}, line(20+i, 200))
			open = append(open, count(m, func(c color.RGBA) bool { return c.R > 0 }))
		}
		return open
	}
	if most := slices.Max(run(func(int) float64 { return 0 })); most != testWide {
		t.Errorf("in silence %d are open, and %d are in the line", most, testWide)
	}
	if steady := run(func(int) float64 { return 0.1 })[39]; steady < 5*testWide {
		t.Errorf("a steady sound has %d open", steady)
	}
	beat := run(func(i int) float64 {
		if i == 24 {
			return 0.3
		}
		return 0.02
	})
	if beat[24] < 4*beat[23] || beat[39] > 2*beat[23] {
		t.Errorf("%d are open before a beat, %d on it and %d after", beat[23], beat[24], beat[39])
	}
}

// A ball has what is right of its middle from further left, and a flat plate has it where
// it is.
func TestGlassBendsBySlope(t *testing.T) {
	ramp := &videoin.Frame{W: testWide, H: testHigh, Pix: make([]byte, 4*testWide*testHigh)}
	for i := range testWide * testHigh {
		ramp.Pix[4*i], ramp.Pix[4*i+1], ramp.Pix[4*i+3] = uint8(i%testWide), uint8(i/testWide), 255
	}
	shape := func(near func(dx, dy float64) float64) func(*image.RGBA) {
		return func(m *image.RGBA) {
			for y := range testHigh {
				for x := range testWide {
					if n := near(float64(x-80)/40, float64(y-60)/40); n >= 0 && (x%8 == 0 || y%8 == 0) {
						m.SetRGBA(x, y, color.RGBA{255, 0, uint8(255 * n), 255})
					}
				}
			}
		}
	}
	b := &bench{first: ramp}
	s := Settings{Effect: Glass, Amount: 0.5}
	flat := b.frame(s, shape(func(dx, dy float64) float64 {
		if max(dx, -dx, dy, -dy) > 1 {
			return -1
		}
		return 0.5
	}))
	if c := flat.RGBAAt(103, 67); c.R < 101 || c.R > 105 || c.G < 65 || c.G > 69 {
		t.Errorf("a flat plate has %v at 103, 67", c)
	}
	ball := b.frame(s, shape(func(dx, dy float64) float64 {
		if dx*dx+dy*dy > 1 {
			return -1
		}
		return 1 - (dx*dx+dy*dy)/2
	}))
	left, right := ball.RGBAAt(60, 60), ball.RGBAAt(100, 60)
	if left.R <= 62 || right.R >= 98 {
		t.Errorf("the ball has the picture from %d at 60 and from %d at 100", left.R, right.R)
	}
	if c := ball.RGBAAt(5, 5); c != (color.RGBA{}) {
		t.Errorf("beside the ball there is %v", c)
	}
	high := b.frame(s, shape(func(dx, dy float64) float64 {
		if dy += 0.45; dx*dx+dy*dy > 1 {
			return -1
		}
		return 1 - (dx*dx+dy*dy)/2
	}))
	if c := high.RGBAAt(56, 3); c != (color.RGBA{}) {
		t.Errorf("between a ball and the edge that it is near there is %v", c)
	}
}

// Paint is as the picture was, and dries.
func TestBrushPaintsThePictureAsItWasAndItDries(t *testing.T) {
	b := &bench{first: redPicture}
	s := Settings{Effect: Brush, Amount: 0.5, Seconds: 2}
	b.frame(s, line(40, 200))
	b.first = bluePicture
	m := b.frame(s, line(80, 200))
	if old, now := m.RGBAAt(80, 40), m.RGBAAt(80, 80); !red(old) || !blue(now) {
		t.Errorf("the old paint is %v and the new %v", old, now)
	}
	for range 30 {
		m = b.frame(s, nil)
	}
	if c := m.RGBAAt(80, 40); c.R == 0 || c.R > 150 {
		t.Errorf("after three quarters of its time it is %v", c)
	}
	for range 12 {
		m = b.frame(s, nil)
	}
	if n := count(m, func(c color.RGBA) bool { return c.R|c.B != 0 }); n != 0 {
		t.Errorf("%d are still painted after all of it", n)
	}
}

func TestAnEffectBeginsWithNothingOfTheOneBefore(t *testing.T) {
	b := &bench{first: redPicture}
	b.frame(Settings{Effect: Films, Amount: 1, Kept: true}, line(60, 200))
	if n := count(b.frame(Settings{Effect: Burn, Kept: true}, nil), red); n != 0 {
		t.Errorf("%d are left of it", n)
	}
}
