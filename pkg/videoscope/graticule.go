package videoscope

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/scope"
)

// The lines and letters on the two screens, as numbers, for every rack and the front
// plate to draw the same. A screen goes from -1 to 1 across and up.

// Mark is a letter or a number on a screen, its middle at X, Y.
type Mark struct {
	X, Y float32
	Text string
}

// Graticule is what is printed on a screen.
type Graticule struct {
	Lines []scope.Line
	Marks []Mark
}

// WaveformY is how far up the waveform's screen a level is, 0 for black and 1 for
// white.
func WaveformY(level float64) float64 {
	return 1 - 2*(levelTop-255*level)/(levelsRow*WaveformHigh)
}

// VectorAt is where the vectorscope has a color, at a gain of 1.
func (m *Matrix) VectorAt(r, g, b float64) (x, y float64) {
	_, u, v := m.YUV(r, g, b)
	return u / vectorReach, v / vectorReach
}

func line(x0, y0, x1, y1 float64, w scope.Weight) scope.Line {
	return scope.Line{X0: float32(x0), Y0: float32(y0), X1: float32(x1), Y1: float32(y1), W: w}
}

// waveformMarks is where the numbers lie, on the left of the picture itself.
const waveformMarks = -0.93

// GraticuleWaveform is the waveform's: a line for each 10%, black and white heavier,
// a short one for each 5% between, and with parade the two between the three parts.
func GraticuleWaveform(parade bool) Graticule {
	var g Graticule
	for percent := 0; percent <= 100; percent += 5 {
		y := WaveformY(float64(percent) / 100)
		switch {
		case percent%100 == 0:
			g.Lines = append(g.Lines, line(-1, y, 1, y, scope.WeightAxis))
		case percent%10 == 0:
			g.Lines = append(g.Lines, line(-1, y, 1, y, scope.WeightDiv))
		default:
			g.Lines = append(g.Lines, line(-1, y, -0.97, y, scope.WeightTick), line(0.97, y, 1, y, scope.WeightTick))
		}
		if percent%50 == 0 {
			g.Marks = append(g.Marks, Mark{waveformMarks, float32(y + 0.055), map[int]string{0: "0", 50: "50", 100: "100"}[percent]})
		}
	}
	if parade {
		for i := 1.; i < 3; i++ {
			x := 2*i*paradeWide/WaveformWide - 1
			g.Lines = append(g.Lines, line(x, -1, x, 1, scope.WeightDiv))
		}
	}
	return g
}

// targets are the six colors of the bars that are not gray, as the vectorscope's
// letters have them.
var targets = [6]struct {
	name  string
	color [3]float64
}{{"R", [3]float64{1, 0, 0}}, {"MG", [3]float64{1, 0, 1}}, {"B", [3]float64{0, 0, 1}}, {"CY", [3]float64{0, 1, 1}}, {"G", [3]float64{0, 1, 0}}, {"YL", [3]float64{1, 1, 0}}}

// How far a target's box reaches round it, in degrees and as a part of its distance
// from the middle.
const (
	targetDegrees = 3.5
	targetPart    = 0.06
)

const vectorRim = 0.97

// GraticuleVector is the vectorscope's for m: ticks each 10 degrees, a box for each bar at
// 75% and a cross at 100%, and the I and Q axes. The hue of skin is close by I.
func GraticuleVector(m *Matrix) Graticule {
	var g Graticule
	polar := func(r, a float64) (x, y float64) { return r * math.Cos(a), r * math.Sin(a) }
	from := func(r0, a0, r1, a1 float64, w scope.Weight) {
		x0, y0 := polar(r0, a0)
		x1, y1 := polar(r1, a1)
		g.Lines = append(g.Lines, line(x0, y0, x1, y1, w))
	}
	const degree = math.Pi / 180
	for d := 0; d < 360; d += 5 {
		a := float64(d) * degree
		from(vectorRim, a, vectorRim, a+5*degree, scope.WeightDiv)
		if d%10 == 0 {
			long := 0.03
			if d%30 == 0 {
				long = 0.06
			}
			from(vectorRim-long, a, vectorRim, a, scope.WeightTick)
		}
	}
	g.Lines = append(g.Lines, line(-vectorRim, 0, vectorRim, 0, scope.WeightDiv), line(0, -vectorRim, 0, vectorRim, scope.WeightDiv))
	for _, t := range targets {
		x, y := m.VectorAt(t.color[0], t.color[1], t.color[2])
		r, a := math.Hypot(x, y), math.Atan2(y, x)
		const wide = targetDegrees * degree
		r0, r1 := 0.75*r*(1-targetPart), 0.75*r*(1+targetPart)
		from(r0, a-wide, r0, a+wide, scope.WeightAxis)
		from(r1, a-wide, r1, a+wide, scope.WeightAxis)
		from(r0, a-wide, r1, a-wide, scope.WeightAxis)
		from(r0, a+wide, r1, a+wide, scope.WeightAxis)
		from(r-0.03, a, r+0.03, a, scope.WeightTick)
		from(r, a-0.03/r, r, a+0.03/r, scope.WeightTick)
		// The letters lie beside the box, off the way from the middle to it.
		mx, my := polar(0.75*r, a+0.13/(0.75*r))
		g.Marks = append(g.Marks, Mark{float32(mx), float32(my), t.name})
	}
	i, q := m.AxisI(), m.AxisQ()
	from(0.12, i, vectorRim, i, scope.WeightAxis) // the skin's, and I's
	from(0.12, i+math.Pi, vectorRim, i+math.Pi, scope.WeightTick)
	from(0.12, q, vectorRim, q, scope.WeightTick)
	from(0.12, q+math.Pi, vectorRim, q+math.Pi, scope.WeightTick)
	for _, e := range []struct {
		at   float64
		name string
	}{{i, "I"}, {i + math.Pi, "-I"}, {q, "Q"}, {q + math.Pi, "-Q"}} {
		mx, my := polar(0.86, e.at-0.09)
		g.Marks = append(g.Marks, Mark{float32(mx), float32(my), e.name})
	}
	return g
}
