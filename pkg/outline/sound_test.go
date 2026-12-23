package outline

import (
	"math"
	"math/cmplx"
	"testing"

	"github.com/0magnet/go-dsp/fft"
)

const testRate = 48000

// soundPlay is n samples of a note at hz of s, in stretches, each begins with
// before.
func soundPlay(s *Sound, hz float64, n int, before func(at int)) (left, right []float64) {
	const stretch = 800 // a frame's worth
	turns := 0.0
	var r Reader
	for at := 0; at < n; at += stretch {
		if before != nil {
			before(at)
		}
		s.Run(stretch)
		s.Aim(&r, hz)
		for i := range stretch {
			x, y := s.Read(&r, i, turns)
			left, right = append(left, x), append(right, y)
			turns += hz / testRate
		}
	}
	return left[:n], right[:n]
}

// strayDB is the strongest thing in x that is no harmonic of hz, in decibels
// against the strongest that is.
func strayDB(x []float64, hz float64) (db, at float64) {
	n := len(x)
	windowed := make([]float64, n)
	for i, y := range x {
		p := 2 * math.Pi * float64(i) / float64(n)
		// Blackman and Harris's, whose sides are 92 dB down.
		windowed[i] = y * (0.35875 - 0.48829*math.Cos(p) + 0.14128*math.Cos(2*p) - 0.01168*math.Cos(3*p))
	}
	spectrum := fft.FFTReal(windowed)
	in, out := 0.0, 0.0
	for b := 8; b < n/2; b++ {
		f := float64(b) * testRate / float64(n)
		k := math.Round(f / hz)
		a := cmplx.Abs(spectrum[b])
		if k >= 1 && math.Abs(f-k*hz) < 5.0*testRate/float64(n) {
			in = max(in, a)
		} else if a > out {
			out, at = a, f
		}
	}
	return 20 * math.Log10(out/in), at
}

func testStar(t *testing.T) *Cycle {
	t.Helper()
	var star []Point
	for i := range 5 {
		s, c := math.Sincos(2 * math.Pi * float64(i*2%5) / 5)
		star = append(star, Point{c, s, 0.3 * float64(i%2)})
	}
	c, ok := CyclePolygon(star)
	if !ok {
		t.Fatal("no star")
	}
	return c
}

func TestNoNoteFoldsBack(t *testing.T) {
	for _, note := range []int{1, 4} {
		c := testStar(t)
		c.Note = note
		w := NewWave(c)
		for _, hz := range []float64{110.3, 440.7, 1046.5, 2093.4, 4186.3} {
			s := NewSound(testRate)
			s.WaveSet(w)
			left, _ := soundPlay(s, hz, 1<<15, nil)
			db, at := strayDB(left, hz/float64(note))
			t.Logf("note %d at %.0f Hz: %.1f dB, at %.0f Hz", note, hz, db, at)
			if db > -80 {
				t.Errorf("note %d at %v Hz has %.1f dB at %.0f Hz that is no harmonic of it", note, hz, db, at)
			}
		}
	}
}

func TestTheSoundDrawsTheOutline(t *testing.T) {
	c := testStar(t)
	s := NewSound(testRate)
	s.WaveSet(NewWave(c))
	s.TurnSet(turnZ(30))
	const hz = 220
	left, right := soundPlay(s, hz, 4800, nil)
	l := c.Loudness()
	m := l.Mix(turnZ(30))
	worst := 0.0
	for i := range left {
		x, y := m.Of(c.At(float64(i) * hz / testRate))
		worst = max(worst, math.Hypot(x-left[i], y-right[i]))
	}
	t.Logf("%.4f off at most", worst)
	if worst > 0.02 { // a corner is rounded by the harmonics over what is heard
		t.Errorf("the sound is %v off the outline", worst)
	}
}

// Turned by a hand a turn a second, and seen only sixty times a second, a pure
// tone gets sides where the turning puts them and nothing else.
func TestATurnMakesNoZipperNoise(t *testing.T) {
	c := CycleSampled(circle(200))
	c.Harmonics = c.Harmonics[:1]
	c.Harmonics[0][2] = 0.4
	s := NewSound(testRate)
	s.WaveSet(NewWave(c))
	const hz = 440.0
	left, _ := soundPlay(s, hz, 1<<16, func(at int) {
		a := 2 * math.Pi * float64(at) / testRate
		sn, cs := math.Sincos(a)
		s.TurnSet([3][3]float64{{cs, 0, sn}, {0, 1, 0}, {-sn, 0, cs}})
	})
	n := len(left)
	for i := range left {
		left[i] *= 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(n))
	}
	spectrum := fft.FFTReal(left)
	near, far := 0.0, 0.0
	for b := 8; b < n/2; b++ {
		f := float64(b) * testRate / float64(n)
		if math.Abs(f-hz) < 25 {
			near = max(near, cmplx.Abs(spectrum[b]))
		} else {
			far = max(far, cmplx.Abs(spectrum[b]))
		}
	}
	db := 20 * math.Log10(far/near)
	t.Logf("%.1f dB", db)
	if db > -60 {
		t.Errorf("turning makes %.1f dB of something else", db)
	}
}

func TestAChangeDoesNotClick(t *testing.T) {
	a, b := NewWave(CycleSampled(circle(200))), NewWave(testStar(t))
	s := NewSound(testRate)
	s.WaveSet(a)
	left, right := soundPlay(s, 220, 9600, func(at int) {
		switch at {
		case 1600, 4000:
			s.WaveSet(b)
		case 2400:
			s.WaveSet(a)
		case 8000:
			s.WaveSet(nil)
		}
	})
	step := func(x []float64, lo, hi int) (most float64) {
		for i := lo + 1; i < hi; i++ {
			most = max(most, math.Abs(x[i]-x[i-1]))
		}
		return most
	}
	for _, x := range [][]float64{left, right} {
		// The star alone, from where it has taken over, is as steep as it gets.
		if all, alone := step(x, 0, len(x)), step(x, 6000, 8000); all > 1.1*max(alone, 2*math.Pi*220/testRate) {
			t.Errorf("a change steps by %v, the star by %v", all, alone)
		}
		if end := step(x, 9599-10, 9600); end > 1e-9 {
			t.Errorf("with no outline it still moves by %v", end)
		}
	}
}

func TestEveryOutlineAndTurnIsAsLoud(t *testing.T) {
	flat, _ := CyclePolygon(square)
	for name, c := range map[string]*Cycle{"circle": CycleSampled(circle(200)), "star": testStar(t), "square": flat} {
		l := c.Loudness()
		for deg := 0.0; deg <= 90; deg += 10 {
			s, cs := math.Sincos(deg * math.Pi / 180)
			m := l.Mix([3][3]float64{{cs, 0, s}, {0, 1, 0}, {-s, 0, cs}})
			power := 0.0
			for i := range 512 {
				x, y := m.Of(c.At(float64(i) / 512))
				power += (x*x + y*y) / 512
			}
			if db := 10 * math.Log10(power/(2*levelPower)); math.Abs(db) > 1 {
				t.Errorf("%s turned %v is %.2f dB off", name, deg, db)
			}
		}
	}
}
