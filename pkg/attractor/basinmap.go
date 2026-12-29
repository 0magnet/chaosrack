package attractor

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/basin"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// The Basins of Attraction (pkg/basin): a map of where a system ends up from
// each place it can start, and one start picked on it.

var modelBasins = mathModel("basins", "Basins of Attraction", soundFigureOf(newBasinMap), modelColors(3, 8), ModelOpening{Pose: [3]float64{35, 25, 0}, Flat: "basins-dim"},
	basinKnobs(modelBasinsOwn, modelDial("basins-system", "system", 0, basinNames, []string{"magn", "newt", "duff", "henon", "leip", "lorz", "hall", "cheb"}), -0.62, 0.55, "slice")...,
).reads("a", "b", "n")

// The Escape Map is the same map of rules for one complex number (pkg/basin's
// escape.go), whose points settle in nothing.
var modelEscape = mathModel("escape", "Escape Map", soundFigureOf(newEscapeMap), modelColors(3, 8), ModelOpening{Pose: [3]float64{35, 25, 0}, Flat: "escape-dim"},
	basinKnobs("escape-", modelDial("escape-type", "type", 0, escapeNames, []string{"mand", "cube", "ship", "celt", "tric", "spid", "magn", "lamb", "sine", "ring", "glyn", "phnx", "buff", "mag2", "nova", "coll", "drop", "rlet", "twin", "root"}), 0.38, 0.4, "julia")...,
).reads("a", "b")

// The Lyapunov Map is one of numbers (pkg/basin's exponent.go).
var modelLyapunovMap = mathModel("lyapunovmap", "Lyapunov Map", soundFigureOf(newLyapunovMap), modelColors(3, 8), ModelOpening{Pose: [3]float64{35, 25, 0}, Flat: "lyapunovmap-dim"},
	mapKnobs("lyapunovmap-", modelDial("lyapunovmap-word", "word", 5, lyapunovWords, nil), 0.2, 0.4,
		[]ModelKnob{modelKnob("lyapunovmap-x0", "x0", 0.5, 0.01, 0.99, 0.01)}, basin.ZoomMax)...,
).reads("a", "b", "exp")

// The Buddhabrot is a sum over all the ways of one (pkg/basin's density.go).
var modelBuddhabrot = mathModel("buddhabrot", "Buddhabrot", soundFigureOf(newBuddhabrot), modelColors(3, 10), ModelOpening{Pose: [3]float64{35, 25, 0}, Flat: "buddhabrot-dim"},
	mapKnobs("buddhabrot-", modelDial("buddhabrot-type", "type", 0, buddhabrotNames, []string{"budd", "anti", "nebu", "ship"}), 0.504, -0.224,
		[]ModelKnob{modelDial("buddhabrot-limit", "limit", 5, buddhabrotLimits, nil)}, buddhabrotZoomMax)...,
).reads("re", "im", "out")

// buddhabrotZoomMax is as far in as its sum still fills.
const buddhabrotZoomMax = 5

// modelBasinsOwn begins the ids of the Basins of Attraction.
const modelBasinsOwn = "basins-"

// basinKnobs are the knobs of either, with ids that begin with own: which, the
// point as it opens at x and y, and what its slice is called.
func basinKnobs(own string, which ModelKnob, x, y float32, slice string) []ModelKnob {
	knobs := mapKnobs(own, which, x, y, []ModelKnob{
		modelKnob(own+"a", "a", 0, -1, 1, 0.005),
		modelKnob(own+"b", "b", 0, -1, 1, 0.005),
		modelKnob(own+"slice", slice, 0, -1, 1, 0.005),
	}, basin.ZoomMax)
	if own == modelBasinsOwn {
		knobs = slices.Insert(knobs, len(knobs)-1, modelDial(own+"hear", "hear", 0, []string{"way", "end"}, nil))
	}
	return knobs
}

// mapKnobs are those of any of the maps, with its own in between.
func mapKnobs(own string, which ModelKnob, x, y float32, between []ModelKnob, zoomMax float32) []ModelKnob {
	return slices.Concat([]ModelKnob{
		which,
		modelKnob(own+"x", "x", x, -1, 1, 0.002),
		modelKnob(own+"y", "y", y, -1, 1, 0.002),
	}, between, []ModelKnob{
		modelKnob(own+"midx", "mid x", 0, -1, 1, 0.001),
		modelKnob(own+"midy", "mid y", 0, -1, 1, 0.001),
		modelKnob(own+"zoom", "zoom", 0, basin.ZoomMin, zoomMax, 0.05),
		modelKnob(own+"shade", "shade", 0.7, 0, 1, 0.05),
		modelDial(own+"dim", "dim", 0, flatOrSolid, nil),
		unswept(modelDial(own+"hand", "hand", 0, []string{"pick", "turn"}, nil)),
	})
}

// lyapunovWords are the words of the Lyapunov Map.
var lyapunovWords = func() (out []string) {
	for i := basin.ExponentFirst; i < basin.DensityFirst; i++ {
		out = append(out, basin.Systems[i].Name)
	}
	return out
}()

// buddhabrotNames are what the Buddhabrot adds up.
var buddhabrotNames = []string{"Buddhabrot", "Anti-Buddhabrot", "Nebulabrot", "Burning Ship"}

// buddhabrotLimits are the most steps of a way.
var buddhabrotLimits = func() (out []string) {
	for _, n := range basin.DensityLimits {
		out = append(out, strconv.Itoa(n))
	}
	return out
}()

// basinNames are the systems of the Basins of Attraction.
var basinNames = []string{"magnets", "Newton's method", "Duffing", "Hénon", "Newton-Leipnik", "Lorenz", "Halley's method", "Chebyshev's method"}

// escapeNames are the rules of the Escape Map.
var escapeNames = []string{"Mandelbrot z² + c", "cubic z³ + c", "Burning Ship", "Celtic", "Tricorn", "Spider", "Magnet", "Lambda", "sine", "McMullen's rings", "Glynn", "Phoenix",
	"Buffalo", "Magnet II", "Nova", "Collatz", "teardrop z² + 1/c", "ringlets z² + c/z", "twin discs", "√(z⁴) + c"}

// basinMap is the Basins of Attraction at a panel's knobs.
type basinMap struct {
	*basin.Explorer
	*beamOnly
	hand *basinHand
	id   string // what its knobs' ids begin with
}

// basinHand is a hand on the map, and the point it has picked.
type basinHand struct {
	turns bool // the map is not picked on, but turned
	held  bool
	x, y  float64
}

func newBasinMap() basinMap {
	m := basinMap{basin.NewExplorer(), &beamOnly{}, &basinHand{}, modelBasinsOwn}
	m.Prepare = basinPrepare
	return m
}

func newEscapeMap() basinMap {
	m := newBasinMap()
	m.id, m.View.System = "escape-", basin.EscapeFirst
	return m
}

func newLyapunovMap() basinMap {
	m := newBasinMap()
	m.id, m.View.System = "lyapunovmap-", basin.ExponentFirst
	return m
}

func newBuddhabrot() basinMap {
	m := newBasinMap()
	m.id, m.View.System = "buddhabrot-", basin.DensityFirst
	return m
}

// Settle has every picture drawn whole, however long that takes.
func (m basinMap) Settle() { m.Budget = math.MaxInt64 }

func (m basinMap) Set(id string, v float32) bool {
	x := knobSteps(v)
	name, own := strings.CutPrefix(id, m.id)
	if !own {
		return false
	}
	switch name {
	case "system":
		m.View.System = knobInt(float64(v))
	case "type":
		first := basin.EscapeFirst
		if m.id == "buddhabrot-" {
			first = basin.DensityFirst
		}
		m.View.System = first + knobInt(float64(v))
	case "word":
		m.View.System = basin.ExponentFirst + knobInt(float64(v))
	case "x0":
		m.View.Slice = (x - 0.5) / 0.49
	case "limit":
		m.View.A = float64(knobInt(float64(v)))
	case "x":
		m.X = x
	case "y":
		m.Y = x
	case "a":
		m.View.A = x
	case "b":
		m.View.B = x
	case "slice":
		m.View.Slice = x
	case "midx":
		m.View.MidX = x
	case "midy":
		m.View.MidY = x
	case "zoom":
		m.View.Zoom = x
	case "shade":
		m.Shade = x
	case "dim":
		m.Solid = v > 0.5
	case "hear":
		m.Last = v > 0.5
	case "hand":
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
	return []KnobTouched{{m.id + "x", m.hand.x}, {m.id + "y", m.hand.y}}
}

// ReadoutTexts are the constants and how many ends are known, with a + where more
// than one point in a hundred has not settled in any.
func (m basinMap) ReadoutTexts() []string {
	system := basin.SystemOf(m.View)
	x, y := m.View.Place(m.X, m.Y)
	three := func(v float64) string { return strconv.FormatFloat(v, 'f', 3, 64) }
	switch end, took := m.End(); {
	case system.Exponent && end == basin.EndGone:
		return []string{three(x), three(y), "-"}
	case system.Exponent:
		return []string{three(x), three(y), three(basin.ExponentOf(took))}
	case system.Density != 0 && end == basin.EndGone:
		return []string{three(-y), three(x), strconv.Itoa(knobInt(took))}
	case system.Density != 0:
		return []string{three(-y), three(x), "-"}
	}
	ends, open := m.Chart().Count()
	text := strconv.Itoa(ends)
	if open > 0.01 {
		text += "+"
	}
	texts := []string{basinConstantText(system.A, m.View.A), basinConstantText(system.B, m.View.B), text}
	if system.Escapes {
		return texts[:2]
	}
	return texts
}

func basinConstantText(c basin.Constant, knob float64) string {
	if c.Whole {
		return strconv.FormatFloat(c.At(knob), 'f', 0, 64)
	}
	return strconv.FormatFloat(c.At(knob), 'f', 3, 64)
}
