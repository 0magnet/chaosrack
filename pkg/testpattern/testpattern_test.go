package testpattern

import (
	"math"
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/videoin"
)

func at(f *videoin.Frame, x, y int) [3]byte {
	o := 4 * (y*f.W + x)
	return [3]byte(f.Pix[o : o+3])
}

func TestPatternsHaveNamesAndPurposes(t *testing.T) {
	var names []string
	for p := range Count {
		if p.Name() == "" || len(p.Name()) > 8 || p.Purpose() == "" || p.Brief() == "" || len(p.Brief()) > 46 || slices.Contains(names, p.Name()) {
			t.Errorf("pattern %d is called %q, for %q", p, p.Name(), p.Purpose())
		}
		names = append(names, p.Name())
	}
	if Count.Name() != "" || Pattern(-1).Purpose() != "" {
		t.Error("a pattern that there is not has a name")
	}
}

// TestPatternsAtEverySize draws every pattern at sizes that no television has.
func TestPatternsAtEverySize(t *testing.T) {
	for p := range Count {
		var f *videoin.Frame
		for _, s := range [][2]int{{0, 0}, {1, 1}, {1, 9}, {9, 1}, {2, 3}, {7, 5}, {33, 17}, {320, 180}, {481, 640}} {
			f = Draw(p, 1.5, s[0], s[1], f)
			if f.W != s[0] || f.H != s[1] || len(f.Pix) != 4*s[0]*s[1] {
				t.Fatalf("%s: %d by %d for %v", p.Name(), f.W, f.H, s)
			}
			for i := 3; i < len(f.Pix); i += 4 {
				if f.Pix[i] != 255 {
					t.Fatalf("%s has a hole at %v", p.Name(), s)
				}
			}
		}
	}
	if f := Draw(Bars75, 0, -3, 5, nil); f.W != 0 {
		t.Error("a picture less than nothing wide")
	}
}

func TestOnlyOrbitMoves(t *testing.T) {
	for p := range Count {
		a, b := Draw(p, 0, 160, 90, nil), Draw(p, 1, 160, 90, nil)
		if moved := !slices.Equal(a.Pix, b.Pix); moved != p.Moves() || a.Still == p.Moves() {
			t.Errorf("%s: moved %v, and says %v", p.Name(), moved, p.Moves())
		}
	}
}

func TestBarsAreWhereTheStandardsHaveThem(t *testing.T) {
	const w, h = 1920, 1080
	// ITU-R BT.471-1: white, then the colors at 75%, then black, evenly.
	f := Draw(Bars75, 0, w, h, nil)
	for i, want := range [][3]byte{{255, 255, 255}, {191, 191, 0}, {0, 191, 191}, {0, 191, 0}, {191, 0, 191}, {191, 0, 0}, {0, 0, 191}, {}} {
		for _, x := range []int{i * w / 8, (i+1)*w/8 - 1} {
			if got := at(f, x, h-1); got != want {
				t.Errorf("bar %d is %v at %d, not %v", i, got, x, want)
			}
		}
	}
	// SMPTE EG 1-1990 figure 2.
	f = Draw(BarsSMPTE, 0, w, h, nil)
	b := w / 7.
	for _, c := range []struct {
		x, y float64
		want [3]byte
	}{
		{0.5 * b, 0.3, [3]byte{191, 191, 191}}, {6.5 * b, 0.66, [3]byte{0, 0, 191}}, // the bars
		{0.5 * b, 0.7, [3]byte{0, 0, 191}}, {1.5 * b, 0.7, [3]byte{}}, {4.5 * b, 0.7, [3]byte{0, 191, 191}}, {6.5 * b, 0.74, [3]byte{191, 191, 191}}, // the chroma set
		{0.5 * b, 0.8, [3]byte{0, 63, 105}}, {2 * b, 0.8, [3]byte{255, 255, 255}}, {3 * b, 0.8, [3]byte{65, 0, 120}}, {4.5 * b, 0.8, [3]byte{}},
		{5.83 * b, 0.9, [3]byte{11, 11, 11}}, {5.5 * b, 0.9, [3]byte{}}, {6.5 * b, 0.9, [3]byte{}}, // the black set
	} {
		if got := at(f, int(c.x), int(c.y*h)); got != c.want {
			t.Errorf("SMPTE bars: %v at %.2f bars and %.2f down, not %v", got, c.x/b, c.y, c.want)
		}
	}
	// SMPTE RP 219-1:2014 Table C.1 (a), 1920 by 1080, and Table C.5.
	f = Draw(BarsHD, 0, w, h, nil)
	x := 0
	for i, wide := range []int{240, 205, 206, 206, 206, 206, 206, 205, 240} {
		if c := at(f, x+2, 0); c != at(f, x+wide-2, 629) || i > 0 && c == at(f, x-2, 0) {
			t.Errorf("bar %d is not from %d for %d", i, x, wide)
		}
		x += wide
	}
	if at(f, 5, 629) != [3]byte{102, 102, 102} || at(f, 5, 630) != [3]byte{0, 255, 255} || at(f, 5, 720) != [3]byte{255, 255, 0} || at(f, 5, 810) != [3]byte{38, 38, 38} {
		t.Error("the four parts of the wide bars are not 630, 90, 90 and 270 high")
	}
	if a, b := at(f, 446, 750), at(f, 1473, 750); a[0] > 1 || b[0] < 254 {
		t.Errorf("the ramp goes from %v to %v", a, b)
	}
}

func TestRampAndStepsAreEven(t *testing.T) {
	f := Draw(Ramp, 0, 256, 2, nil)
	for x := range 256 {
		if c := at(f, x, 1); c != [3]byte{byte(x), byte(x), byte(x)} {
			t.Fatalf("the ramp is %v at %d", c, x)
		}
	}
	f = Draw(Steps, 0, 110, 1, nil)
	for i := range 11 {
		if c := at(f, 10*i+5, 0); int(c[0]) != int(math.Round(25.5*float64(i))) {
			t.Errorf("step %d is %v", i, c)
		}
	}
}

func TestFinestBurstIsOnePixel(t *testing.T) {
	f := Draw(Multiburst, 0, 700, 1, nil)
	for x := 602; x < 690; x += 2 {
		if a, b := at(f, x, 0)[0], at(f, x+1, 0)[0]; max(a, b)-min(a, b) < 200 {
			t.Fatalf("the last burst has %d beside %d", a, b)
		}
	}
}

// TestShownSlidesAndDims has a pattern slide round to itself, and a level take each
// pixel down alike.
func TestShownSlidesAndDims(t *testing.T) {
	f := Draw(Ramp, 0, 64, 4, nil)
	if g := Shown(f, 1, 1, nil); !slices.Equal(g.Pix, f.Pix) {
		t.Error("a whole width on is another picture")
	}
	g := Shown(f, 0.25, 1, nil)
	for x := range 64 {
		if g.Pix[4*((x+16)%64)] != f.Pix[4*x] {
			t.Fatalf("the pixel at %d is not at %d", x, (x+16)%64)
		}
	}
	g = Shown(f, 0, 0.5, g)
	if g.Pix[4*63] != 128 || g.Pix[4*63+3] != 255 || f.Pix[4*63] != 255 {
		t.Errorf("white at half is %v, and was %v", g.Pix[4*63:4*64], f.Pix[4*63:4*64])
	}
	var m Motion
	m.Advance(Ramp, 0.5, 0.5)
	if m.Slide != 0.25 {
		t.Errorf("half a picture a second is at %v after half a second", m.Slide)
	}
	m.Advance(Ramp, -1, 0.5)
	if m.Slide != 0.75 {
		t.Errorf("backwards it is at %v", m.Slide)
	}
	m.Advance(Ramp, 0, 1)
	if m.Slide != 0 {
		t.Error("a pattern at no rate does not stand where it was drawn")
	}
	m.Advance(Orbit, -1./orbitSeconds, 3)
	if m.Slide != 0 || m.Seconds > 1e-9 {
		t.Errorf("the disk held still is at %v", m)
	}
}
