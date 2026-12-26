package attractor

import (
	"math"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/basin"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// The Basins of Attraction (pkg/basin): a map of where a system ends up from
// each place it can start, and one start picked on it.

var modelBasins = mathModel("basins", "Basins of Attraction", soundFigureOf(newBasinMap), modelColors(3, 8), ModelOpening{Pose: [3]float64{35, 25, 0}, Flat: "basins-dim"},
	modelDial("basins-system", "system", 0, basinNames, []string{"magn", "newt", "duff", "henon", "leip", "lorz"}),
	modelKnob("basins-x", "x", -0.62, -1, 1, 0.002),
	modelKnob("basins-y", "y", 0.55, -1, 1, 0.002),
	modelKnob("basins-a", "a", 0, -1, 1, 0.005),
	modelKnob("basins-b", "b", 0, -1, 1, 0.005),
	modelKnob("basins-slice", "slice", 0, -1, 1, 0.005),
	modelKnob("basins-midx", "mid x", 0, -1, 1, 0.001),
	modelKnob("basins-midy", "mid y", 0, -1, 1, 0.001),
	modelKnob("basins-zoom", "zoom", 0, basin.ZoomMin, basin.ZoomMax, 0.05),
	modelKnob("basins-shade", "shade", 0.7, 0, 1, 0.05),
	modelDial("basins-dim", "dim", 0, flatOrSolid, nil),
	modelDial("basins-hear", "hear", 0, []string{"way", "end"}, nil),
	unswept(modelDial("basins-hand", "hand", 0, []string{"pick", "turn"}, nil)),
).reads("a", "b", "ends")

// basinNames are the systems of the Basins of Attraction.
var basinNames = []string{"magnets", "Newton's method", "Duffing", "Hénon", "Newton-Leipnik", "Lorenz"}

// basinMap is the Basins of Attraction at a panel's knobs.
type basinMap struct {
	*basin.Explorer
	*beamOnly
	hand *basinHand
}

// basinHand is a hand on the map, and the point it has picked.
type basinHand struct {
	turns bool // the map is not picked on, but turned
	held  bool
	x, y  float64
}

func newBasinMap() basinMap {
	m := basinMap{basin.NewExplorer(), &beamOnly{}, &basinHand{}}
	m.Prepare = basinPrepare
	return m
}

// Unhurried has every picture drawn whole, however long that takes.
func (m basinMap) Unhurried() { m.Budget = math.MaxInt64 }

// FigureUnhurried has f, where it draws some of its picture later, take the time
// to draw all of it: a renderer shows no frame twice.
func FigureUnhurried(f SoundFigure) {
	if u, ok := f.(interface{ Unhurried() }); ok {
		u.Unhurried()
	}
}

func (m basinMap) Set(id string, v float32) bool {
	x := knobSteps(v)
	switch id {
	case "basins-system":
		m.View.System = knobInt(float64(v))
	case "basins-x":
		m.X = x
	case "basins-y":
		m.Y = x
	case "basins-a":
		m.View.A = x
	case "basins-b":
		m.View.B = x
	case "basins-slice":
		m.View.Slice = x
	case "basins-midx":
		m.View.MidX = x
	case "basins-midy":
		m.View.MidY = x
	case "basins-zoom":
		m.View.Zoom = x
	case "basins-shade":
		m.Shade = x
	case "basins-dim":
		m.Solid = v > 0.5
	case "basins-hear":
		m.Last = v > 0.5
	case "basins-hand":
		m.hand.turns = v > 0.5
	default:
		return false
	}
	return true
}

func (m basinMap) Hear(signals [4][]float32, rate int) {
	m.Explorer.Hear(FoldChan(0, signals[0], signals[1]), rate)
}

func (m basinMap) FigureNext(dt float64) Figure {
	f := m.figureNext(m, dt)
	f.Surface = m.Surface()
	return f
}

// UnderBeam is the map, which lies under the path.
func (m basinMap) UnderBeam() *rasterview.Surface { return m.Surface() }

// BackedBeam is a BeamFigure that has a surface under its path.
type BackedBeam interface {
	// UnderBeam is the surface now, good until the next.
	UnderBeam() *rasterview.Surface
}

// Touch picks the point under the hand. Off the map a press turns the view, and
// a hand drawn over the edge stays on it.
func (m basinMap) Touch(see Seen, x, y float64, kind string) bool {
	h := m.hand
	if kind == "up" || h.turns {
		held := h.held
		h.held = false
		return held
	}
	if kind == "move" && !h.held {
		return false
	}
	px, py, found := m.Under(see, x, y)
	if !found || !h.held && max(px, -px, py, -py) > 1 {
		return h.held
	}
	h.held = true
	h.x, h.y = min(max(px, -1), 1), min(max(py, -1), 1)
	return true
}

// KnobsTouched are the point's knobs.
func (m basinMap) KnobsTouched() []KnobTouched {
	if !m.hand.held {
		return nil
	}
	return []KnobTouched{{"basins-x", m.hand.x}, {"basins-y", m.hand.y}}
}

// ReadoutTexts are the constants and how many ends are known, with a + where more
// than one point in a hundred has not settled in any.
func (m basinMap) ReadoutTexts() []string {
	system := basin.SystemOf(m.View)
	ends, open := m.Chart().Count()
	text := strconv.Itoa(ends)
	if open > 0.01 {
		text += "+"
	}
	return []string{basinConstantText(system.A, m.View.A), basinConstantText(system.B, m.View.B), text}
}

func basinConstantText(c basin.Constant, knob float64) string {
	if c.Whole {
		return strconv.FormatFloat(c.At(knob), 'f', 0, 64)
	}
	return strconv.FormatFloat(c.At(knob), 'f', 3, 64)
}
