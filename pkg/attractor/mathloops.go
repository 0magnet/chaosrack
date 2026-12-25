package attractor

import (
	"strconv"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/hilbert"
	"github.com/0magnet/chaosrack/pkg/hopf"
	"github.com/0magnet/chaosrack/pkg/mandelbrot"
)

// The last of the Math models (mathfigures.go), beams' paths too.

var modelMandelbrotLoop = mathModel("mandelbrot", "Mandelbrot Loop", soundFigureOf(newMandelbrotOrbit), modelColors(3, 8), ModelOpening{Pose: [3]float64{20, 25, 0}, Links: true, Flat: "mandelbrot-dim"},
	modelKnob("mandelbrot-x", "x", -0.17, mandelbrot.XMin, mandelbrot.XMax, 0.005),
	modelKnob("mandelbrot-y", "y", 0.69, -mandelbrot.YMax, mandelbrot.YMax, 0.005),
	modelKnob("mandelbrot-bulb", "bulb", 0, 0, mandelbrot.BulbMax, 1),
	modelKnob("mandelbrot-edge", "edge", 0.5, 0, 1, 0.01),
	modelKnob("mandelbrot-round", "round", 90, 0, 360, 1),
	modelKnob("mandelbrot-steps", "steps", 60, 1, mandelbrot.StepsMax, 1),
	modelDial("mandelbrot-dim", "dim", 0, flatOrSolid, nil),
).reads("loop", "out")

var modelHopfRings = mathModel("hopf", "Hopf Rings", soundFigureOf(newHopfRings), modelColors(3, 8), ModelOpening{Pose: [3]float64{30, 25, 0}, Links: true},
	modelKnob("hopf-rings", "rings", 24, 1, hopf.CountMax, 1),
	modelKnob("hopf-torus", "torus", 0, -hopf.LatitudeMax, hopf.LatitudeMax, 1),
	modelKnob("hopf-tori", "tori", 1, 1, hopf.ToriMax, 1),
	modelKnob("hopf-turn", "4-D", 0, 0, 360, 1),
	modelKnob("hopf-ring", "ring", 1, 0, hopf.CountMax*hopf.ToriMax, 1),
).reads("links")

var modelHilbertCurve = mathModel("hilbert", "Hilbert Curve", soundFigureOf(newHilbertCurve), modelColors(3, 8), ModelOpening{Pose: [3]float64{20, 25, 0}, Links: true, Flat: "hilbert-dim"},
	modelKnob("hilbert-order", "order", 5, 1, hilbert.OrderMaxSquare, 1),
	modelKnob("hilbert-bend", "bend", 1, 0, 1, 0.01),
	modelDial("hilbert-dim", "dim", 0, flatOrSolid, nil),
	modelDial("hilbert-show", "show", 0, []string{"sound", "notes"}, nil),
	modelDial("hilbert-names", "name", 0, []string{"off", "on"}, nil),
).reads("cells", "long")

// mandelbrotOrbit is the Mandelbrot Loop (pkg/mandelbrot) at a panel's knobs.
type mandelbrotOrbit struct {
	*mandelbrot.Orbit
	*beamOnly
}

func newMandelbrotOrbit() mandelbrotOrbit {
	return mandelbrotOrbit{mandelbrot.NewOrbit(), &beamOnly{}}
}

func (o mandelbrotOrbit) Set(id string, v float32) bool {
	switch id {
	case "mandelbrot-x":
		o.X = knobSteps(v)
	case "mandelbrot-y":
		o.Y = knobSteps(v)
	case "mandelbrot-bulb":
		o.Bulb = knobInt(float64(v))
	case "mandelbrot-edge":
		o.Edge = knobSteps(v)
	case "mandelbrot-round":
		o.Round = knobSteps(v)
	case "mandelbrot-steps":
		o.Steps = knobInt(float64(v))
	case "mandelbrot-dim":
		o.Solid = v > 0.5
	default:
		return false
	}
	return true
}

func (o mandelbrotOrbit) Hear(signals [4][]float32, rate int) {
	o.Orbit.Hear(FoldChan(0, signals[0], signals[1]), rate)
}

func (o mandelbrotOrbit) FigureNext(dt float64) Figure { return o.figureNext(o, dt) }

// ReadoutTexts are how many places the loop has, and the step the point
// runs away on.
func (o mandelbrotOrbit) ReadoutTexts() []string {
	out := []string{FigureReadoutBlank, FigureReadoutBlank}
	loop, away := o.Counts()
	if loop > 0 {
		out[0] = strconv.Itoa(loop)
	}
	if away > 0 {
		out[1] = strconv.Itoa(away)
	}
	return out
}

// hopfRings is the Hopf Rings (pkg/hopf) at a panel's knobs.
type hopfRings struct {
	*hopf.Rings
	*beamOnly
}

func newHopfRings() hopfRings { return hopfRings{hopf.NewRings(), &beamOnly{}} }

func (r hopfRings) Set(id string, v float32) bool {
	switch id {
	case "hopf-rings":
		r.Count = knobInt(float64(v))
	case "hopf-torus":
		r.Latitude = knobSteps(v)
	case "hopf-tori":
		r.Tori = knobInt(float64(v))
	case "hopf-turn":
		r.Turn = knobSteps(v)
	case "hopf-ring":
		r.Picked = knobInt(float64(v))
	default:
		return false
	}
	return true
}

func (r hopfRings) Hear(signals [4][]float32, rate int) {
	r.Rings.Hear(FoldChan(0, signals[0], signals[1]), rate)
}

func (r hopfRings) FigureNext(dt float64) Figure { return r.figureNext(r, dt) }

// hilbertCurve is the Hilbert Curve (pkg/hilbert) at a panel's knobs.
type hilbertCurve struct {
	*hilbert.Curve
	*beamOnly
}

func newHilbertCurve() hilbertCurve { return hilbertCurve{hilbert.NewCurve(), &beamOnly{}} }

func (c hilbertCurve) Set(id string, v float32) bool {
	switch id {
	case "hilbert-order":
		c.Order = knobInt(float64(v))
	case "hilbert-bend":
		c.Bend = knobSteps(v)
	case "hilbert-dim":
		c.Cube = v > 0.5
	case "hilbert-show":
		c.Whole = v < 0.5
	case "hilbert-names":
		c.Names = v > 0.5
	default:
		return false
	}
	return true
}

func (c hilbertCurve) Hear(signals [4][]float32, rate int) {
	c.Curve.Hear(FoldChan(0, signals[0], signals[1]), rate)
}

func (c hilbertCurve) FigureNext(dt float64) Figure { return c.figureNext(c, dt) }

// SeenFrom is the side it is seen from, for its names.
func (c hilbertCurve) SeenFrom(v beampath.View) { c.View = v }
