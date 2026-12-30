package attractor

import (
	"math"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/measure"
)

// MEASURE's work, for the page and a native rack: the points taken, what is read
// between them and what of it is drawn over the figure.

// MeasureControl is MODE.
const MeasureControl = "measure-mode"

// MODE's positions.
const (
	MeasureOff = iota
	MeasureDistance
	MeasureAngle
)

// The keys beside MODE.
const (
	MeasureUnitKey = iota
	MeasureUnitForgetKey
	MeasureClearKey
)

// MeasureReach is how near a point a press must land to take it, in pixels.
const MeasureReach = 14

// MeasureServes is whether MEASURE serves a model: the figures of lines, the geometry
// models, which have no clock and so no Speed.
func MeasureServes(mode string) bool { return modeInfo[mode].Class == ClassGeometry }

// measureResult is one measurement: two points (a distance) or three (an
// angle at the middle one).
type measureResult struct {
	pts []measure.P
}

// Measuring is what has been measured.
type Measuring struct {
	pending  []measure.P
	results  []measureResult
	unit     float64
	unitTag  string // which measurement the unit is
	hover    measure.Snapped
	hovering bool
}

// measurePoints is how many points a measurement of mode takes.
func measurePoints(mode int) int {
	if mode == MeasureAngle {
		return 3
	}
	return 2
}

// Take has p be the next point of a measurement of mode.
func (m *Measuring) Take(p measure.P, mode int) {
	m.pending = append(m.pending, p)
	if len(m.pending) < measurePoints(mode) {
		return
	}
	r := measureResult{pts: m.pending}
	m.results = append(m.results, r)
	m.pending = nil
	if len(r.pts) == 2 && m.unit == 0 {
		if d := measure.Dist(r.pts[0], r.pts[1]); d > 0 {
			m.unit, m.unitTag = d, measureTag(len(m.results)-1)
		}
	}
}

func measureTag(i int) string { return string(rune('A' + i%26)) }

// Hover is the point a press now would take, or none.
func (m *Measuring) Hover(p measure.Snapped, near bool) { m.hover, m.hovering = p, near }

// Turned is MODE turned: it ends a half-picked measurement, and the finished ones stay.
func (m *Measuring) Turned() { m.pending, m.hovering = nil, false }

// Clear forgets every measurement and the unit.
func (m *Measuring) Clear() { m.pending, m.results, m.unit = nil, nil, 0 }

// Key is one of the three keys pressed.
func (m *Measuring) Key(key int) {
	switch key {
	case MeasureUnitKey:
		for k := len(m.results) - 1; k >= 0; k-- {
			if r := m.results[k]; len(r.pts) == 2 {
				m.unit, m.unitTag = measure.Dist(r.pts[0], r.pts[1]), measureTag(k)
				return
			}
		}
	case MeasureUnitForgetKey:
		m.unit = 0
	default:
		m.Clear()
	}
}

// Unit reports whether there is a unit.
func (m *Measuring) Unit() bool { return m.unit > 0 }

// Shown reports whether there is something to draw with MODE at mode.
func (m *Measuring) Shown(mode int) bool {
	return mode != MeasureOff || len(m.results) > 0 || len(m.pending) > 0
}

// text is a measurement as it reads: a distance as a ratio to the
// unit, named when it has a name; an angle in degrees, named likewise.
func (m *Measuring) text(r measureResult) string {
	f := func(x float64) string { return strconv.FormatFloat(x, 'f', 4, 64) }
	if len(r.pts) == 3 {
		a := measure.Angle(r.pts[0], r.pts[1], r.pts[2])
		if name, ok := measure.RecognizeAngle(a); ok {
			return name
		}
		return strconv.FormatFloat(a, 'f', 2, 64) + "°"
	}
	d := measure.Dist(r.pts[0], r.pts[1])
	if m.unit <= 0 {
		return f(d)
	}
	x := d / m.unit
	if name, ok := measure.Recognize(x); ok {
		if name == "1" {
			return "1 (unit)"
		}
		return name + "  " + f(x)
	}
	return f(x)
}

// MeasureMark is one thing drawn over the figure, in pixels: Text with its left end at
// X, Y and its middle there, or a round of Radius about X, Y, or a line from there to
// X1, Y1.
type MeasureMark struct {
	X, Y, X1, Y1, Radius float64
	Filled               bool // the round
	Text                 string
	Color                [3]uint8
}

// The colors of a distance, an angle, a point waiting and the words.
var (
	measureDistInk    = [3]uint8{0x5e, 0xe7, 0xff}
	measureAngleInk   = [3]uint8{0xff, 0xd1, 0x66}
	measurePendingInk = [3]uint8{0xff, 0x8a, 0x5c}
	measureHoverInk   = [3]uint8{0xff, 0xff, 0xff}
	measureKindInk    = [3]uint8{0xcc, 0xcc, 0xcc}
	measureListInk    = [3]uint8{0xbf, 0xe9, 0xff}
)

// Marks are the measurements over the figure as see has it, and the list of them at the
// top left, with MODE at mode.
func (m *Measuring) Marks(see measure.Project, mode int) (marks []MeasureMark) {
	add := func(k MeasureMark) { marks = append(marks, k) }
	dot := func(p measure.P, rad float64, ink [3]uint8, filled bool) {
		if x, y, ok := see(p); ok {
			add(MeasureMark{X: x, Y: y, Radius: rad, Filled: filled, Color: ink})
		}
	}
	head := []string{"MEASURE  " + []string{"off", "distance: 2 points", "angle: 3 points, the vertex second"}[min(max(mode, 0), MeasureAngle)]}
	if m.unit > 0 {
		head = append(head, "unit = "+m.unitTag)
	}
	if n := len(m.pending); n > 0 {
		head = append(head, strconv.Itoa(n)+" of "+strconv.Itoa(measurePoints(mode))+" picked")
	}
	lines := head
	for i, res := range m.results {
		tag, text := measureTag(i), m.text(res)
		lines = append(lines, tag+"  "+text)
		marks = append(marks, measureResultMarks(res, tag+" "+text, see)...)
	}
	for _, p := range m.pending {
		dot(p, 4, measurePendingInk, true)
	}
	if m.hovering && mode != MeasureOff {
		dot(m.hover.P, 7, measureHoverInk, false)
		if x, y, ok := see(m.hover.P); ok {
			add(MeasureMark{X: x + 10, Y: y + 12, Text: measure.KindNames[m.hover.Kind], Color: measureKindInk})
		}
	}
	for i, l := range lines {
		ink := measureListInk
		if i < len(head) {
			ink = measureHoverInk
		}
		add(MeasureMark{X: 12, Y: 20 + float64(i)*20, Text: l, Color: ink})
	}
	return marks
}

// measureResultMarks are res over the figure, labeled.
func measureResultMarks(res measureResult, label string, see measure.Project) (marks []MeasureMark) {
	ink := measureDistInk
	if len(res.pts) == 3 {
		ink = measureAngleInk
	}
	var at [][2]float64
	for _, p := range res.pts {
		x, y, ok := see(p)
		if !ok {
			return nil
		}
		at = append(at, [2]float64{x, y})
	}
	line := func(a, b [2]float64) {
		marks = append(marks, MeasureMark{X: a[0], Y: a[1], X1: b[0], Y1: b[1], Color: ink})
	}
	for i := range at[1:] {
		line(at[i], at[i+1])
	}
	for _, p := range at {
		marks = append(marks, MeasureMark{X: p[0], Y: p[1], Radius: 3, Filled: true, Color: ink})
	}
	if len(at) == 3 {
		// The angle's arc at its vertex, on screen.
		b := at[1]
		a0, a1 := math.Atan2(at[0][1]-b[1], at[0][0]-b[0]), math.Atan2(at[2][1]-b[1], at[2][0]-b[0])
		d := math.Remainder(a1-a0, 2*math.Pi)
		on := func(i int) [2]float64 {
			s, c := math.Sincos(a0 + d*float64(i)/measureArcParts)
			return [2]float64{b[0] + 22*c, b[1] + 22*s}
		}
		for i := range measureArcParts {
			line(on(i), on(i+1))
		}
		s, c := math.Sincos(a0 + d/2)
		return append(marks, MeasureMark{X: b[0] + 26*c, Y: b[1] + 26*s, Text: label, Color: ink})
	}
	// Beside the line, off to its right-hand or upper side, or two lines that cross
	// would have both labels in one place.
	a, b := at[0], at[1]
	nx, ny := -(b[1] - a[1]), b[0]-a[0]
	if l := math.Hypot(nx, ny); l > 0 {
		nx, ny = nx/l, ny/l
	}
	if ny > 0 || (ny == 0 && nx < 0) {
		nx, ny = -nx, -ny
	}
	if nx < -0.3 {
		nx, ny = -nx, -ny
	}
	return append(marks, MeasureMark{X: (a[0]+b[0])/2 + nx*16 + 2, Y: (a[1]+b[1])/2 + ny*16, Text: label, Color: ink})
}

// measureArcParts is how many lines an angle's arc is drawn in.
const measureArcParts = 16
