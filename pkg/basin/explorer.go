package basin

import (
	"math"
	"time"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/harmony"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

const (
	// Extent is half the side of the picture.
	Extent = 3.0
	// half is half the side of the map in it.
	half = 0.88 * Extent
	// ZoomMin is the least of a View's Zoom.
	ZoomMin = -1.0
	// ZoomMax is the most.
	ZoomMax = 8.0
)

// Explorer is a map at a panel's knobs, with a point on it and the way from
// there.
type Explorer struct {
	Listener *harmony.Listener
	Atlas    Atlas
	View     View
	X, Y     float64 // the point, -1 to 1 across the map and up it
	Shade    float64 // how much darker a point is that takes long
	Solid    bool    // how long it takes is a height
	Height   float64 // and how high, 1 as it comes
	Last     bool    // the sound is the final pattern's alone, not the way there

	// Budget is how long a frame may be at work on the map.
	Budget time.Duration
	// Settler runs the map's points elsewhere, on a graphics card, and reports
	// whether it does. Nil, and they are run here.
	Settler func(c *Chart) bool
	// Prepare, if there is one, is called before the first map is made.
	Prepare func(e *Explorer)

	chart *Chart   // the map of View
	shown *Chart   // the last of them that there was a whole one of
	begun []*Chart // those asked for since, which a card is still at
	way   way
	exact planeExact
	ends  endLines
	mesh  terrain
	voice Voice
	// heardLast is what Last was when the voice was made.
	heardLast bool
	heard     float64
}

// NewExplorer is an Explorer of the first system that has heard nothing.
func NewExplorer() *Explorer {
	return &Explorer{
		Listener: harmony.NewListener(), Atlas: Atlas{Side: 256, First: 16},
		X: -0.62, Y: 0.55, Shade: 0.7, Height: 1, Budget: 5 * time.Millisecond, voice: NewVoice(),
	}
}

// Hear takes the next samples of the signal, rate a second.
func (e *Explorer) Hear(x []float32, rate int) { e.Listener.Hear(x, rate) }

// Press tells it which of the rack's keys are down (harmony.Listener).
func (e *Explorer) Press(held, struck []int) { e.Listener.Press(held, struck) }

// Reach is how far the figure goes from its middle.
func (e *Explorer) Reach() float64 {
	if e.View.Of != nil {
		return planeReach
	}
	return Extent
}

// Advance works on the map and moves the notes' light and the sound's loudness
// on dt seconds.
func (e *Explorer) Advance(dt float64) {
	e.follow()
	e.chart.Renew()
	if e.chart.Known.Seed(e.View, e.Budget) && !e.chart.Finished() && (e.Settler == nil || e.chart.sum != nil || !e.Settler(e.chart)) {
		e.chart.Work(e.Budget)
	}
	e.exact.work(e.Budget)
	e.follow()
	e.voice.Advance(dt)
	if dt <= 0 {
		return
	}
	e.Listener.Advance(min(dt, 0.25))
	e.heard = 0
	for _, l := range e.Listener.Level {
		e.heard = max(e.heard, l)
	}
}

// Finish makes the map as fine as it gets, however long that takes.
func (e *Explorer) Finish() {
	e.follow()
	e.chart.Known.Seed(e.View, math.MaxInt64)
	for !e.chart.Finished() {
		e.chart.Work(time.Hour)
	}
	e.follow()
}

// Chart is the map as far as it is made, or the last one until there is a coarse
// one of all of it.
func (e *Explorer) Chart() *Chart {
	e.follow()
	return e.shown
}

// begunMost is how many maps behind the knobs the one shown may be.
const begunMost = 8

// follow has the map and the way be those of the knobs.
func (e *Explorer) follow() {
	if e.Prepare != nil {
		e.Prepare(e)
		e.Prepare = nil
	}
	if e.chart == nil || e.chart.View != e.View {
		e.chart = e.Atlas.Chart(e.View)
		e.begun = append(e.begun[max(len(e.begun)-begunMost, 0):], e.chart)
	}
	if e.shown == nil {
		e.shown = e.chart
	}
	for i := len(e.begun) - 1; i >= 0; i-- {
		if e.begun[i].Begun() {
			e.shown, e.begun = e.begun[i], e.begun[i+1:]
			break
		}
	}
	if e.View.Of != nil {
		e.planeFollow()
		return
	}
	e.wayFollow()
}

// End is what the point ends in, a number in Chart's Known.List, EndNone or
// EndGone, and after how long, in the system's own time.
func (e *Explorer) End() (end uint8, took float64) {
	e.follow()
	return e.way.end, e.way.settled * SystemOf(e.View).TickTime
}

// The way.

// way is where the point goes.
type way struct {
	of      wayOf
	end     uint8
	settled float64 // the tick it was in its end on
	states  []State
	ticks   []float64 // when it was at each
	closed  bool      // it is a round, the last the first again
}

type wayOf struct {
	view View
	x, y float64
	ends int
	made bool
}

// wayFollow runs the point, if a knob has moved or an end was found since.
func (e *Explorer) wayFollow() {
	now := wayOf{e.View, e.X, e.Y, len(e.chart.Known.List), true}
	if now == e.way.of {
		return
	}
	known, system := e.chart.Known, SystemOf(e.View)
	start := e.View.Start(e.X, e.Y)
	w := &e.way
	at := start
	end, took := known.Settle(&at)
	settled := float32(took)
	if end == EndNone {
		end, settled = known.found(start, float32(system.Ticks))
	}
	now.ends = len(known.List)
	*w = way{of: now, end: end, settled: float64(settled), states: append(w.states[:0], start), ticks: append(w.ticks[:0], 0)}
	if f, ok := known.law.(forced); ok {
		w.states, w.ticks = w.states[:0], w.ticks[:0]
		if end != EndGone {
			f.Tick(&at)
			w.closed = f.way(at, func(v State) {
				w.states, w.ticks = append(w.states, v), append(w.ticks, float64(len(w.ticks)))
			})
		}
		e.soundMake()
		return
	}
	last := min(int(w.settled)+system.After, system.Shown)
	v := start
	for tick := range last {
		from := len(w.states)
		known.law.Trace(&v, func(at State) { w.states = append(w.states, at) })
		steps := len(w.states) - from
		for i := range steps {
			w.ticks = append(w.ticks, float64(tick)+float64(i+1)/float64(steps))
		}
		if known.gone(&v) {
			break
		}
	}
	e.soundMake()
}

// endLines are the ends as they are drawn, each a line through its places.
type endLines struct {
	known  *Ends
	count  int
	states [][]State
}

// setLine is how many ticks of a set are drawn.
const setLine = 500

func (l *endLines) follow(known *Ends) {
	if l.known == known && l.count == len(known.List) {
		return
	}
	*l = endLines{known, len(known.List), nil}
	for _, end := range known.List {
		line := []State{end.Places[0]}
		ticks := len(end.Places)
		if end.Kind == EndSet {
			ticks = setLine
		}
		v := end.Places[0]
		for range ticks {
			known.law.Trace(&v, func(at State) { line = append(line, at) })
		}
		if end.Kind == EndRest && !known.moves(line) {
			line = line[:1]
		}
		l.states = append(l.states, line)
	}
}

// moves reports whether line goes anywhere. A rest seen once a round of a drive
// is a loop.
func (e *Ends) moves(line []State) bool {
	for i := range line {
		if e.apart(&line[i], &line[0]) > 1e-6 {
			return true
		}
	}
	return false
}

// The picture.

const (
	floor = -0.32 * Extent // where a point that takes no time is, in 3-D
	rise  = 0.75 * Extent  // and how far above it the slowest
	flat  = 0.82           // the map's size in 3-D
)

// place is where the state is over the map, left of its way being the ticks it
// still takes.
func (e *Explorer) place(v State, left float64) (p beampath.Point, inside bool) {
	x, y := e.spot(v)
	inside = max(math.Abs(x), math.Abs(y)) <= 1
	return e.lift(x, y, e.level(x, y, left)), inside
}

// spot is where on the map the state is drawn.
func (e *Explorer) spot(v State) (x, y float64) {
	if seen := SystemOf(e.View).Seen; seen != nil {
		return seen(v)
	}
	return e.View.Spot(v[0], v[1])
}

// level is the height, in ticks, of a way's place that takes left ticks yet: a
// sum's is the hill's there, and all of an exponent's way is at that.
func (e *Explorer) level(x, y, left float64) float64 {
	switch {
	case !e.Solid:
	case e.shown.sum != nil, e.View.Of != nil:
		x, y = min(max(x, -1), 1), min(max(y, -1), 1)
		return e.shown.near((x+1)/2, (y+1)/2, 1.0/terrainAcross)
	case SystemOf(e.View).Exponent:
		return e.way.settled
	}
	return left
}

// lift is the place of the point at x, y of the map that takes ticks to settle.
func (e *Explorer) lift(x, y, ticks float64) beampath.Point {
	aside := 0.0
	if e.View.Of != nil {
		aside = planeAside
	}
	if !e.Solid {
		return beampath.Point{half*x - aside, half * y, 0}
	}
	return beampath.Point{flat*half*x - aside, floor + rise*e.Height*e.shown.Shade(ticks), -flat * half * y}
}

const (
	edgeLight = 0.35
	wayLight  = 1.35
	hopLight  = 0.8  // of a way that goes in jumps
	roamLight = 0.22 // of a chaotic one of the Lyapunov Map
	longLight = 0.75 // and of one of the Buddhabrot longer than longWay
	longWay   = 40
	endLight  = 0.75
	endNote   = 1.1
	wayNote   = 0.8
	spotWide  = Extent * 0.02
	pointHue  = 0.5
)

// Beam puts the ends, the way and the point in path. The map lies under them.
func (e *Explorer) Beam(path *beampath.Path) {
	e.follow()
	if e.View.Of != nil {
		e.planeBeam(path)
		return
	}
	e.ends.follow(e.chart.Known)
	path.Reset()
	system, known := SystemOf(e.View), e.chart.Known
	level := &e.Listener.Level
	for i, line := range e.ends.states {
		light := endLight + endNote*level[i%harmony.Classes]
		hue := known.Hue(i)
		if system.Steps || len(line) == 1 {
			for _, v := range line {
				if p, inside := e.place(v, 0); inside {
					path.Rest(p, 0.7*spotWide, hue, light+0.6)
				}
			}
			continue
		}
		e.line(path, line, 1, func(int, int) (float64, float64, float64) { return 0, hue, light })
	}
	hue := pointHue
	if int(e.way.end) < len(known.List) {
		hue = known.Hue(int(e.way.end))
	}
	light := wayLight
	if system.Steps {
		light = hopLight
	}
	switch {
	case system.Exponent && !e.way.closed:
		light = roamLight
	case system.Density != 0 && len(e.way.states) > longWay:
		light = longLight
	}
	count := len(e.way.states)
	e.line(path, e.way.states, WayPieces(count), func(i, piece int) (left, h, l float64) {
		return e.way.settled - e.way.ticks[i], hue, light + wayNote*WayLevel(level, i, piece, count)
	})
	if system.Steps {
		for i, v := range e.way.states {
			if p, inside := e.place(v, e.way.settled-e.way.ticks[i]); inside && i > 0 {
				path.Rest(p, 0.4*spotWide, hue, light+0.4)
			}
		}
	}
	e.point(path)
}

// WayPieces is into how many pieces each hop of a way of count places is cut, so
// that every note has at least one of its own.
func WayPieces(count int) int {
	return (harmony.Classes + max(count-1, 1) - 1) / max(count-1, 1)
}

// WayLevel is how much the note sounds that lights a piece of the hop to place i
// of a way of count places.
func WayLevel(level *[harmony.Classes]float64, i, piece, count int) float64 {
	if count > harmony.Classes || i == 0 {
		return level[i*harmony.Classes/count]
	}
	pieces := WayPieces(count)
	return level[((i-1)*pieces+piece)*harmony.Classes/((count-1)*pieces)]
}

// line draws the states joined, each hop in so many pieces, cut off at the edge
// of the map. look says of each how many ticks it has left, its hue and its light.
func (e *Explorer) line(path *beampath.Path, states []State, pieces int, look func(i, piece int) (left, hue, light float64)) {
	var before beampath.Point
	drawn := false
	x0, y0 := 0.0, 0.0
	for i, v := range states {
		left, _, _ := look(i, 0)
		x, y := e.spot(v)
		at := e.lift(x, y, e.level(x, y, left))
		if i > 0 {
			from, to, inside := cut(x0, y0, x, y)
			joined := drawn && from == 0
			for piece := 0; inside && piece < pieces; piece++ {
				a, b := max(from, float64(piece)/float64(pieces)), min(to, float64(piece+1)/float64(pieces))
				if a >= b {
					continue
				}
				_, hue, light := look(i, piece)
				if !joined {
					path.Begin(between(before, at, a), hue, light)
				}
				path.To(between(before, at, b), hue, light)
				joined = true
			}
			drawn = inside && to == 1
		}
		before, x0, y0 = at, x, y
	}
}

func between(a, b beampath.Point, part float64) (out beampath.Point) {
	for i := range out {
		out[i] = a[i] + part*(b[i]-a[i])
	}
	return out
}

// cut is the part of the way from x0, y0 to x1, y1 that is on the map.
func cut(x0, y0, x1, y1 float64) (from, to float64, inside bool) {
	from, to = 0, 1
	for _, side := range [4][2]float64{{x0, x1}, {-x0, -x1}, {y0, y1}, {-y0, -y1}} {
		a, b := side[0], side[1]
		switch {
		case !(a <= 1) && !(b <= 1):
			return 0, 0, false
		case a > 1:
			from = max(from, (a-1)/(a-b))
		case b > 1:
			to = min(to, (1-a)/(b-a))
		}
	}
	return from, to, from < to
}

// edge draws the map's edge dimly.
func (e *Explorer) edge(path *beampath.Path) {
	corners := [5][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}, {-1, -1}}
	for i, c := range corners {
		p := e.lift(c[0], c[1], 0)
		if i == 0 {
			path.Begin(p, pointHue, edgeLight)
			continue
		}
		path.To(p, pointHue, edgeLight)
	}
}

// point marks the point with a cross around a spot, and draws the edge.
func (e *Explorer) point(path *beampath.Path) {
	e.edge(path)
	high := e.level(e.X, e.Y, e.way.settled)
	at := e.lift(e.X, e.Y, high)
	path.Rest(at, spotWide, pointHue, 2.6)
	const near, far = 1.8 * spotWide / half, 3.6 * spotWide / half
	for _, way := range [4][2]float64{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		a := e.lift(e.X+near*way[0], e.Y+near*way[1], high)
		b := e.lift(e.X+far*way[0], e.Y+far*way[1], high)
		path.Line(a, b, pointHue, 2.6)
	}
}

// terrain is the map as a surface.
type terrain struct {
	surface rasterview.Surface
	solid   bool
	height  float64
	chart   *Chart
	change  int
	row     int // of a sum the hills are made anew some rows at a time, from this on
}

// terrainAcross is how many points the surface has along a side in 3-D, and
// terrainRows how many rows of a sum's are made anew in a frame.
const (
	terrainAcross = 96
	terrainRows   = 12
)

// Surface is the map under the beam.
func (e *Explorer) Surface() *rasterview.Surface {
	e.follow()
	m := &e.mesh
	m.surface.Painting = e.shown.Painting(e.Shade)
	if m.surface.Verts != nil && m.solid == e.Solid && m.height == e.Height && (!e.Solid || m.chart == e.shown && m.change == e.shown.Change) {
		return &m.surface
	}
	if e.Solid && m.solid && e.shown.sum != nil && m.chart == e.shown && e.Budget < time.Second {
		for range terrainRows {
			for col := range terrainAcross {
				m.surface.Verts[5*(m.row*terrainAcross+col)+1] = float32(e.hill(m.row, col, terrainAcross)[1])
			}
			m.row++
		}
		if m.row == terrainAcross {
			m.row, m.change = 0, e.shown.Change
		}
		return &m.surface
	}
	m.row = 0
	m.solid, m.height, m.chart, m.change = e.Solid, e.Height, e.shown, e.shown.Change
	across := 2
	if e.Solid {
		across = terrainAcross
	}
	m.surface.Verts, m.surface.Faces = m.surface.Verts[:0], m.surface.Faces[:0]
	for row := range across {
		for col := range across {
			u, v := float64(col)/float64(across-1), float64(row)/float64(across-1)
			p := e.hill(row, col, across)
			m.surface.Verts = append(m.surface.Verts, float32(p[0]), float32(p[1]), float32(p[2]), float32(u), float32(v))
			if row == 0 || col == 0 {
				continue
			}
			at := uint16(row*across + col) //nolint:gosec // terrainAcross squared at most
			below := at - uint16(across)   //nolint:gosec // the same
			m.surface.Faces = append(m.surface.Faces, below-1, below, at, below-1, at, at-1)
		}
	}
	return &m.surface
}

// hill is the surface's point in a row and column of so many across.
func (e *Explorer) hill(row, col, across int) beampath.Point {
	u, v, ticks := float64(col)/float64(across-1), float64(row)/float64(across-1), 0.0
	if e.Solid {
		ticks = e.shown.near(u, v, 1/float64(across))
	}
	return e.lift(2*u-1, 2*v-1, ticks)
}

// near is how long the points around u, v take in the mean, both from 0 at the
// lower left to 1, wide being how far around as a part of the map.
func (c *Chart) near(u, v, wide float64) float64 {
	side := float64(c.Side)
	reach := int(wide * side / 2)
	x, y := int(u*(side-1)), int((1-v)*(side-1))
	sum, n := 0.0, 0.0
	for row := max(y-reach, 0); row <= min(y+reach, c.Side-1); row++ {
		for col := max(x-reach, 0); col <= min(x+reach, c.Side-1); col++ {
			sum += min(max(float64(c.Ticks[row*c.Side+col]), c.Quick), c.Slow)
			n++
		}
	}
	return sum / n
}

// Under is the point of the map at sx, sy of the screen, where see puts the
// figure's points on it. The point may be past the map's edge.
func (e *Explorer) Under(see func(p [3]float64) (sx, sy, near float64), sx, sy float64) (x, y float64, found bool) {
	e.follow()
	level := 0.0
	if e.Solid {
		// The hill under the hand: the nearest of the surface's points that
		// are about there.
		best := math.Inf(-1)
		s := e.Surface()
		wide := e.pitch(see)
		for i := 0; i+4 < len(s.Verts); i += 5 {
			p := [3]float64{float64(s.Verts[i]), float64(s.Verts[i+1]), float64(s.Verts[i+2])}
			px, py, near := see(p)
			if math.Hypot(px-sx, py-sy) < wide && near > best {
				best = near
				x, y = 2*float64(s.Verts[i+3])-1, 2*float64(s.Verts[i+4])-1
				level = e.shown.near(float64(s.Verts[i+3]), float64(s.Verts[i+4]), 1.0/terrainAcross)
			}
		}
	}
	for range 12 {
		const nudge = 0.02 // the page's view counts in single precision
		px, py, _ := see(e.lift(x, y, level))
		ax, ay, _ := see(e.lift(x+nudge, y, level))
		bx, by, _ := see(e.lift(x, y+nudge, level))
		ax, ay, bx, by = (ax-px)/nudge, (ay-py)/nudge, (bx-px)/nudge, (by-py)/nudge
		turn := ax*by - ay*bx
		if !(math.Abs(turn) > 1e-6) {
			return 0, 0, false // edge-on
		}
		dx, dy := ((sx-px)*by-(sy-py)*bx)/turn, ((sy-py)*ax-(sx-px)*ay)/turn
		x, y = x+dx, y+dy
		if math.Abs(dx)+math.Abs(dy) < 1e-4 {
			return x, y, true
		}
	}
	return 0, 0, false
}

// pitch is about how far apart the surface's points are on the screen.
func (e *Explorer) pitch(see func(p [3]float64) (sx, sy, near float64)) float64 {
	wide := 0.0
	x0, y0, _ := see(e.lift(0, 0, 0))
	for _, way := range [2][2]float64{{1, 0}, {0, 1}} {
		x, y, _ := see(e.lift(way[0]*2/terrainAcross, way[1]*2/terrainAcross, 0))
		wide = max(wide, math.Hypot(x-x0, y-y0))
	}
	return 1.5 * wide
}
