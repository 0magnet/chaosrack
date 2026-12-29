package videochain

import (
	"math"
	"testing"
)

// leveledPixel is a pixel of a picture of one color at the settings.
func leveledPixel(s *Settings, r, g, b byte) [4]byte {
	var c Chain
	return [4]byte(c.Next([]byte{r, g, b, 255}, 1, 1, s.Step(1./30, 1, 1), true))
}

func TestLevels(t *testing.T) {
	for _, c := range []struct {
		knobs    []float64
		in, want [3]byte
	}{
		{[]float64{LevelsInvert, 1}, [3]byte{220, 30, 0}, [3]byte{35, 225, 255}},
		{[]float64{LevelsInvert, 0.5}, [3]byte{220, 30, 0}, [3]byte{128, 128, 128}},
		{[]float64{LevelsBright, 0.2}, [3]byte{220, 30, 0}, [3]byte{255, 81, 51}},
		{[]float64{LevelsBright, -1}, [3]byte{255, 200, 0}, [3]byte{0, 0, 0}},
		{[]float64{LevelsContrast, 0}, [3]byte{220, 30, 0}, [3]byte{128, 128, 128}},
		{[]float64{LevelsContrast, 2}, [3]byte{140, 110, 255}, [3]byte{255, 0, 255}},
		{[]float64{LevelsGamma, 2}, [3]byte{64, 255, 0}, [3]byte{128, 255, 0}},
		{[]float64{LevelsSteps, 2}, [3]byte{120, 135, 255}, [3]byte{0, 255, 255}},
		{[]float64{LevelsSteps, 3}, [3]byte{50, 135, 230}, [3]byte{0, 128, 255}},
		{[]float64{LevelsColor, 0}, [3]byte{255, 0, 0}, [3]byte{76, 76, 76}},
		{[]float64{LevelsColor, 2}, [3]byte{120, 100, 100}, [3]byte{134, 94, 94}},
		// The negative is of what the others leave, and halfway to it is gray.
		{[]float64{LevelsInvert, 1, LevelsSteps, 2}, [3]byte{120, 135, 255}, [3]byte{255, 0, 0}},
		{[]float64{LevelsInvert, 0.5, LevelsBright, 0.4, LevelsGamma, 3}, [3]byte{120, 135, 255}, [3]byte{128, 128, 128}},
	} {
		s := set(c.knobs...)
		if !s.Up() {
			t.Errorf("%v: nothing is on", c.knobs)
		}
		got := leveledPixel(s, c.in[0], c.in[1], c.in[2])
		if d := apart(got[:3], c.want[:]); d > 1 || got[3] != 255 {
			t.Errorf("%v: %v is %v, want %v", c.knobs, c.in, got, c.want)
		}
	}
}

// What the key takes out is still out in the negative, and the key goes by its colors.
func TestTheLevelsLeaveTheKeysHoles(t *testing.T) {
	var c Chain
	// The green's negative is a purple, of the hue 311.
	out := c.Next(testPicture(0), testW, testH, set(LevelsInvert, 1, KeyOn, 1, KeyHue, 311).Step(0, testW, testH), true)
	if hole := at(out, 5, 5); hole != [4]byte{} {
		t.Errorf("the hole is %v", hole)
	}
	if white := at(out, 73, 27); white != [4]byte{5, 5, 5, 255} {
		t.Errorf("the white is %v", white)
	}
}

// The feedback is of the leveled picture and does not come through the levels again: a
// picture that stands gives the same one each time.
func TestTheFeedbackIsNotInvertedAgain(t *testing.T) {
	var c Chain
	s := set(LevelsInvert, 1, FeedbackOn, 1, FeedbackGain, 0.95)
	step := s.Step(1./30, testW, testH)
	first := c.Next(testPicture(0), testW, testH, step, true)
	for range 10 {
		if d := apart(c.Next(testPicture(0), testW, testH, step, true), first); d > 1 {
			t.Fatalf("it is %d of 255 off the first", d)
		}
	}
}

// flashesMost is the most flashes in any second of light, asked perSecond times a second:
// pairs of changes the other way of a tenth and more (WCAG 2.3.1).
func flashesMost(light []float64, perSecond int) int {
	var turns []int
	low, high, way := light[0], light[0], 0
	for i, x := range light {
		low, high = min(low, x), max(high, x)
		switch {
		case way <= 0 && x-low >= 0.1:
			turns, way, high = append(turns, i), 1, x
		case way >= 0 && high-x >= 0.1:
			turns, way, low = append(turns, i), -1, x
		}
	}
	most := 0
	for i := range turns {
		n := 0
		for _, at := range turns[i:] {
			if at-turns[i] <= perSecond {
				n++
			}
		}
		most = max(most, n/2)
	}
	return most
}

func TestTheLevelsNeverFlash(t *testing.T) {
	const seconds = 8
	square := func(hertz, at float64) float64 { return math.Mod(math.Floor(2*hertz*at), 2) }
	routes := map[string]func(s *Settings, hertz, at float64){
		"invert": func(s *Settings, hertz, at float64) { s.Knobs[LevelsInvert] = square(hertz, at) },
		"bright": func(s *Settings, hertz, at float64) { s.Knobs[LevelsBright] = 2*square(hertz, at) - 1 },
		"invert and bright": func(s *Settings, hertz, at float64) {
			s.Knobs[LevelsInvert], s.Knobs[LevelsBright] = square(hertz, at), 0.6*square(hertz*1.37, at)-0.3
		},
		"contrast and gamma": func(s *Settings, hertz, at float64) {
			s.Knobs[LevelsContrast], s.Knobs[LevelsGamma] = 2*square(hertz, at), 0.2+4.8*square(hertz*0.77, at)
		},
		"steps": func(s *Settings, hertz, at float64) { s.Knobs[LevelsSteps] = 2 + 30*square(hertz, at) },
		"all six": func(s *Settings, hertz, at float64) {
			for i, k := range levelsKnobs {
				low, high := [6]float64{0, -0.5, 0.3, 0.3, 2, 0}[i], [6]float64{1, 0.5, 1.8, 3, 32, 3}[i]
				s.Knobs[k] = low + (high-low)*square(hertz*(1+0.23*float64(i)), at)
			}
		},
		"a wave": func(s *Settings, hertz, at float64) {
			s.Knobs[LevelsInvert] = 0.5 + 0.5*math.Sin(2*math.Pi*hertz*at)
		},
	}
	for name, route := range routes {
		for _, perSecond := range []int{24, 60, 144} {
			for _, hertz := range []float64{0.5, 2, 2.9, 3.3, 5, 7.5, 12, 15, 29} {
				var calm Calm
				light := map[[3]float64][]float64{}
				for i := range seconds * perSecond {
					at := float64(i) / float64(perSecond)
					s := Rest()
					route(&s, hertz, at)
					s = calm.Next(s, at)
					var step Step
					s.levelsPut(&step)
					for _, color := range [][3]float64{{}, {0.35, 0.35, 0.35}, {0.5, 0.5, 0.5}, {0.66, 0.66, 0.66}, {1, 1, 1}, {0.9, 0.1, 0.1}, {0.1, 0.25, 0.8}, {0.7, 0.6, 0.45}, {0.21, 0.21, 0.21}, {0.82, 0.82, 0.82}, {0.3, 0.7, 0.35}} {
						light[color] = append(light[color], lightOf(&step, color))
					}
				}
				for color, l := range light {
					if n := flashesMost(l, perSecond); n > 3 {
						t.Errorf("%s at %g Hz, %d pictures a second: %v flashes %d times in a second", name, hertz, perSecond, color, n)
					}
				}
				if name == "invert" && hertz <= 2 {
					if l := light[[3]float64{}]; lightSpan(l) < 0.99 {
						t.Errorf("a square of %g Hz swings by %g only", hertz, lightSpan(l))
					}
				}
			}
		}
	}
	// Without it they do.
	var light []float64
	for i := range seconds * 60 {
		light = append(light, square(7.5, float64(i)/60))
	}
	if n := flashesMost(light, 60); n < 7 {
		t.Errorf("a square of 7.5 Hz is counted as %d flashes", n)
	}
}

func lightSpan(l []float64) float64 {
	low, high := l[0], l[0]
	for _, x := range l {
		low, high = min(low, x), max(high, x)
	}
	return high - low
}

// A hand that turns a knob from end to end has it there with its own last move, but for
// the sixth of a second of a jump.
func TestAHandIsNotHeldUp(t *testing.T) {
	var calm Calm
	calm.Next(Rest(), 0)
	s := Rest()
	for i := range 30 { // half a second from end to end
		s.Knobs[LevelsInvert] = float64(i+1) / 30
		if got := calm.Next(s, float64(i+1)/60); got != s {
			t.Fatalf("at %g INVERT is still %g", s.Knobs[LevelsInvert], got.Knobs[LevelsInvert])
		}
	}
	s.Knobs[LevelsInvert], s.Knobs[LevelsSteps] = 0, 5
	calm.Next(s, 2)
	calm.Next(s, 2.01)
	if got := calm.Next(s, 2.2); got != s {
		t.Errorf("a fifth of a second after a jump it is %v", got.Knobs[LevelsInvert:])
	}
}

func TestCalmTakesNothingAtRest(t *testing.T) {
	var calm Calm
	s := Rest()
	calm.Next(s, 0)
	at := 0.0
	if n := testing.AllocsPerRun(100, func() { at += 1. / 60; calm.Next(s, at) }); n > 0 {
		t.Errorf("a picture at rest takes %g allocations", n)
	}
}
