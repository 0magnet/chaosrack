package attractor

import (
	"fmt"
	"math"

	"github.com/0magnet/pisano/pkg/pisano"
)

// The Turtle's walks that leave pisano's grid: at an ANGLE other than 90, with
// steps as long as their terms, or of a sequence that pisano has not got. The
// rules are pisano's, and at 90 degrees so are the walks.

// turtlePoint is a place on a walk, in steps. Y grows downward, as pisano's does.
type turtlePoint struct{ X, Y, Z float64 }

func turtlePointOf(p pisano.Pt3) turtlePoint {
	return turtlePoint{float64(p.X), float64(p.Y), float64(p.Z)}
}

func (a turtlePoint) dot(b turtlePoint) float64 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }

func (a turtlePoint) cross(b turtlePoint) turtlePoint {
	return turtlePoint{a.Y*b.Z - a.Z*b.Y, a.Z*b.X - a.X*b.Z, a.X*b.Y - a.Y*b.X}
}

// turtleSum is a times k and b times l.
func turtleSum(a turtlePoint, k float64, b turtlePoint, l float64) turtlePoint {
	return turtlePoint{a.X*k + b.X*l, a.Y*k + b.Y*l, a.Z*k + b.Z*l}
}

// turtleBounds are the least and the most of pts along each axis.
func turtleBounds(pts []turtlePoint) (lo, hi turtlePoint) {
	if len(pts) == 0 {
		return lo, hi
	}
	lo, hi = pts[0], pts[0]
	for _, p := range pts {
		lo = turtlePoint{min(lo.X, p.X), min(lo.Y, p.Y), min(lo.Z, p.Z)}
		hi = turtlePoint{max(hi.X, p.X), max(hi.Y, p.Y), max(hi.Z, p.Z)}
	}
	return lo, hi
}

// turtleStrides are WALK's positions: what a term says besides which way to
// turn.
var turtleStrides = []string{"steps of one", "as long as the term", "long, always right"}

const (
	turtleStrideOne = iota
	turtleStrideTerm
	turtleStrideSpiral
)

// turtleAngleSquare is ANGLE's default, and the turn of pisano's turtle.
const turtleAngleSquare = 90

// turtleFrame is which way the turtle faces, which way is up for it, and which
// way is right.
type turtleFrame struct{ h, u, r turtlePoint }

var turtleFrameStart = turtleFrame{turtlePoint{X: 1}, turtlePoint{Y: 1}, turtlePoint{Z: 1}}

// turned is f turned left, or right with left false, about its own up or, for a
// pitch, its own right.
func (f turtleFrame) turned(left, pitch bool, sin, cos float64) turtleFrame {
	switch {
	case pitch && !left, !pitch && left:
		sin = -sin
	}
	if pitch {
		return turtleFrame{turtleSum(f.h, cos, f.u, sin), turtleSum(f.u, cos, f.h, -sin), f.r}
	}
	return turtleFrame{turtleSum(f.h, cos, f.r, sin), f.u, turtleSum(f.r, cos, f.h, -sin)}
}

// squared is f with its axes made square to each other again, for a walk that
// never ends.
func (f turtleFrame) squared() turtleFrame {
	unit := func(a turtlePoint) turtlePoint { return turtleSum(a, 1/math.Sqrt(a.dot(a)), a, 0) }
	h := unit(f.h)
	u := unit(turtleSum(f.u, 1, h, -f.u.dot(h)))
	return turtleFrame{h, u, h.cross(u)}
}

// turtleMove is a step a walk made.
type turtleMove struct {
	from, to turtlePoint
	term     int
	pass     int
	heading  int
	index    int
}

// turtleFree is a turtle held mid-stride off the grid.
type turtleFree struct {
	terms   []int
	reading turtleReading
	stride  int
	angle   int // in whole degrees, for a turn of many to be exact
	solid   bool

	at    turtlePoint
	turns int // to the left less those to the right, in the plane
	frame turtleFrame
	i     int
	pass  int
	index int
	last  int // the note before, on the Keys
	moves int // of one round
	sweep int // the steps TINT age takes to go through its colors

	// there is the whole of a walk that has an end, which is walked back and
	// then there again: repeating its terms would draw what the sequence has not
	// got.
	there []turtleMove
	back  bool
}

// turtlePlayedSweep is how many notes TINT age goes through its colors in.
const turtlePlayedSweep = 48

func newTurtleFree(k turtleKey, reading turtleReading, terms []int, bounded bool) *turtleFree {
	f := &turtleFree{terms: terms, reading: reading, stride: k.stride, angle: k.angle, solid: k.dim >= 3, frame: turtleFrameStart, sweep: turtlePlayedSweep}
	for _, term := range terms {
		if (term != 0) != (reading == turtleReadsApart) {
			f.moves++
		}
	}
	if bounded || reading == turtleReadsKeys {
		return f
	}
	for range terms {
		if m, moved := f.take(); moved {
			f.there = append(f.there, m)
		}
	}
	f.i, f.pass, f.sweep = 0, 0, len(f.there)
	return f
}

// turtleDegrees are the sine and the cosine of whole degrees, exact at the
// quarters.
func turtleDegrees(d int) (sin, cos float64) {
	switch d = (d%360 + 360) % 360; d {
	case 0:
		return 0, 1
	case 90:
		return 1, 0
	case 180:
		return 0, -1
	case 270:
		return -1, 0
	}
	return math.Sincos(float64(d) * math.Pi / 180)
}

// step reads one term, next being the one after it, and reports whether the
// turtle moved.
func (f *turtleFree) step(term, next int) (m turtleMove, moved bool) {
	turns, long := term != 0, 1.0
	switch {
	case f.reading == turtleReadsApart:
		moved = !turns
	default:
		moved = turns
		if f.stride != turtleStrideOne {
			long = float64(term)
		}
	}
	if turns {
		left := term&1 != 0 && f.stride != turtleStrideSpiral || f.reading == turtleReadsApart
		if f.solid {
			sin, cos := turtleDegrees(f.angle)
			f.frame = f.frame.turned(left, next&1 != 0, sin, cos)
		} else if left {
			f.turns++
		} else {
			f.turns--
		}
	}
	if !moved {
		return m, false
	}
	m = turtleMove{from: f.at, term: term, pass: f.pass, index: f.index}
	way := f.frame.h
	if f.solid {
		m.heading = turtleHeading(way)
	} else {
		sin, cos := turtleDegrees(f.turns * f.angle)
		way = turtlePoint{X: cos, Y: -sin}
		round := 360 / turtleCommon(f.angle, 360)
		m.heading = (-f.turns%round + round) % round
	}
	f.at = turtleSum(f.at, 1, way, long)
	f.index++
	m.to = f.at
	return m, true
}

// turtleHeading numbers the six ways along the axes, and is the one nearest way.
func turtleHeading(way turtlePoint) int {
	best, most := 0, 0.0
	for i, v := range [6]float64{way.X, -way.X, way.Y, -way.Y, way.Z, -way.Z} {
		if v > most {
			best, most = i, v
		}
	}
	return best
}

func turtleCommon(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// take reads the next term of a round.
func (f *turtleFree) take() (turtleMove, bool) {
	m, moved := f.step(f.terms[f.i], f.terms[(f.i+1)%len(f.terms)])
	f.i++
	if f.i == len(f.terms) {
		f.i = 0
		f.pass++
		f.frame = f.frame.squared()
	}
	return m, moved
}

// next is the next step of the walk, if the next term makes one.
func (f *turtleFree) next() (turtleMove, bool) {
	if f.there == nil {
		if f.reading == turtleReadsKeys || len(f.terms) == 0 {
			return turtleMove{}, false
		}
		return f.take()
	}
	if len(f.there) == 0 {
		return turtleMove{}, false
	}
	m := f.there[f.i]
	if f.back {
		m = f.there[len(f.there)-1-f.i]
		m.from, m.to = m.to, m.from
	}
	m.pass, m.index = f.pass, f.pass*len(f.there)+f.i
	f.i++
	if f.i == len(f.there) {
		f.i, f.back = 0, !f.back
		f.pass++
	}
	return m, true
}

// turtleShape is what a walk does when its round is walked for ever.
type turtleShape struct {
	closed bool
	passes int         // to close
	turn   float64     // of one round, in degrees
	drift  turtlePoint // what one round moves it by along the line it goes along
	axis   turtlePoint // that line's way
	mid    turtlePoint // a place on the line it turns about
	turns  bool        // it turns about one, and is not only moved
}

func (s turtleShape) String() string {
	far := math.Sqrt(s.drift.dot(s.drift))
	switch {
	case s.closed:
		return fmt.Sprintf("closed after %d pass(es)", s.passes)
	case s.turns && far == 0:
		return fmt.Sprintf("never closes, turns %.4g° per pass", s.turn)
	case s.turns:
		return fmt.Sprintf("helical, turns %.4g° and advances %.4g per pass", s.turn, far)
	}
	return fmt.Sprintf("open, drifts %.4g per pass", far)
}

// turtleTermsKnown is how much of a sequence of our own is walked with CAP at 0:
// for paper folding and Thue-Morse a power of 2, and of 4, which is a whole curve.
const turtleTermsKnown = 1024

// periodOf is the round the knobs ask for of a sequence that pisano has.
func (k turtleKey) periodOf(seq turtleSequence) (pisano.Period, error) {
	if k.mod <= 0 {
		// Unreduced: which way each term turns, and not how large it is.
		return pisano.UnreducedPeriod(seq.build(k.mul))
	}
	terms := k.cap
	if terms <= 0 && seq.endless {
		terms = min(pisano.DefaultCap(k.mod), turtleCapMost)
	}
	return pisano.Compute(seq.build(k.mul), k.mod, terms), nil
}

// startFree starts a walk that pisano's turtle cannot take.
func (t *turtleWalk) startFree(seq turtleSequence) {
	k, terms, bounded := t.key, []int(nil), false
	head := seq.told
	switch {
	case seq.reading == turtleReadsKeys:
		t.free = newTurtleFree(k, seq.reading, nil, false)
		t.label = seq.told + " — each a step, as it is played"
		t.newTinter()
		t.lay(turtlePoint{}, 0)
		return
	case seq.term != nil:
		terms = make([]int, turtleTermsKnown)
		if k.cap > 0 {
			terms = make([]int, k.cap)
		}
		for i := range terms {
			if terms[i] = seq.term(i); k.mod > 0 {
				terms[i] %= k.mod
			}
		}
	default:
		p, err := k.periodOf(seq)
		if err != nil {
			t.label = "no unreduced period: " + err.Error()
			return
		}
		terms, bounded, head = p.Terms, p.Bounded, p.Seq
	}
	if k.mod > 0 {
		head += fmt.Sprintf(" mod %d", k.mod)
	}
	t.free = newTurtleFree(k, seq.reading, terms, bounded)
	if !bounded {
		t.closed, t.span = true, max(1, 2*len(t.free.there))
		t.label = fmt.Sprintf("%s, the first %d terms — walked there and back", head, len(terms))
		t.startFreeWalk(len(t.free.there))
		return
	}
	s := t.free.shapeOf()
	t.closed = s.closed
	t.label = fmt.Sprintf("%s, period %d — %s", head, len(terms), s)
	t.span = max(1, t.free.moves*max(s.passes, 1))
	t.free.sweep = t.span
	if !s.closed && t.free.moves > 0 {
		by := turtleSum(s.drift, 1/float64(t.free.moves), s.drift, 0)
		t.vel = by.narrow()
	}
	if t.free.solid && s.axis != (turtlePoint{}) {
		t.axisDir, t.axisSet = s.axis.narrow(), true
	}
	if s.turns {
		t.lock, t.lockSet = s.mid.narrow(), true
	}
	if t.closed {
		// Round once, or as much of it as there is room for.
		t.startFreeWalk(min(len(terms)*max(s.passes, 1), len(terms)+2*t.budget))
		return
	}
	t.startFreeWalk(0)
}

// startFreeWalk lays the place a walk starts from and its first n terms.
func (t *turtleWalk) startFreeWalk(n int) {
	t.newTinter()
	t.lay(turtlePoint{}, 0)
	t.advance(n)
}

// played says that the notes on the Keys are the terms.
func (t *turtleWalk) played() bool { return t.free != nil && t.free.reading == turtleReadsKeys }

// play walks the notes struck, by their MIDI numbers.
func (t *turtleWalk) play(notes []int) {
	if !t.played() || len(notes) == 0 {
		return
	}
	for _, note := range notes {
		if t.key.mod > 0 {
			if note %= t.key.mod; note == 0 {
				note = t.key.mod // a note of a tune is never left out
			}
		}
		// The next note is not known yet, so the last one says yaw or pitch.
		m, _ := t.free.step(note, t.free.last)
		t.free.last = note
		t.free.frame = t.free.frame.squared()
		t.lay(m.to, t.hue.tint(m))
	}
	t.settle()
}

func (a turtlePoint) narrow() [3]float32 {
	return [3]float32{float32(a.X), float32(a.Y), float32(a.Z)}
}

// turtlePassesMost is how many rounds a closed walk has at most: in the plane as
// many as a turn of whole degrees needs.
const turtlePassesMost = 360

// shapeOf is what the walk of one round comes to. In the plane it is exact, as
// the turn is in whole degrees. In space it is worked out from where one round
// leaves the turtle.
func (f *turtleFree) shapeOf() (s turtleShape) {
	one := turtleFree{terms: f.terms, reading: f.reading, stride: f.stride, angle: f.angle, solid: f.solid, frame: turtleFrameStart}
	length := 1.0
	for range f.terms {
		if m, moved := one.take(); moved {
			way := turtleSum(m.to, 1, m.from, -1)
			length += math.Sqrt(way.dot(way))
		}
	}
	near := 1e-9 * length
	if !f.solid {
		turn := (one.turns*f.angle%360 + 360) % 360
		s.turn = float64(turn)
		if turn == 0 {
			s.drift, s.passes = one.at, 1
			if s.closed = math.Hypot(one.at.X, one.at.Y) < near; s.closed {
				s.drift = turtlePoint{}
			}
			return s
		}
		s.closed, s.turns, s.passes = true, true, 360/turtleCommon(turn, 360)
		// Left is a turn against Y, which grows downward.
		half := -float64(turn) * math.Pi / 360
		s.mid = turtleSum(one.at, 0.5, turtlePoint{Z: 1}.cross(one.at), 0.5/math.Tan(half))
		return s
	}
	// The round is a turn about a line and a move along it. The columns of the
	// turn are where the three axes went.
	h, u, r := one.frame.h, one.frame.u, one.frame.r
	skew := turtlePoint{u.Z - r.Y, r.X - h.Z, h.Y - u.X}
	sin, cos := math.Sqrt(skew.dot(skew))/2, (h.X+u.Y+r.Z-1)/2
	turn := math.Atan2(sin, cos)
	s.turn = turn * 180 / math.Pi
	if turn < 1e-7 {
		s.passes, s.drift, s.axis = 1, one.at, one.at
		if s.closed = math.Sqrt(one.at.dot(one.at)) < near; s.closed {
			s.drift, s.axis = turtlePoint{}, turtlePoint{}
		}
		return s
	}
	axis := skew
	if sin < 1e-6 { // half a turn: the axis is what it leaves alone
		for _, c := range []turtlePoint{turtleSum(h, 1, turtlePoint{X: 1}, 1), turtleSum(u, 1, turtlePoint{Y: 1}, 1), turtleSum(r, 1, turtlePoint{Z: 1}, 1)} {
			if c.dot(c) > axis.dot(axis) {
				axis = c
			}
		}
	}
	axis = turtleSum(axis, 1/math.Sqrt(axis.dot(axis)), axis, 0)
	along := one.at.dot(axis)
	aside := turtleSum(one.at, 1, axis, -along)
	s.turns, s.axis = true, axis
	s.mid = turtleSum(aside, 0.5, axis.cross(aside), 0.5/math.Tan(turn/2))
	if math.Abs(along) > near {
		s.drift = turtleSum(axis, along, axis, 0)
		if along < 0 { // it is looked at along the way it goes
			s.axis = turtleSum(axis, -1, axis, 0)
		}
		return s
	}
	for k := 1; k <= turtlePassesMost; k++ {
		if part := float64(k) * turn / (2 * math.Pi); math.Abs(part-math.Round(part)) < 1e-7 {
			s.closed, s.passes = true, k
			break
		}
	}
	return s
}

// turtleTinter says what color each step of a turtleFree is, as pisano's Tinter
// does for its own walks.
type turtleTinter struct {
	mode pisano.TintMode
	span int
	seen map[turtlePiece]turtlePieceSeen
}

// turtlePiece is a piece of path, whichever way it is walked: its middle and
// its way, to a thousandth of a step.
type turtlePiece struct{ mid, way [3]int64 }

type turtlePieceSeen struct {
	ahead  bool
	color  int
	visits int
}

func newTurtleTinter(mode pisano.TintMode, span int) *turtleTinter {
	return &turtleTinter{mode: mode, span: max(span, 1), seen: map[turtlePiece]turtlePieceSeen{}}
}

func turtlePieceOf(m turtleMove) (p turtlePiece, ahead bool) {
	mid, way := turtleSum(m.from, 500, m.to, 500), turtleSum(m.to, 1000, m.from, -1000)
	fine := func(v turtlePoint) [3]int64 {
		return [3]int64{int64(math.Round(v.X)), int64(math.Round(v.Y)), int64(math.Round(v.Z))}
	}
	p = turtlePiece{fine(mid), fine(way)}
	for _, v := range p.way {
		if v != 0 {
			ahead = v > 0
			break
		}
	}
	if !ahead {
		for a := range p.way {
			p.way[a] = -p.way[a]
		}
	}
	return p, ahead
}

func (t *turtleTinter) tint(m turtleMove) int {
	color := 0
	switch t.mode {
	case pisano.TintPass:
		color = m.pass
	case pisano.TintStep, pisano.TintVisits:
		piece, ahead := turtlePieceOf(m)
		was, known := t.seen[piece]
		now := turtlePieceSeen{ahead: ahead, color: m.pass, visits: was.visits + 1}
		if known {
			now.color = was.color + 1
			if ahead != was.ahead {
				now.color = was.color - 1
			}
		}
		t.seen[piece] = now
		if color = now.color; t.mode == pisano.TintVisits {
			color = now.visits - 1
		}
	case pisano.TintHeading:
		color = m.heading
	case pisano.TintTurn:
		if m.term&1 == 0 {
			color = turtlePalette / 2
		}
	case pisano.TintTerm:
		color = m.term
	case pisano.TintAge:
		color = m.index * turtlePalette / t.span
	}
	return pisano.TintIndex(color, turtlePalette)
}
