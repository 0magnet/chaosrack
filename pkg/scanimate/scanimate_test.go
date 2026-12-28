package scanimate

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/videoin"
)

func scan(s Settings, sound Sound) *Raster {
	f := &videoin.Frame{W: 4, H: 3, Pix: make([]byte, 48)}
	for i := range f.Pix {
		f.Pix[i] = 255
	}
	r := &Raster{}
	r.Scan(f, s, sound, 4, 3, TintPicture)
	return r
}

const stride = Columns + 2 // of a line that is lit all along

// at is the point of line li at column ci.
func (r *Raster) at(li, ci int) (x, y float64) {
	i := 4 * (li*stride + ci + 1)
	return float64(r.Vertices[i]), float64(r.Vertices[i+1])
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-3 }

func TestWithNothingTurnedTheRasterIsStraight(t *testing.T) {
	r := scan(Settings{Lines: 30, Sections: 5}, Sound{})
	if len(r.Lights) != 30*stride || len(r.Vertices) != 4*len(r.Lights) {
		t.Fatalf("%d points", len(r.Lights))
	}
	for li := range 30 {
		x0, y0 := r.at(li, 0)
		x1, y1 := r.at(li, Columns-1)
		if want := 3 * (1 - 2*(float64(li)+0.5)/30); !near(x0, -4) || !near(x1, 4) || !near(y0, want) || !near(y1, want) {
			t.Fatalf("line %d runs from %g, %g to %g, %g", li, x0, y0, x1, y1)
		}
		if r.Lights[li*stride] != 0 || r.Lights[li*stride+1] != 1 || r.Lights[(li+1)*stride-1] != 0 {
			t.Fatalf("line %d is not blanked at its ends alone", li)
		}
	}
	if whole := LinesMax * stride; whole > math.MaxUint16 {
		t.Errorf("%d points in the largest raster", whole)
	}
}

// Waves over 0 go down the picture, and under 0 along each line.
func TestAnOscillatorIsLockedToTheFieldOrTheLine(t *testing.T) {
	r := scan(Settings{Lines: 40, Sections: 1, Across: Oscillator{0.5, 1}}, Sound{})
	a, _ := r.at(9, 0)
	b, _ := r.at(30, 0)
	c, _ := r.at(9, Columns-1)
	if a < -4+1.4 || b > -4-1.4 || !near(c-a, 8) {
		t.Errorf("across the field: %g, %g, %g", a, b, c)
	}
	r = scan(Settings{Lines: 40, Sections: 1, Up: Oscillator{0.5, -1}}, Sound{})
	_, middle := r.at(0, Columns/2)
	_, end := r.at(0, 0)
	_, other := r.at(39, 0)
	if !near(end-middle, 3) || !near(end-other, 3*2*39./40) {
		t.Errorf("along the line: %g, %g, %g", end, middle, other)
	}
}

func TestSectionsAreBentApart(t *testing.T) {
	r := scan(Settings{Lines: 40, Sections: 4, Across: Oscillator{0.5, 0}}, Sound{})
	seen := map[float32]int{}
	for li := range 40 {
		x, _ := r.at(li, 0)
		seen[float32(math.Round(x*100)/100)]++
	}
	// The four are a quarter of a wave apart, and a sine is 0 at two of them.
	if len(seen) != 3 || seen[-4] != 20 {
		t.Errorf("%v", seen)
	}
}

// The Wobbulator: a 60 Hz tone on the left is one wave down the picture, and moves
// nothing up or down.
func TestSoundBendsTheRaster(t *testing.T) {
	s := Settings{Lines: 40, Sections: 1, Wave: WaveSound, Across: Oscillator{1, 1}, Up: Oscillator{1, 1}, Size: Oscillator{0, 0}}
	const rate = 48000
	n := s.SoundNeed(rate)
	sound := Sound{Rate: rate, Left: make([]float32, n), Right: make([]float32, n)}
	for i := range n {
		sound.Left[i] = float32(0.25 * math.Sin(2*math.Pi*60*float64(i)/rate))
	}
	r := scan(s, sound)
	a, y := r.at(9, 0)
	b, _ := r.at(30, 0)
	if a < -4+1.4 || b > -4-1.4 || !near(y, 3*(1-2*9.5/40)) {
		t.Errorf("%g and %g, at %g", a, b, y)
	}
	silent := scan(s, Sound{Rate: rate})
	if x, _ := silent.at(9, 0); !near(x, -4) {
		t.Errorf("silence bends it to %g", x)
	}
}

func TestWavesKeepTheirBounds(t *testing.T) {
	for wave := range Wave(len(WaveNames)) {
		s := Settings{Wave: wave}
		for i := range 400 {
			v := s.bend(Oscillator{Waves: 1}, float64(i)/100-2, 0.3, []float32{1, 1, 1}, nil, 60)
			if v < -1 || v > 1 || math.IsNaN(v) {
				t.Fatalf("%s is %g", WaveNames[wave], v)
			}
		}
	}
}

func TestDriftFallsBackIntoLock(t *testing.T) {
	var d Drift
	for range 90 {
		d.Step(1./60, 0.5)
	}
	if got := d.Step(0, 0.5); !near(got, -0.25) {
		t.Errorf("after 1.5 s at half a wave a second it is at %g", got)
	}
	for range 60 {
		d.Step(1./60, 0)
	}
	if got := d.Step(0, 0); got != 0 {
		t.Errorf("a second after RATE is back at 0 it is at %g", got)
	}
}

func TestArtworkHasALineForEachWord(t *testing.T) {
	var a Artwork
	rows := func(text string) (n int) {
		f, lit := a.Frame(text), false
		for y := range f.H {
			row := false
			for x := range f.W {
				row = row || f.Pix[4*(y*f.W+x)] > 128
			}
			if row && !lit {
				n++
			}
			lit = row
		}
		return n
	}
	for text, want := range map[string]int{"": 0, "I": 1, "one two": 2, "A B C D E F G": 5} {
		if got := rows(text); got != want {
			t.Errorf("%q is on %d lines, want %d", text, got, want)
		}
	}
	if first := a.Frame("HI"); first != a.Frame("HI") {
		t.Error("the same text is drawn twice")
	}
}

func TestColorComesBack(t *testing.T) {
	key, light := pointTint(128, 64, 0, TintPicture, 0)
	if c := Color(key); math.Abs(float64(light)-0.5) > 0.01 || c[0] != 1 || math.Abs(float64(c[1])-0.5) > 0.01 || c[2] != 0 {
		t.Errorf("%v at %g", c, light)
	}
}

func BenchmarkScan(b *testing.B) {
	var a Artwork
	f, r := a.Frame("CHAOSRACK"), &Raster{}
	phase := 0.0
	s := Settings{Lines: 120, Sections: 1, Across: Oscillator{0.1, 1}, Up: Oscillator{0.2, -1}, Size: Oscillator{0.1, -1}}
	s.Still = true
	for b.Loop() {
		phase += 0.01
		s.Phase = phase
		r.Scan(f, s, Sound{}, 4, 3, TintBrightness)
	}
}

// A picture that stands is drawn once, and a change of a knob or a pixel is seen.
func TestAPictureThatStandsIsDrawnOnce(t *testing.T) {
	f := &videoin.Frame{W: 1, H: 1, Pix: []byte{255, 255, 255, 255}}
	r, s := &Raster{}, Settings{Lines: 20, Still: true}
	r.Scan(f, s, Sound{}, 4, 3, TintPicture)
	r.Vertices[4] = 99
	r.Scan(f, s, Sound{}, 4, 3, TintPicture)
	if r.Vertices[4] != 99 {
		t.Error("it is drawn again")
	}
	s.Phase = 0.5
	r.Scan(f, s, Sound{}, 4, 3, TintPicture)
	if r.Vertices[4] == 99 {
		t.Error("a knob is not seen")
	}
	s.Still = false
	f.Pix[0], f.Pix[1], f.Pix[2] = 0, 0, 0
	r.Scan(f, s, Sound{}, 4, 3, TintPicture)
	if len(r.Lights) != 0 {
		t.Error("a new picture is not seen")
	}
}

// Dark stretches are left out: of a line with one light half there is that half.
func TestTheBeamSkipsTheDark(t *testing.T) {
	f := &videoin.Frame{W: 2, H: 1, Pix: []byte{0, 0, 0, 255, 255, 255, 255, 255}}
	r := &Raster{}
	r.Scan(f, Settings{Lines: LinesMin}, Sound{}, 4, 3, TintPicture)
	if n := len(r.Lights) / LinesMin; n < Columns/2 || n > Columns/2+3 {
		t.Errorf("%d points a line", n)
	}
	if r.Lights[0] != 0 || r.Lights[1] != 1 || math.Abs(float64(r.Vertices[4])) > 0.05 {
		t.Errorf("it begins at %g, as bright as %g and %g", r.Vertices[4], r.Lights[0], r.Lights[1])
	}
}

// The path of any picture has no more points than a 16 bit index can name.
func TestThePathIsShortEnough(t *testing.T) {
	f := &videoin.Frame{W: Columns, H: LinesMax, Pix: make([]byte, 4*Columns*LinesMax)}
	for i := range f.Pix {
		f.Pix[i] = byte(255 * (i / 4 % 2))
	}
	r := &Raster{}
	r.Scan(f, Settings{Lines: LinesMax}, Sound{}, 4, 3, TintPicture)
	if n := len(r.Lights); n > math.MaxUint16 || n < Columns*LinesMax/2 {
		t.Errorf("%d points", n)
	}
}
