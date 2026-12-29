package videochain

import "math"

// The levels are the first of the effects, so that those after them have the leveled
// picture: a key finds its color in it, and the edges, the feedback and the trail are of
// it. A feedback that came through them would be its own negative at every picture.

// levelsKnobs are those of the levels, in the order of a Step's numbers.
var levelsKnobs = [6]int{LevelsInvert, LevelsBright, LevelsContrast, LevelsGamma, LevelsSteps, LevelsColor}

// levelsRest is where they leave the picture as it is.
var levelsRest = [6]float64{0, 0, 1, 1, StepsOff, 1}

// StepsOff is where LevelsSteps leaves every shade.
const StepsOff = 32

// contrastMost is the gain of the hardest contrast, which leaves black and white.
const contrastMost = 512

// Rest is the settings with nothing done to the picture.
func Rest() (s Settings) {
	for i, k := range levelsKnobs {
		s.Knobs[k] = levelsRest[i]
	}
	return s
}

// Leveled reports whether the levels do anything.
func (s *Settings) Leveled() bool {
	for i, k := range levelsKnobs {
		if s.Knobs[k] != levelsRest[i] {
			return true
		}
	}
	return false
}

// shadeApart is how far apart n shades are, 0 for all of them.
func shadeApart(n float64) float64 {
	if n >= StepsOff {
		return 0
	}
	return 1 / math.Max(n-1, 1)
}

// levelsPut puts the levels in out.
func (s *Settings) levelsPut(out *Step) {
	k := &s.Knobs
	gain := math.Max(k[LevelsContrast], 0)
	if gain > 1 {
		gain = 1 / math.Max(2-gain, 1./contrastMost)
	}
	for i, v := range [...]float64{
		k[LevelsInvert], k[LevelsBright], gain, 1 / math.Max(k[LevelsGamma], 0.01),
		shadeApart(k[LevelsSteps]), math.Max(k[LevelsColor], 0), 1,
	} {
		out[stepLevels+i] = float32(v)
	}
}

// levelsPlaces is how many brightnesses of a color are worked out beforehand.
const levelsPlaces = 1 << 12

// levels is what they make of the brightness of each of a color's three parts.
type levels struct {
	of    [5]float32
	parts []float32
}

// take works them out if a knob has moved.
func (l *levels) take(s *Step) {
	of := [5]float32(s[stepLevels:])
	if l.parts != nil && l.of == of {
		return
	}
	l.of = of
	if l.parts == nil {
		l.parts = make([]float32, levelsPlaces+1)
	}
	for i := range l.parts {
		l.parts[i] = float32(leveledPart(&of, float64(i)/levelsPlaces))
	}
}

// leveledPart is what a Step's numbers of the levels make of a brightness x.
func leveledPart(of *[5]float32, x float64) float64 {
	x = min(max(0.5+float64(of[2])*(x-0.5)+float64(of[1]), 0), 1)
	if of[3] != 1 {
		x = math.Pow(x, float64(of[3]))
	}
	if apart := float64(of[4]); apart > 0 {
		x = min(math.Floor(x/apart+0.5)*apart, 1)
	}
	return x + float64(of[0])*(1-2*x)
}

// color is a color leveled, with color as much of its color as it had.
func (l *levels) color(r, g, b, color float32) (float32, float32, float32) {
	if color != 1 {
		y := lumaR*r + lumaG*g + lumaB*b
		r, g, b = y+color*(r-y), y+color*(g-y), y+color*(b-y)
	}
	part := func(x float32) float32 { return l.parts[int(min(max(x, 0), 1)*levelsPlaces+0.5)] }
	return part(r), part(g), part(b)
}
