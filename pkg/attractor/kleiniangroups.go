package attractor

import (
	"strconv"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/kleinian"
)

// The limit sets of groups of two maps (pkg/kleinian).
var modelKleinianGroups = mathModel("kleinian", "Kleinian Groups", soundFigureOf(newKleinianGroups), modelColors(3, 8), ModelOpening{Pose: [3]float64{20, 25, 0}, Links: true, Flat: "kleinian-dim"},
	kleinianGroupDial(),
	modelKnob("kleinian-ar", "a re", 0, -0.5, 0.5, 0.001),
	modelKnob("kleinian-ai", "a im", 0, -0.5, 0.5, 0.001),
	modelKnob("kleinian-br", "b re", 0, -0.5, 0.5, 0.001),
	modelKnob("kleinian-bi", "b im", 0, -0.5, 0.5, 0.001),
	modelKnob("kleinian-cr", "ab re", 0, -0.5, 0.5, 0.001),
	modelKnob("kleinian-ci", "ab im", 0, -0.5, 0.5, 0.001),
	modelKnob("kleinian-detail", "detail", kleinian.FineMax, 1, kleinian.FineMax, 1),
	modelDial("kleinian-color", "color", 0, []string{"word", "letter", "depth"}, []string{"word", "abAB", "deep"}),
	modelDial("kleinian-dim", "dim", 0, flatOrSolid, nil),
).reads("letters", "dimension")

func kleinianGroupDial() ModelKnob {
	names, ring := kleinian.GroupNames()
	return modelDial("kleinian-group", "group", 1, names, ring)
}

// kleinianGroups are the limit sets at a panel's knobs.
type kleinianGroups struct {
	*kleinian.LimitSet
	*beamOnly
}

func newKleinianGroups() kleinianGroups { return kleinianGroups{kleinian.NewLimitSet(), &beamOnly{}} }

func (g kleinianGroups) Set(id string, v float32) bool {
	x := knobSteps(v)
	switch id {
	case "kleinian-group":
		g.Group = knobInt(float64(v))
	case "kleinian-ar":
		g.Off.A = complex(x, imag(g.Off.A))
	case "kleinian-ai":
		g.Off.A = complex(real(g.Off.A), x)
	case "kleinian-br":
		g.Off.B = complex(x, imag(g.Off.B))
	case "kleinian-bi":
		g.Off.B = complex(real(g.Off.B), x)
	case "kleinian-cr":
		g.Off.AB = complex(x, imag(g.Off.AB))
	case "kleinian-ci":
		g.Off.AB = complex(real(g.Off.AB), x)
	case "kleinian-detail":
		g.Fine = knobInt(float64(v))
	case "kleinian-color":
		g.Color = knobInt(float64(v))
	case "kleinian-dim":
		g.Sphere = v > 0.5
	default:
		return false
	}
	return true
}

func (g kleinianGroups) Hear(signals [4][]float32, rate int) {
	g.LimitSet.Hear(FoldChan(0, signals[0], signals[1]), rate)
}

func (g kleinianGroups) FigureNext(dt float64) Figure { return g.figureNext(g, dt) }

// SeenFrom is the side it is seen from, for the far side of the sphere to be dim.
func (g kleinianGroups) SeenFrom(v beampath.View) { g.View = v }

// ReadoutTexts are how many letters the longest word has, and the line's dimension.
func (g kleinianGroups) ReadoutTexts() []string {
	return []string{strconv.Itoa(g.Deep()), dimensionText(g.Dimension())}
}

// dimensionText is a fractal's dimension, or a dash where it is not known.
func dimensionText(d float64) string {
	if d == 0 {
		return FigureReadoutBlank
	}
	return strconv.FormatFloat(d, 'f', 2, 64)
}
