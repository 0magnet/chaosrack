package basin

import (
	"math"
	"strconv"
	"time"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/fieldcode"
)

// The figure that a Knob Map's setting makes, drawn beside the map.

const (
	// planeRest is how many steps of it go by first, and planeShown how many are
	// drawn: of a map planeDots, one by one.
	planeRest, planeShown = 2500, 2500
	planeDots             = 500
	// planeSmall is the part of the way from the start that a figure has to be, or
	// it is that way which is drawn: it has come to rest.
	planeSmall = 0.04
	// planeWide is half the figure's side, planeAside how far the map is moved to the
	// left for it, planeMiddle where its middle is and planeReach how far both go.
	planeWide   = 0.36 * Extent
	planeAside  = 0.32 * Extent
	planeMiddle = half + 0.08*Extent + planeWide - planeAside
	planeReach  = 1.36 * Extent
	// planePace is how many steps of a flow are heard in a second, and of a map
	// planeHops.
	planePace, planeHops = 10000, 2640
)

// planeFigure is the figure at the constants x and y, fitted into 1 either way.
func (p *Plane) planeFigure(x, y float64) (states []State) {
	l := fieldcode.NewLanes(p.Plain, 1)
	for i, v := range p.Params {
		l.Params[i][0] = v
	}
	l.Params[p.Axes[0].Param][0], l.Params[p.Axes[1].Param][0] = x, y
	for i := range l.State {
		l.State[i][0] = p.Start[i]
	}
	count := planeRest + planeShown
	if p.Step == 0 {
		count = p.Rest + planeDots
	}
	all := make([]State, 0, count)
	for range count {
		if p.Step == 0 {
			l.Map(1)
		} else {
			l.Flow(1, p.Step)
		}
		v := State{l.State[0][0], l.State[1][0], l.State[2][0], l.State[3][0]}
		if !(v[0]*v[0]+v[1]*v[1]+v[2]*v[2]+v[3]*v[3] < planeFar) {
			return nil
		}
		all = append(all, v)
	}
	last := planeShown
	if p.Step == 0 {
		last = planeDots
	}
	shown := all[len(all)-last:]
	middle, wide := planeBox(shown)
	if whole, far := planeBox(all); wide < planeSmall*far {
		shown, middle, wide = all[:min(len(all), planeShown)], whole, far
	}
	for i := range shown {
		for k := range 3 {
			shown[i][k] = (shown[i][k] - middle[k]) / max(wide, 1e-9)
		}
	}
	return shown
}

// planeBox is the middle of the states in their three first coordinates, and how far
// they go from it.
func planeBox(states []State) (middle State, wide float64) {
	low, high := states[0], states[0]
	for _, v := range states {
		for k := range v {
			low[k], high[k] = min(low[k], v[k]), max(high[k], v[k])
		}
	}
	for k := range middle {
		middle[k] = (low[k] + high[k]) / 2
	}
	for _, v := range states {
		wide = max(wide, math.Hypot(math.Hypot(v[0]-middle[0], v[1]-middle[1]), v[2]-middle[2]))
	}
	return middle, wide
}

// turned is v turned about z, y and x by the pose, as the rack turns a figure.
func (p *Plane) turned(v State) (out beampath.Point) {
	x, y, z := v[0], v[1], v[2]
	s, c := math.Sincos(p.Pose[2])
	x, y = c*x-s*y, s*x+c*y
	s, c = math.Sincos(p.Pose[1])
	x, z = c*x+s*z, c*z-s*x
	s, c = math.Sincos(p.Pose[0])
	y, z = c*y-s*z, s*y+c*z
	return beampath.Point{x, y, z}
}

// planeExact is what the very setting of the knobs does, where the map has only the
// middle of the place that it is in.
type planeExact struct {
	run      *planeRun // nil when it is done
	done     bool
	end      uint8
	exponent float64
}

// planeExactLong is how long a frame may be at work on it.
const planeExactLong = 2 * time.Millisecond

// work goes on with it, to the end if budget is without one.
func (x *planeExact) work(budget time.Duration) {
	long := planeExactLong
	if budget > time.Hour {
		long = budget
	}
	for begin := time.Now(); x.run != nil && time.Since(begin) < long; {
		if x.run.on() {
			ends, exponents := x.run.told()
			*x = planeExact{done: true, end: ends[0], exponent: float64(exponents[0])}
		}
	}
}

// planeFollow makes the figure and its sound anew where a knob has moved.
func (e *Explorer) planeFollow() {
	p, w := e.View.Of, &e.way
	w.end, w.settled = e.shown.planeAt(e.X, e.Y)
	if e.shown.View != e.View {
		w.end, w.settled = e.chart.planeAt(e.X, e.Y)
	}
	x, y := e.View.Place(e.X, e.Y)
	now := wayOf{view: View{Of: p}, x: x, y: y, made: true}
	if now == w.of {
		if e.exact.done {
			w.end, w.settled = e.exact.end, e.exact.exponent
		}
		return
	}
	w.of, e.exact = now, planeExact{run: p.run([]float64{x}, []float64{y})}
	w.states = p.planeFigure(p.Axes[0].At(x), p.Axes[1].At(y))
	places := make([]beampath.Point, len(w.states))
	for i, v := range w.states {
		places[i] = p.turned(v)
	}
	hz := planePace / float64(max(len(places), 1))
	if p.Step == 0 {
		hz = planeHops / float64(max(len(places), 1))
	}
	e.voice.Make(places, false, p.Step == 0, swingHalf, hz)
}

// planeBeam draws the map's edge and its two scales, the setting, and the figure.
func (e *Explorer) planeBeam(path *beampath.Path) {
	path.Reset()
	p := e.View.Of
	level := &e.Listener.Level
	hue := pointHue
	if e.way.end != EndNone && e.way.end != EndGone {
		hue = PlaneHue(e.way.end, e.shown.Shade(e.way.settled))
	}
	count := len(e.way.states)
	at := func(v State) beampath.Point {
		q := p.turned(v)
		return beampath.Point{planeMiddle + planeWide*q[0], planeWide * q[1], planeWide * q[2]}
	}
	light := 0.8
	if p.Step == 0 {
		light = 0.6
	}
	for i, v := range e.way.states {
		lit := light + wayNote*WayLevel(level, i, 0, count)
		switch {
		case p.Step == 0:
			path.Rest(at(v), 0.25*spotWide, hue, lit)
		case i == 0:
			path.Begin(at(v), hue, lit)
		default:
			path.To(at(v), hue, lit)
		}
	}
	e.planeScales(path)
	if max(math.Abs(e.X), math.Abs(e.Y)) <= 1 {
		e.point(path)
	} else {
		e.edge(path)
	}
}

// planeScales writes the names of the two knobs along the map, and where the map
// goes from and to.
func (e *Explorer) planeScales(path *beampath.Path) {
	const high, off = 0.045 * Extent, 0.055 * Extent / half
	across, up := beampath.Point{1}, beampath.Point{0, 1}
	if e.Solid {
		up = beampath.Point{0, 0, -1}
	}
	write := func(text string, x, y float64, side float64) {
		mid := e.lift(x, y, 0)
		mid[0] += side * beampath.TextWidth(text, high) / 2
		path.Text(text, mid, across, up, high, pointHue, 1.2)
	}
	for i, a := range e.View.Of.Axes {
		var ends [2]string
		for k, far := range [2]float64{-1, 1} {
			x, y := e.View.Place(far, far)
			ends[k] = PlaneNumber(a.At([2]float64{x, y}[i]), a.High-a.Low)
		}
		if i == 0 {
			write(ends[0], -1, -1-off, 1)
			write(a.Name, 0, -1-off, 0)
			write(ends[1], 1, -1-off, -1)
			continue
		}
		write(ends[0], -1-off/2, -1+off/2, -1)
		write(a.Name, -1-off/2, 0, -1)
		write(ends[1], -1-off/2, 1-off/2, -1)
	}
}

// PlaneNumber is a constant as the scales and the displays say it, as fine as a
// range so wide needs.
func PlaneNumber(at, wide float64) string {
	digits := 0
	for ; digits < 4 && wide < 100; digits++ {
		wide *= 10
	}
	return strconv.FormatFloat(at, 'f', digits, 64)
}
