package attractor

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/solidfractal"
)

// The fractals that are solids (pkg/solidfractal), each with a place picked on it.

var modelMandelbulb = mathModel("mandelbulb", "Mandelbulb", soundFigureOf(newMandelbulb), modelColors(3, 10), ModelOpening{Pose: [3]float64{28, 26, 0}},
	solidKnobs("mandelbulb-", []ModelKnob{modelKnob("mandelbulb-power", "power", 8, -12, 12, 0.01)}, 10, [3]float32{0.296, 0.67, 0.362})...,
).reads("out")

var modelMandelbox = mathModel("mandelbox", "Mandelbox", soundFigureOf(newMandelbox), modelColors(3, 8), ModelOpening{Pose: [3]float64{24, 32, 0}},
	solidKnobs("mandelbox-", []ModelKnob{
		modelKnob("mandelbox-scale", "scale", 2, -3, 3, 0.01),
		modelKnob("mandelbox-inner", "inner", 0.5, 0.1, 1, 0.005),
		modelKnob("mandelbox-fold", "fold", 1, 0.5, 1.5, 0.005),
	}, 12, [3]float32{0.322, 0.046, 0.57})...,
).reads("out")

var modelQuaternionJulia = mathModel("quatjulia", "Quaternion Julia", soundFigureOf(newQuaternionJulia), modelColors(3, 8), ModelOpening{Pose: [3]float64{24, 32, 0}},
	solidKnobs("quatjulia-", []ModelKnob{
		modelDial("quatjulia-form", "form", 0, solidfractal.JuliaNames, solidfractal.JuliaNames),
		modelKnob("quatjulia-r", "r", 0, -1, 1, 0.001),
		modelKnob("quatjulia-i", "i", 0, -1, 1, 0.001),
		modelKnob("quatjulia-j", "j", 0, -1, 1, 0.001),
		modelKnob("quatjulia-k", "k", 0, -1, 1, 0.001),
		modelKnob("quatjulia-slice", "slice", 0, -1, 1, 0.005),
	}, 12, [3]float32{0.01, -0.04, 0.142})...,
).reads("out")

// solidKnobs are those of any of the solids, its own first.
func solidKnobs(own string, first []ModelKnob, detail float32, at [3]float32) []ModelKnob {
	return slices.Concat(first, []ModelKnob{
		modelKnob(own+"detail", "detail", detail, 1, solidfractal.DetailMost, 1),
		modelKnob(own+"cut", "cut", 1, -1, 1, 0.005),
		modelKnob(own+"x", "x", at[0], -1, 1, 0.002),
		modelKnob(own+"y", "y", at[1], -1, 1, 0.002),
		modelKnob(own+"z", "z", at[2], -1, 1, 0.002),
		unswept(modelDial(own+"hand", "hand", 0, []string{"pick", "turn"}, nil)),
	})
}

// solidFractal is one of them at a panel's knobs.
type solidFractal struct {
	*solidfractal.Solid
	*beamOnly
	hand *solidHand
	id   string // what its knobs' ids begin with
}

// solidHand is a hand on the solid, and what the knobs alone say of it.
type solidHand struct {
	turns bool // the solid is not picked on, but turned
	held  bool
	at    beampath.Point
	form  int        // of the Julia sets
	from  [4]float64 // how far the constant is from the form's
}

func newSolidFractal(key string, s solidfractal.Shape) solidFractal {
	f := solidFractal{solidfractal.NewSolid(s), &beamOnly{}, &solidHand{}, key + "-"}
	f.Prepare = solidPrepare
	return f
}

func newMandelbulb() solidFractal {
	return newSolidFractal("mandelbulb", solidfractal.Shape{Kind: solidfractal.Mandelbulb, Power: 8})
}

func newMandelbox() solidFractal {
	return newSolidFractal("mandelbox", solidfractal.Shape{Kind: solidfractal.Mandelbox, Scale: 2, Inner: 0.5, Fold: 1})
}

func newQuaternionJulia() solidFractal {
	return newSolidFractal("quatjulia", solidfractal.Shape{Kind: solidfractal.QuaternionJulia, C: solidfractal.JuliaConstants[0]})
}

// Settle has every picture drawn whole, however long that takes.
func (f solidFractal) Settle() { f.Budget = math.MaxInt64 }

// FrameAcross has whole pictures be no finer than a frame that size shows.
func (f solidFractal) FrameAcross(pixels int) { f.Frame = pixels }

func (f solidFractal) Set(id string, v float32) bool {
	x := knobSteps(v)
	name, own := strings.CutPrefix(id, f.id)
	if !own {
		return false
	}
	switch name {
	case "power":
		f.Shape.Power = x
	case "scale":
		f.Shape.Scale = x
	case "inner":
		f.Shape.Inner = x
	case "fold":
		f.Shape.Fold = x
	case "form":
		f.hand.form = min(max(knobInt(float64(v)), 0), len(solidfractal.JuliaConstants)-1)
	case "r", "i", "j", "k":
		f.hand.from[strings.Index("rijk", name)] = x
	case "slice":
		f.Shape.Slice = x
	case "detail":
		f.Shape.Detail = knobInt(float64(v))
	case "cut":
		f.Shape.Cut = x
	case "x", "y", "z":
		f.Point[name[0]-'x'] = x
	case "hand":
		f.hand.turns = v > 0.5
	default:
		return false
	}
	if f.Shape.Kind == solidfractal.QuaternionJulia {
		for i, c := range solidfractal.JuliaConstants[f.hand.form] {
			f.Shape.C[i] = c + f.hand.from[i]
		}
	}
	return true
}

func (f solidFractal) Hear(signals [4][]float32, rate int) {
	f.Solid.Hear(FoldChan(0, signals[0], signals[1]), rate)
}

// SeenFrom is the side the solid is seen from.
func (f solidFractal) SeenFrom(v beampath.View) {
	toward, far := v.Toward, 0.0
	e := v.Eye
	// A picture flat as a sheet, seen edgeways, has no such place.
	if long := math.Sqrt(e[0]*e[0] + e[1]*e[1] + e[2]*e[2]); long > 0 && long < 1e6 {
		toward, far = e, long/solidfractal.Extent
	}
	f.Look(solidfractal.ViewOf(v.Across, toward, far))
}

func (f solidFractal) FigureNext(dt float64) Figure {
	g := f.figureNext(f, dt)
	g.Surface = f.Surface()
	return g
}

// UnderBeam is the solid, which lies under the path.
func (f solidFractal) UnderBeam() *rasterview.Surface { return f.Surface() }

// Touch picks the place under the hand. Beside the solid a press turns the view,
// and a hand drawn off it stays where it was on it.
func (f solidFractal) Touch(see Seen, x, y float64, kind string) bool {
	h := f.hand
	if kind == "up" || h.turns {
		held := h.held
		h.held = false
		return held
	}
	if kind == "move" && !h.held {
		return false
	}
	at, found := f.Under(see, x, y)
	if found {
		h.held, h.at = true, at
	}
	return h.held
}

// KnobsTouched are the place's knobs.
func (f solidFractal) KnobsTouched() []KnobTouched {
	if !f.hand.held {
		return nil
	}
	at := f.hand.at
	return []KnobTouched{{f.id + "x", at[0]}, {f.id + "y", at[1]}, {f.id + "z", at[2]}}
}

// ReadoutTexts is after how many steps the number of the place is gone.
func (f solidFractal) ReadoutTexts() []string {
	if gone := f.Gone(); gone > 0 {
		return []string{strconv.Itoa(gone)}
	}
	return []string{"-"}
}
