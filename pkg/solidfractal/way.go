package solidfractal

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/basin"
	"github.com/0magnet/chaosrack/pkg/beampath"
)

// way is where the picked place's number goes: the places in the figure, the last
// of them on the ball's edge where it leaves for good.
type way struct {
	of     Shape
	point  beampath.Point
	made   bool
	places []beampath.Point
	gone   int // after how many steps it is out of the ball, 0 where it stays
}

const (
	// wayMost is how many steps are shown and heard.
	wayMost = 200
	// wayPace is how many steps a second are heard at Model Out's SPD 0, the Escape
	// Map's.
	wayPace = 2640
	// wayHalf is the swing that is played at half the level, in radii of the ball.
	wayHalf = 0.05
)

// wayFollow runs the point, if a knob has moved.
func (s *Solid) wayFollow() {
	of := s.Shape
	of.Cut, of.Detail = 0, 0 // they change no number's way
	w := &s.way
	if w.made && w.of == of && w.point == s.Point {
		return
	}
	*w = way{of: of, point: s.Point, made: true, places: w.places[:0]}
	l := of.Law()
	start := s.Point
	for i := range start {
		start[i] = min(max(start[i], -1), 1) * l.Ball
	}
	v, c := l.Start(start)
	heard := []beampath.Point{}
	for step := range wayMost + 1 {
		p := beampath.Point{v[0] / l.Ball, v[1] / l.Ball, v[2] / l.Ball}
		if l.Gone(v) {
			w.gone = max(step, 1)
			if len(w.places) > 0 {
				p = edge(w.places[len(w.places)-1], p)
			}
			w.places, heard = append(w.places, p), append(heard, p)
			break
		}
		w.places, heard = append(w.places, p), append(heard, p)
		v = l.Step(v, c)
	}
	s.voice.Make(heard, false, true, wayHalf, wayPace/float64(max(len(heard)-1, 1)))
	for i, p := range w.places {
		w.places[i] = beampath.Point{Extent * p[0], Extent * p[1], Extent * p[2]}
	}
}

// edge is where the line from a in the ball to b leaves it.
func edge(a, b beampath.Point) beampath.Point {
	d := beampath.Point{b[0] - a[0], b[1] - a[1], b[2] - a[2]}
	dd, ad := dot(d, d), dot(a, d)
	if !(dd > 1e-18) || math.IsInf(dd, 1) {
		return a
	}
	root := ad*ad + dd*(1-dot(a, a))
	return moved(a, d, min(max((math.Sqrt(max(root, 0))-ad)/dd, 0), 1))
}

// Gone is after how many steps the number of the picked place is gone, or 0 where it
// has stayed.
func (s *Solid) Gone() int {
	s.wayFollow()
	return s.way.gone
}

// Cycle is the way as a sound (basin.Voice).
func (s *Solid) Cycle() beampath.Cycle {
	s.wayFollow()
	return s.voice.Cycle()
}

const (
	wayLight  = 0.85
	wayLong   = 0.6 // of one longer than wayCrowd
	wayCrowd  = 40
	wayNote   = 0.8
	spotWide  = Extent * 0.02
	pointHue  = 0.5
	pointLit  = 2.6
	pointNear = 1.8 * spotWide
	pointFar  = 3.6 * spotWide
)

// Beam puts the way and the picked place in path. The solid lies under them.
func (s *Solid) Beam(path *beampath.Path) {
	s.wayFollow()
	path.Reset()
	places := s.way.places
	count := len(places)
	light := wayLight
	if count > wayCrowd {
		light = wayLong
	}
	level := &s.Listener.Level
	pieces := basin.WayPieces(count)
	for i := 1; i < count; i++ {
		a, b := places[i-1], places[i]
		hue := 1 - float64(i)/float64(count)
		for k := range pieces {
			lit := light + wayNote*basin.WayLevel(level, i, k, count)
			if k == 0 {
				path.Begin(a, hue, lit)
			}
			path.To(moved(a, beampath.Point{b[0] - a[0], b[1] - a[1], b[2] - a[2]}, float64(k+1)/float64(pieces)), hue, lit)
		}
	}
	for i := 1; i < count; i++ {
		path.Rest(places[i], 0.4*spotWide, 1-float64(i)/float64(count), light+0.4)
	}
	at := beampath.Point{}
	for i := range at {
		at[i] = Extent * min(max(s.Point[i], -1), 1)
	}
	path.Rest(at, spotWide, pointHue, pointLit)
	for axis := range at {
		for _, side := range [2]float64{-1, 1} {
			a, b := at, at
			a[axis] += side * pointNear
			b[axis] += side * pointFar
			path.Line(a, b, pointHue, pointLit)
		}
	}
}
