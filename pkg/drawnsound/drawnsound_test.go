package drawnsound

import (
	"math"
	"testing"
)

const testRate = 48000

// painted is a score of the levels that at gives, by column and by row from the bottom.
func painted(wide, high int, at func(x, y int) byte) *Score {
	s := &Score{Wide: wide, High: high, Levels: make([]byte, wide*high)}
	for x := range wide {
		for y := range high {
			s.Levels[x*high+y] = at(x, y)
		}
	}
	return s
}

func played(s *Score, ink Ink, set Settings, seconds float64) []float32 {
	p := NewPlayer(testRate)
	p.Hear(s.Heard(ink))
	p.Set(copied(set))
	out := make([]float32, int(seconds*testRate))
	p.Next(out)
	return out
}

// power is how strong the tone at hertz is in x, as the height of a sine.
func power(x []float32, hertz float64) float64 {
	var re, im float64
	for i, v := range x {
		w := 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(len(x)))
		s, c := math.Sincos(2 * math.Pi * hertz * float64(i) / testRate)
		re, im = re+w*float64(v)*c, im+w*float64(v)*s
	}
	return 4 * math.Hypot(re, im) / float64(len(x))
}

func loudness(x []float32) (rms, peak float64) {
	for _, v := range x {
		rms += float64(v) * float64(v)
		peak = max(peak, math.Abs(float64(v)))
	}
	return math.Sqrt(rms / float64(len(x))), peak
}

var held = Settings{Motion: MotionHold, Seconds: 10, Low: 55, High: 7040, Level: 1}

// A steady tone made of frames is the sine it stands for, to 80 dB.
func TestAHeldPointIsAPureTone(t *testing.T) {
	const high = 505 // a row to each of the seven octaves' tones
	s := painted(1, high, func(_, y int) byte {
		if y == 72*3 {
			return 255
		}
		return 0
	})
	x := played(s, Ink{}, held, 2)[testRate:]
	a := power(x, 440)
	if a < 0.05 {
		t.Fatalf("440 Hz is %.4f high", a)
	}
	rms, _ := loudness(x)
	near := 0.0 // the rows beside it, of which each point of the picture is a little
	for n := -3; n <= 3; n++ {
		a := power(x, 440*math.Exp2(float64(n)/tonesOctave))
		near += a * a / 2
	}
	if math.Abs(near-rms*rms) > 0.05*rms*rms {
		t.Errorf("its tones have a power of %.3g of the sound's %.3g", near, rms*rms)
	}
	for _, hertz := range []float64{100, 300, 880, 1320, 5000, 12000} {
		if other := power(x, hertz); other > a*1e-4 {
			t.Errorf("%v Hz is only %.0f dB down", hertz, 20*math.Log10(a/other))
		}
	}
}

// Whatever the picture and however it is changed, no step in the sound is larger than
// its tones can make, and it does not clip.
func TestNothingClicks(t *testing.T) {
	line := func(level byte) *Score {
		return painted(64, 200, func(_, y int) byte {
			if y == 60 {
				return level
			}
			return 0
		})
	}
	p := NewPlayer(testRate)
	s := line(255)
	p.Hear(s.Heard(Ink{}))
	set := held
	set.High = 1760
	p.Set(copied(set))
	x := make([]float32, 4096)
	p.Next(x)
	steepest := func(x []float32) (most float64) {
		for i := range x[1:] {
			most = max(most, math.Abs(float64(x[i+1]-x[i])))
		}
		return most
	}
	still := steepest(x[1024:])
	for name, turn := range map[string]func(){
		"another picture": func() { d := line(90); p.Hear(d.Heard(Ink{})) },
		"another place":   func() { set.Position = 0.9; p.Set(copied(set)) },
		"off":             func() { set.Motion = MotionOff; p.Set(copied(set)) },
	} {
		p.Next(x[:777])
		turn()
		p.Next(x)
		if got := steepest(x); got > 1.3*still {
			t.Errorf("%s: a step of %.4f where the tone's are %.4f", name, got, still)
		}
		set.Motion, set.Position = MotionHold, 0
		p.Set(copied(set))
	}
}

// A dark picture is about as loud as a bright one, neither clips, and gray under the
// floor is silent.
func TestLoudnessOfPictures(t *testing.T) {
	blob := func(top int) *Score {
		return painted(200, 300, func(x, y int) byte {
			d := math.Hypot(float64(x-100), float64(y-150)) / 100
			return byte(max(float64(top)*(1-d), 0))
		})
	}
	set := held
	set.Motion, set.Seconds = MotionScan, 2
	bright, peak := loudness(played(blob(255), Ink{Floor: 0.15}, set, 2))
	dark, _ := loudness(played(blob(90), Ink{Floor: 0.15}, set, 2))
	white, whitePeak := loudness(played(painted(200, 300, func(int, int) byte { return 255 }), Ink{Floor: 0.15}, set, 2))
	if whitePeak > 1.6 || peak > 1.6 {
		t.Errorf("at the top of LEVEL the peaks are %.2f and %.2f", whitePeak, peak)
	}
	if math.Abs(white-loudest) > 0.05*loudest {
		t.Errorf("a white picture has %.3f rms, not %.3f", white, loudest)
	}
	if d := 20 * math.Log10(bright/dark); math.Abs(d) > 6 {
		t.Errorf("the bright picture is %.1f dB louder than the dark one", d)
	}
	if gray, _ := loudness(played(painted(200, 300, func(int, int) byte { return 35 }), Ink{Floor: 0.15}, set, 1)); gray != 0 {
		t.Errorf("gray under the floor has %.4f rms", gray)
	}
	if ink, _ := loudness(played(painted(200, 300, func(int, int) byte { return 255 }), Ink{Dark: true, Floor: 0.15}, set, 1)); ink != 0 {
		t.Errorf("white paper has %.4f rms", ink)
	}
}

// The place that is read goes as the motion says.
func TestMotions(t *testing.T) {
	s := painted(4, 4, func(int, int) byte { return 255 })
	at := func(m int, position, seconds float64) float64 {
		p := NewPlayer(testRate)
		p.Hear(s.Heard(Ink{}))
		set := held
		set.Motion, set.Seconds, set.Position = m, 1, position
		p.Set(copied(set))
		p.Next(make([]float32, int(seconds*testRate)))
		return p.At()
	}
	for _, step := range []struct {
		motion            int
		position, seconds float64
		want              float64
	}{
		{MotionScan, 0, 0.25, 0.25}, {MotionScan, 0, 1.25, 0.25}, {MotionScan, 0.5, 0.75, 0.25},
		{MotionBack, 0, 0.25, 0.75}, {MotionSwing, 0, 0.75, 0.75}, {MotionSwing, 0, 1.25, 0.75}, {MotionSwing, 0, 2.25, 0.25},
		{MotionHold, 0.4, 3, 0.4}, {MotionHold, 1, 1, 1},
	} {
		if got := at(step.motion, step.position, step.seconds); math.Abs(got-step.want) > 0.02 {
			t.Errorf("motion %d at %v after %v s is at %.3f, not %v", step.motion, step.position, step.seconds, got, step.want)
		}
	}
}

// With LOW over HIGH the picture stands on its head.
func TestLowOverHigh(t *testing.T) {
	s := painted(1, 100, func(_, y int) byte {
		if y > 80 {
			return 255
		}
		return 0
	})
	for _, hertz := range []bool{false, true} {
		set := held
		set.Low, set.High, set.Hertz = 1760, 110, hertz
		x := played(s, Ink{}, set, 1)
		low, high := band(x, 110, 200), band(x, 1200, 1760)
		if low < 100*high {
			t.Errorf("in hertz %v: %.2g below, %.2g above", hertz, low, high)
		}
	}
}

// band is the power of x between two pitches, in steps of 5 Hz.
func band(x []float32, from, to float64) (sum float64) {
	for f := from; f <= to; f += 5 {
		a := power(x[len(x)/2:], f)
		sum += a * a
	}
	return sum
}

func BenchmarkSecondOfSound(b *testing.B) {
	s := painted(512, 360, func(x, y int) byte { return byte(x ^ y) }) //nolint:gosec // any picture
	for _, c := range []struct {
		name string
		set  func(*Settings)
	}{{"seven octaves", func(*Settings) {}}, {"hertz", func(s *Settings) { s.Hertz = true }}, {"ten octaves", func(s *Settings) { s.Low, s.High = 20, 20480 }}} {
		b.Run(c.name, func(b *testing.B) {
			p := NewPlayer(testRate)
			p.Hear(s.Heard(Ink{}))
			set := held
			set.Motion = MotionScan
			c.set(&set)
			p.Set(copied(set))
			out := make([]float32, testRate)
			for b.Loop() {
				p.Next(out)
			}
		})
	}
}

func BenchmarkScore(b *testing.B) {
	pix := make([]byte, 4*640*480)
	for i := range pix {
		pix[i] = byte(i * 7)
	}
	for b.Loop() {
		ScoreOf(pix, 640, 480).Heard(Ink{})
	}
}

func copied(s Settings) *Settings { return &s }
