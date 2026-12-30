package solidfractal

import (
	"image"
	"math"
	"runtime"
	"slices"
	"sync"
	"time"

	"github.com/0magnet/chaosrack/pkg/basin"
	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/harmony"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// Extent is the radius of the ball around the solid in the figure.
const Extent = 3.0

// Solid is a fractal at a panel's knobs, with a place picked on it and the way its
// number goes from there.
type Solid struct {
	Listener *harmony.Listener
	Shape    Shape
	// Point is the picked place, in radii of the ball.
	Point beampath.Point
	// Side is how many pixels across a picture has in the end, and SideCell one for
	// a cell of a Grid.
	Side, SideCell int
	// Frame is how many pixels across what is drawn is, where that is known: whole
	// pictures are no finer than twice that.
	Frame int
	// Budget is how long a frame may be at work on pictures.
	Budget time.Duration
	// Again has pictures be painted over the last ones, where none is read later.
	Again bool
	// Sight finds pixels of a picture elsewhere, on a graphics card, and reports
	// whether it does. Nil, and they are found here.
	Sight func(p *Picture) bool
	// SightSide is how many pixels across a picture is begun with there.
	SightSide func(s Shape) int
	// Prepare, if there is one, is called before the first picture is made.
	Prepare func(s *Solid)

	mu      sync.Mutex // on all that is below: a picture may be painted beside Surface
	view    View
	place   int
	places  map[int]*spotlight
	seen    map[int]bool // the places that have had their share of this frame
	spent   time.Duration
	frame   int
	changes int // of all places' pictures, so no two have the same number
	// refused is whether a place got nothing in this frame, and short whether one did
	// in the last.
	refused, short bool

	way   way
	voice basin.Voice
}

// spotlight is what is shown in one place: the model's own, or a Grid's cell.
type spotlight struct {
	shown  *Picture
	coming []*Picture // those asked for since, which a card is still at

	surface rasterview.Surface
	painted *Picture // what was painted last, as it was then
	at      int
	change  int
	idle    int // how many frames ago it was asked for
	served  int // in which frame it was given a new picture last
}

// NewSolid is a Solid that has heard nothing.
func NewSolid(s Shape) *Solid {
	return &Solid{
		Listener: harmony.NewListener(), Shape: s, Side: 256, SideCell: 192, Budget: 5 * time.Millisecond,
		view: ViewOf(beampath.Point{1}, beampath.Point{0, 0, 1}, 0), places: map[int]*spotlight{}, seen: map[int]bool{}, voice: basin.NewVoice(),
	}
}

// Hear takes the next samples of the signal, rate a second.
func (s *Solid) Hear(x []float32, rate int) { s.Listener.Hear(x, rate) }

// Press tells it which of the rack's keys are down (harmony.Listener).
func (s *Solid) Press(held, struck []int) { s.Listener.Press(held, struck) }

// Reach is how far the figure goes from its middle.
func (s *Solid) Reach() float64 { return Extent }

// Look says from where the next pictures are seen.
func (s *Solid) Look(v View) { s.view = v }

// CellAt says for which place they are, 0 for the model's own.
func (s *Solid) CellAt(place int) { s.place = place }

// Advance moves the notes' light and the sound's loudness on dt seconds.
func (s *Solid) Advance(dt float64) {
	s.wayFollow()
	s.voice.Advance(dt)
	if dt > 0 {
		s.mu.Lock()
		s.frameBegin()
		s.mu.Unlock()
		s.Listener.Advance(min(dt, 0.25))
	}
}

// placeIdle is after how many frames a place nobody asks for is given up.
const placeIdle = 120

// frameBegin gives every place a new share, and forgets those of a Grid that is gone.
func (s *Solid) frameBegin() {
	s.frame++
	s.short, s.refused = s.refused, false
	clear(s.seen)
	s.spent = 0
	for place, l := range s.places {
		l.idle++
		if l.idle > placeIdle {
			delete(s.places, place)
		}
	}
}

// yields reports whether l has to leave this frame to places that had none for longer.
func (s *Solid) yields(l *spotlight) bool {
	if s.short {
		for _, other := range s.places {
			if other.idle < 2 && other.served < l.served {
				return true
			}
		}
	}
	return false
}

// first is how many pixels across a picture is begun with that is made here.
const first = 32

// follow has the place's picture be of the knobs and the view, and works on it.
func (s *Solid) follow(l *spotlight) {
	of, side := Sighting{s.Shape, s.view}, s.Side
	if s.place > 0 {
		side = s.SideCell
	}
	began := time.Now()
	left := s.Budget - s.spent
	if s.Sight != nil && s.sightFollow(l, of, side) {
		return
	}
	if l.shown == nil || l.shown.Of != of || l.shown.sketch {
		if left <= 0 || s.yields(l) {
			s.refused = true
			return
		}
		var next *Picture
		if l.shown != nil && l.shown.Of.Shape == of.Shape {
			next = l.shown.Turned(of.View)
		}
		if next == nil {
			next = NewPicture(of, side, first)
		}
		l.shown, l.served = next, s.frame
	}
	// A turn alone may take the whole share, and what it uncovers has to be found.
	left = max(left-time.Since(began), s.Budget/4)
	if !l.shown.done && (s.spent < s.Budget || !l.shown.begun) {
		l.shown.Work(left)
	}
	s.spent += time.Since(began)
}

// sightMost is how many pictures the card may be behind.
const sightMost = 2

// sightFollow is follow where a card finds the pixels, and reports whether it does.
// While something moves each picture is as fine as the card makes at once. One as
// fine as they get is made beside it once all rests, and shown when it is whole.
func (s *Solid) sightFollow(l *spotlight, of Sighting, side int) bool {
	newest := l.shown
	if n := len(l.coming); n > 0 {
		newest = l.coming[n-1]
	}
	switch {
	case newest == nil || newest.Of != of:
		// Of those for another view only one that is on its way is worth waiting for.
		l.coming = slices.DeleteFunc(l.coming, func(p *Picture) bool { return !p.sketch || p.left > 0 })
		switch {
		case s.yields(l):
			s.refused = true
		case len(l.coming) < sightMost:
			next := NewPicture(of, min(s.SightSide(of.Shape), side), side)
			next.sketch = true
			l.coming = append(l.coming, next)
		}
	case newest == l.shown && l.shown.sketch:
		l.coming = append(l.coming, NewPicture(of, side, side))
	}
	for _, p := range l.coming {
		if !s.Sight(p) {
			return false
		}
		if p.sketch && p.left > 0 {
			s.refused = true
		} else if p.sketch && p.Of == of {
			l.served = s.frame
		}
	}
	for i := len(l.coming) - 1; i >= 0; i-- {
		if l.coming[i].begun {
			l.shown = l.coming[i]
			l.coming = append([]*Picture(nil), l.coming[i+1:]...)
			break
		}
	}
	return len(l.coming) > 0 || l.shown == nil || l.shown.done || s.Sight(l.shown)
}

// finish makes the picture for the place as fine as it gets, however long that
// takes.
func (s *Solid) finish(l *spotlight) {
	side := s.Side
	if s.Frame > 0 {
		side = min(side, max(2*s.Frame, 64))
	}
	// One made for a smaller frame is too coarse for this one.
	if of := (Sighting{s.Shape, s.view}); l.shown == nil || l.shown.Of != of || l.shown.Side < side {
		l.shown = NewPicture(of, side, side)
		l.shown.round(side, runtime.GOMAXPROCS(0) > 3) // four lines of sight a pixel, where that is quick
	}
	l.shown.Work(math.MaxInt64)
}

// Surface is the solid as it is seen now, on a sheet through its middle.
func (s *Solid) Surface() *rasterview.Surface {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Prepare != nil {
		s.Prepare(s)
		s.Prepare = nil
	}
	l := s.places[s.place]
	if l == nil {
		l = &spotlight{}
		s.places[s.place] = l
	}
	if s.seen[s.place] { // the next frame, though no time has gone by
		s.frameBegin()
	}
	s.seen[s.place], l.idle = true, 0
	if s.Budget == math.MaxInt64 {
		s.finish(l)
	} else {
		s.follow(l)
	}
	shown := l.shown
	if shown == nil {
		l.surface = rasterview.Surface{Verts: l.surface.Verts[:0], Faces: l.surface.Faces[:0], Clear: true, Place: s.place, Paint: func(rasterview.Gradient) (*image.RGBA, int) { return nothing, 0 }}
		return &l.surface
	}
	l.surface.Clear, l.surface.Place = true, s.place
	l.surface.Verts, l.surface.Faces = l.surface.Verts[:0], append(l.surface.Faces[:0], 0, 1, 2, 1, 3, 2)
	for _, c := range [4][2]float32{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
		p := shown.Of.View.Sheet(2*float64(c[0])-1, 2*float64(c[1])-1)
		l.surface.Verts = append(l.surface.Verts, Extent*float32(p[0]), Extent*float32(p[1]), Extent*float32(p[2]), c[0], c[1])
	}
	l.surface.Paint = func(g rasterview.Gradient) (*image.RGBA, int) {
		s.mu.Lock()
		defer s.mu.Unlock()
		pic, at := shown.Paint(g, s.Again)
		if l.painted != shown || l.at != at {
			l.painted, l.at = shown, at
			s.changes++
			l.change = s.changes
		}
		return pic, l.change
	}
	return &l.surface
}

// nothing is the picture of a solid that is not there yet.
var nothing = image.NewRGBA(image.Rect(0, 0, 1, 1))

// SpotSeen is the place in the figure that is seen at x, y of the sheet it was drawn on
// last, -1 to 1 each way, if one is.
func (s *Solid) SpotSeen(x, y float64) (at beampath.Point, seen bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	l := s.places[s.place]
	if l == nil || l.shown == nil {
		return at, false
	}
	at, seen = l.shown.Spot(x, y)
	for i := range at {
		at[i] *= Extent
	}
	return at, seen
}

// Under is the place of the solid, in radii of the ball, that is seen at sx, sy of
// the screen, where see puts the figure's points on it.
func (s *Solid) Under(see func(p [3]float64) (sx, sy, near float64), sx, sy float64) (picked beampath.Point, found bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Of several views the one that the screen shows.
	var shown *Picture
	best, at := math.Inf(-1), 0
	for place, other := range s.places {
		if other.shown == nil {
			continue
		}
		t := other.shown.Of.View.Toward
		_, _, front := see([3]float64{t[0], t[1], t[2]})
		_, _, behind := see([3]float64{-t[0], -t[1], -t[2]})
		if off := front - behind; off > best+1e-3 || off > best-1e-3 && place < at {
			best, shown = off, other.shown
			at = place
		}
	}
	if shown == nil {
		return picked, false
	}
	v := shown.Of.View
	on := func(x, y float64) (px, py float64) {
		p := v.Sheet(x, y)
		px, py, _ = see([3]float64{Extent * p[0], Extent * p[1], Extent * p[2]})
		return px, py
	}
	x, y := 0.0, 0.0
	for range 12 {
		const nudge = 0.02 // the page's view counts in single precision
		px, py := on(x, y)
		ax, ay := on(x+nudge, y)
		bx, by := on(x, y+nudge)
		ax, ay, bx, by = (ax-px)/nudge, (ay-py)/nudge, (bx-px)/nudge, (by-py)/nudge
		turn := ax*by - ay*bx
		if !(math.Abs(turn) > 1e-6) {
			return picked, false
		}
		dx, dy := ((sx-px)*by-(sy-py)*bx)/turn, ((sy-py)*ax-(sx-px)*ay)/turn
		x, y = x+dx, y+dy
		if math.Abs(dx)+math.Abs(dy) < 1e-4 {
			return shown.Spot(x, y)
		}
	}
	return picked, false
}
