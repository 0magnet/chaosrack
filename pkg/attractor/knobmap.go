package attractor

import (
	"math"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/basin"
	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// The Knob Map (pkg/basin's plane.go): a map over two knobs of another model, a flow
// or a map, of what its figure does at each setting. The knobs are that model's own,
// so that a hand on the map turns them and the point on it is where they stand.
var modelKnobMap = mathModel("knobmap", "Knob Map", soundFigureOf(newKnobMap), modelColors(3, 8), ModelOpening{Pose: [3]float64{35, 25, 0}, Flat: "knobmap-height"},
	modelDial("knobmap-flow", "flow", 0, knobMapNames, knobMapRings),
	modelDial("knobmap-x", "x", 0, knobMapPlaces, nil),
	modelDial("knobmap-y", "y", 1, knobMapPlaces, nil),
	modelKnob("knobmap-midx", "mid x", 0, -1, 1, 0.001),
	modelKnob("knobmap-zoomx", "zoom x", 0, 0, knobMapZoomMax, 0.05),
	modelKnob("knobmap-midy", "mid y", 0, -1, 1, 0.001),
	modelKnob("knobmap-zoomy", "zoom y", 0, 0, knobMapZoomMax, 0.05),
	modelDial("knobmap-run", "run", 1, []string{"short", "middle", "long", "longest"}, []string{"½", "1", "2", "4"}),
	modelKnob("knobmap-shade", "shade", 0.7, 0, 1, 0.05),
	modelKnob("knobmap-height", "height", 0, 0, 1, 0.05),
	unswept(modelDial("knobmap-hand", "hand", 0, []string{"pick", "turn", "go"}, nil)),
).reads("x", "y", "exp")

// knobMapZoomMax is how many times over a side is halved at the most: the steps of
// the knobs that it is of are about as wide as its places then.
const knobMapZoomMax = 6

// knobMapPlaces are which of a system's constants X and Y are on.
var knobMapPlaces = []string{"1st", "2nd", "3rd", "4th", "5th", "6th"}

// knobMapRuns are how many times as long as a system's own time RUN follows it.
var knobMapRuns = []float64{0.5, 1, 2, 4}

// knobMap is the Knob Map at a panel's knobs.
type knobMap struct {
	*basin.Explorer
	*beamOnly
	at *knobMapState
}

type knobMapState struct {
	system, x, y, run int
	// read is a knob of any model, as the rack has it.
	read   func(id string) float64
	planes []knobMapPlane // the last ones, the newest at the end
	of     *knobMapCode
	axes   [2]int // the constants that X and Y are on
	// chosen is the model that a hand on "go" has let go on, until it is asked for.
	hand   basinHand
	goes   bool
	chosen string
}

// knobMapPlane is a plane and what it was made of: the constants, 0 for X's and Y's.
type knobMapPlane struct {
	system, run int
	axes        [2]int
	constants   [knobMapConstants]float64
	plane       *basin.Plane
}

const (
	// knobMapConstants is the most constants that a system has.
	knobMapConstants = 8
	// knobMapKept is how many planes are kept: a Grid's cells may each have one.
	knobMapKept = 64
)

func newKnobMap() knobMap {
	m := knobMap{basin.NewExplorer(), &beamOnly{}, &knobMapState{y: 1, run: 1, read: constantNow}}
	m.Prepare = knobMapPrepare
	return m
}

// constantNow is a flow's or a map's constant as the package has it, which is the
// page's knob.
func constantNow(id string) float64 {
	p, ok := dynamics.ParamByID(id)
	if !ok {
		return 0
	}
	return constantRounded(p, float64(*p.Value))
}

// constantRounded is v at the nearest step of p's knob, and in its range.
func constantRounded(p dynamics.Param, v float64) float64 {
	low, step := asWritten(p.Min), asWritten(p.Step)
	v = low + math.Round((v-low)/step)*step
	return math.Round(1e6*min(max(v, low), asWritten(p.Max))) / 1e6
}

// asWritten is the number that v was written as, and not the float32 nearest.
func asWritten(v float32) float64 {
	out, _ := strconv.ParseFloat(strconv.FormatFloat(float64(v), 'g', -1, 32), 64) //nolint:errcheck // it was a number
	return out
}

// ReadingFigure is a figure that is of another model's knobs too.
type ReadingFigure interface {
	// KnobsReadBy has it read them so.
	KnobsReadBy(read func(id string) float64)
}

// KnobsReadBy has the map read the flows' knobs so.
func (m knobMap) KnobsReadBy(read func(id string) float64) { m.at.read = read }

// Settle has every picture drawn whole, however long that takes. As that is a minute
// of a processor's time for a map of a flow, it is no finer than a still shows.
func (m knobMap) Settle() {
	if m.Prepare != nil {
		m.Prepare(m.Explorer)
		m.Prepare = nil
	}
	m.Budget, m.Atlas.Side = math.MaxInt64, min(m.Atlas.Side, 128)
}

func (m knobMap) Set(id string, v float32) bool {
	x, s := knobSteps(v), m.at
	switch id {
	case "knobmap-flow":
		s.system = min(max(knobInt(float64(v)), 0), len(knobMapSystems)-1)
	case "knobmap-x":
		s.x = knobInt(float64(v))
	case "knobmap-y":
		s.y = knobInt(float64(v))
	case "knobmap-midx":
		m.View.MidX = x
	case "knobmap-midy":
		m.View.MidY = x
	case "knobmap-zoomx":
		up := m.View.Zoom + m.View.ZoomUp
		m.View.Zoom = x
		m.View.ZoomUp = up - x
	case "knobmap-zoomy":
		m.View.ZoomUp = x - m.View.Zoom
	case "knobmap-run":
		s.run = min(max(knobInt(float64(v)), 0), len(knobMapRuns)-1)
	case "knobmap-shade":
		m.Shade = x
	case "knobmap-height":
		m.Solid, m.Height = v >= 0.005, x
	case "knobmap-hand":
		s.hand.turns, s.goes = v > 0.5 && v < 1.5, v > 1.5
	default:
		return false
	}
	return true
}

// follow has the map be of the system and the constants as the knobs have them, and
// the point where its two stand.
func (m knobMap) follow() {
	s := m.at
	s.of = knobMapCodes[s.system]()
	count := len(s.of.constants)
	s.axes = [2]int{s.x % count, s.y % count}
	if s.axes[0] == s.axes[1] {
		s.axes[1] = (s.axes[1] + 1) % count
	}
	want := knobMapPlane{system: s.system, run: s.run, axes: s.axes}
	var stand [2]float64
	for i, p := range s.of.constants {
		switch v := s.read(p.ID); i {
		case s.axes[0]:
			stand[0] = v
		case s.axes[1]:
			stand[1] = v
		default:
			want.constants[i] = v
		}
	}
	for i := len(s.planes) - 1; i >= 0 && want.plane == nil; i-- {
		if p := s.planes[i]; p.system == want.system && p.run == want.run && p.axes == want.axes && p.constants == want.constants {
			want.plane = p.plane
		}
	}
	if want.plane == nil {
		want.plane = s.of.plane(want)
		if len(s.planes) >= knobMapKept {
			s.planes = s.planes[1:]
		}
		s.planes = append(s.planes, want)
	}
	view := want.plane.View()
	view.MidX, view.MidY, view.Zoom, view.ZoomUp = m.View.MidX, m.View.MidY, m.View.Zoom, m.View.ZoomUp
	m.View = view
	m.X, m.Y = view.Spot(want.plane.Axes[0].Place(stand[0]), want.plane.Axes[1].Place(stand[1]))
}

// plane is the map of w.
func (c *knobMapCode) plane(w knobMapPlane) *basin.Plane {
	p := &basin.Plane{Code: c.code, Plain: c.bare, Start: c.start, Step: c.system.step, Params: append([]float64(nil), w.constants[:len(c.constants)]...)}
	unit := p.Step
	if unit == 0 {
		unit = 1
	}
	p.Rest, p.Count = int(c.system.rest*knobMapRuns[w.run]/unit), int(c.system.count*knobMapRuns[w.run]/unit)
	for k, i := range w.axes {
		q := c.constants[i]
		p.Axes[k] = basin.PlaneAxis{Param: i, Name: strings.ToUpper(c.names[i]), Low: asWritten(q.Min), High: asWritten(q.Max)}
	}
	pose := knobMapModel(c.system.key).Opens.Pose
	for i := range pose {
		p.Pose[i] = pose[i] * math.Pi / 180
	}
	return p
}

// Advance moves the map on dt seconds.
func (m knobMap) Advance(dt float64) {
	m.follow()
	m.Explorer.Advance(dt)
}

func (m knobMap) Hear(signals [4][]float32, rate int) {
	m.Explorer.Hear(FoldChan(0, signals[0], signals[1]), rate)
}

func (m knobMap) FigureNext(dt float64) Figure {
	f := m.figureNext(m, dt)
	f.Surface = m.Surface()
	return f
}

// UnderBeam is the map, which lies under the figure and the point.
func (m knobMap) UnderBeam() *rasterview.Surface { return m.Surface() }

// Beam puts the figure, the point and the scales in path.
func (m knobMap) Beam(path *beampath.Path) {
	if m.View.Of == nil {
		m.follow()
	}
	m.Explorer.Beam(path)
}

// Reach is how far the map and the figure beside it go.
func (m knobMap) Reach() float64 {
	if m.View.Of == nil {
		m.follow()
	}
	return m.Explorer.Reach()
}

// Cycle is the figure as a sound.
func (m knobMap) Cycle() beampath.Cycle {
	if m.View.Of == nil {
		m.follow()
	}
	return m.Explorer.Cycle()
}

// Touch has the two knobs stand where the hand is. Off the map a press turns the
// view, and a hand drawn over the edge stays on it.
func (m knobMap) Touch(see Seen, x, y float64, kind string) bool {
	h := &m.at.hand
	if kind == "up" || h.turns {
		held := h.held
		h.held = false
		if held && kind == "up" && m.at.goes {
			m.at.chosen = m.at.of.system.key
		}
		return held
	}
	if kind == "move" && !h.held {
		return false
	}
	m.follow()
	px, py, found := m.Under(see, x, y)
	if !found || !h.held && max(px, -px, py, -py) > 1 {
		return h.held
	}
	h.held = true
	h.x, h.y = m.View.Place(min(max(px, -1), 1), min(max(py, -1), 1))
	return true
}

// KnobsTouched are the two knobs of the flow.
func (m knobMap) KnobsTouched() []KnobTouched {
	s := m.at
	if !s.hand.held {
		return nil
	}
	var out []KnobTouched
	for k, at := range [2]float64{s.hand.x, s.hand.y} {
		p := s.of.constants[s.axes[k]]
		out = append(out, KnobTouched{p.ID, constantRounded(p, m.View.Of.Axes[k].At(at))})
	}
	return out
}

// ModelTouched is the model that the hand has let go on, once, and none.
func (m knobMap) ModelTouched() string {
	key := m.at.chosen
	m.at.chosen = ""
	return key
}

// ReadoutTexts are where the two knobs stand, and the exponent there.
func (m knobMap) ReadoutTexts() []string {
	if m.View.Of == nil {
		m.follow()
	}
	s, texts := m.at, []string{"", "", "-"}
	for k := range 2 {
		p := s.of.constants[s.axes[k]]
		texts[k] = basin.PlaneNumber(s.read(p.ID), float64(p.Max-p.Min))
	}
	if end, exponent := m.End(); end != basin.EndNone && end != basin.EndGone {
		texts[2] = strconv.FormatFloat(exponent, 'f', 3, 64)
	}
	return texts
}

// KnobMapCarries are the constants that a link of the Knob Map says with FLOW at flow:
// they are another model's.
func KnobMapCarries(flow float64) (out []string) {
	for _, p := range knobMapSystems[min(max(knobInt(flow), 0), len(knobMapSystems)-1)].params() {
		out = append(out, p.ID)
	}
	return out
}
