package attractor

import "github.com/0magnet/chaosrack/pkg/fractalfigure"

// The fractals made of lines (pkg/fractalfigure), of the Math models. They are
// drawn and heard as those are (mathfigures.go).

var modelFractalCurve = mathModel("fractalcurve", "Fractal Curve", soundFigureOf(newFractalCurve), modelColors(3, 8), ModelOpening{Still: true},
	modelDial("fractalcurve-type", "type", 1, curveNames(func(k fractalfigure.CurveKind) string { return k.Name }), curveNames(func(k fractalfigure.CurveKind) string { return k.Ring })),
	modelKnob("fractalcurve-order", "order", 5, 0, fractalfigure.OrderMax, 1),
	modelKnob("fractalcurve-bend", "bend", 1, 0, 1, 0.005),
)

var modelRoughWave = mathModel("roughwave", "Rough Wave", soundFigureOf(newRoughWave), modelColors(3, 8), ModelOpening{Still: true},
	modelDial("roughwave-type", "type", 0, fractalfigure.WaveKinds, fractalfigure.WaveRing),
	modelKnob("roughwave-rough", "rough", 0.7, 0, 0.95, 0.005),
	modelKnob("roughwave-times", "times", 3, fractalfigure.TimesMin, fractalfigure.TimesMax, 1),
	modelKnob("roughwave-terms", "terms", fractalfigure.TermsMax, 1, fractalfigure.TermsMax, 1),
)

var modelFractalTree = mathModel("fractaltree", "Fractal Tree", soundFigureOf(newFractalTree), modelColors(3, 8), ModelOpening{Still: true},
	modelDial("fractaltree-type", "type", 0, fractalfigure.TreeKinds, fractalfigure.TreeRing),
	modelKnob("fractaltree-angle", "angle", 45, 0, 180, 0.5),
	modelKnob("fractaltree-ratio", "ratio", 0.7, 0.3, 0.8, 0.005),
	modelKnob("fractaltree-order", "order", 9, 1, fractalfigure.LevelsMax, 1),
)

var modelCirclePacking = mathModel("circlepacking", "Circle Packing", soundFigureOf(newCirclePacking), modelColors(3, 8), ModelOpening{Still: true},
	modelDial("circlepacking-type", "type", 0, fractalfigure.PackingKinds, fractalfigure.PackingRing),
	modelKnob("circlepacking-size", "size", 0.5, 0.1, 0.9, 0.005),
	modelKnob("circlepacking-count", "count", 200, fractalfigure.CirclesMin, fractalfigure.CirclesMax, 1),
)

func curveNames(name func(fractalfigure.CurveKind) string) (out []string) {
	for _, k := range fractalfigure.CurveKinds {
		out = append(out, name(k))
	}
	return out
}

// lineFractal is one of pkg/fractalfigure's at a panel's knobs.
type lineFractal struct {
	*fractalfigure.Drawing
	*beamOnly
	set func(id string, v float32) bool
}

func (f lineFractal) Set(id string, v float32) bool { return f.set(id, v) }

func (f lineFractal) Hear(signals [4][]float32, rate int) {
	f.Drawing.Hear(FoldChan(0, signals[0], signals[1]), rate)
}

func (f lineFractal) FigureNext(dt float64) Figure { return f.figureNext(f, dt) }

func newFractalCurve() lineFractal {
	c := fractalfigure.NewCurve()
	return lineFractal{&c.Drawing, &beamOnly{}, func(id string, v float32) bool {
		switch id {
		case "fractalcurve-type":
			c.Kind = knobInt(float64(v))
		case "fractalcurve-order":
			c.Order = knobInt(float64(v))
		case "fractalcurve-bend":
			c.Bend = knobSteps(v)
		default:
			return false
		}
		return true
	}}
}

func newRoughWave() lineFractal {
	w := fractalfigure.NewWave()
	return lineFractal{&w.Drawing, &beamOnly{}, func(id string, v float32) bool {
		switch id {
		case "roughwave-type":
			w.Kind = knobInt(float64(v))
		case "roughwave-rough":
			w.Rough = knobSteps(v)
		case "roughwave-times":
			w.Times = knobInt(float64(v))
		case "roughwave-terms":
			w.Terms = knobInt(float64(v))
		default:
			return false
		}
		return true
	}}
}

func newFractalTree() lineFractal {
	t := fractalfigure.NewTree()
	return lineFractal{&t.Drawing, &beamOnly{}, func(id string, v float32) bool {
		switch id {
		case "fractaltree-type":
			t.Kind = knobInt(float64(v))
		case "fractaltree-angle":
			t.Angle = knobSteps(v)
		case "fractaltree-ratio":
			t.Ratio = knobSteps(v)
		case "fractaltree-order":
			t.Levels = knobInt(float64(v))
		default:
			return false
		}
		return true
	}}
}

func newCirclePacking() lineFractal {
	p := fractalfigure.NewPacking()
	return lineFractal{&p.Drawing, &beamOnly{}, func(id string, v float32) bool {
		switch id {
		case "circlepacking-type":
			p.Kind = knobInt(float64(v))
		case "circlepacking-size":
			p.Size = knobSteps(v)
		case "circlepacking-count":
			p.Count = knobInt(float64(v))
		default:
			return false
		}
		return true
	}}
}
