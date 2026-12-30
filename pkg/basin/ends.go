package basin

import (
	"cmp"
	"math"
	"math/bits"
	"slices"
	"time"
)

// EndKind is what sort of final pattern an End is.
type EndKind int

const (
	// EndRest is one place where nothing moves any more.
	EndRest EndKind = iota
	// EndCycle is a number of places gone round in turn.
	EndCycle
	// EndSet is a pattern that never comes back to a place exactly: a strange
	// attractor, or a closed line gone along at a pace of its own.
	EndSet
)

// End is a final pattern that was found.
type End struct {
	Kind EndKind
	// Places are the places of a rest or a cycle, a tick apart, or a run of a
	// set.
	Places []State

	near  float64 // how close to a place a point is sure to end in it, squared
	boxes boxes   // where a set goes
}

// What Settle says of a point that ends in none of Ends.List.
const (
	// EndNone is a point that has not settled in its time.
	EndNone = 255
	// EndGone is one that has gone far away for good.
	EndGone = 254
	// endMost is how many ends are told apart.
	endMost = 64
)

// Ends are a system's final patterns as far as they are known.
type Ends struct {
	List []End

	system *System
	law    Law
	unit   State // one over System.Size
	misses int   // how many Learns in a row found nothing
	sown   int   // how many places Seed has looked from
}

// NewEnds are the ends of system with its knobs at a and b, seen by the drive
// at slice. None is known yet.
func NewEnds(system *System, a, b, slice float64) *Ends {
	e := &Ends{system: system}
	if system.Plane != nil {
		return e // it has a law at every place
	}
	e.law = system.Law(system.A.At(a), system.B.At(b), system.Slice.At(slice))
	for i, s := range system.Size {
		if s > 0 {
			e.unit[i] = 1 / s
		}
	}
	return e
}

// apart is how far p is from q, squared, in the system's own sizes.
func (e *Ends) apart(p, q *State) float64 {
	a, b, c, d := (p[0]-q[0])*e.unit[0], (p[1]-q[1])*e.unit[1], (p[2]-q[2])*e.unit[2], (p[3]-q[3])*e.unit[3]
	return a*a + b*b + c*c + d*d
}

// gone reports whether v is too far off to come back.
func (e *Ends) gone(v *State) bool {
	far := 0.0
	for i := range v {
		far += v[i] * v[i] * e.unit[i] * e.unit[i]
	}
	return !(far < e.system.Far*e.system.Far)
}

// setStay is how many ticks in a row a point has to be where a set goes to be
// taken as one of its own.
const setStay = 40

// Settle runs v until it is in one of the ends, and says in which and after how
// many ticks. It may be called from several goroutines, but not beside Learn.
func (e *Ends) Settle(v *State) (end uint8, ticks float64) {
	if f, ok := e.law.(forced); ok {
		return f.settle(v)
	}
	var stay [endMost]uint8
	before := math.Inf(1)
	for tick := range e.system.Ticks {
		closest := math.Inf(1)
		for i := range e.List {
			end := &e.List[i]
			if end.Kind == EndSet {
				if !end.boxes.hold(v) {
					stay[i] = 0
					continue
				}
				stay[i]++
				if stay[i] == setStay {
					return uint8(i), float64(tick - setStay + 1) //nolint:gosec // at most endMost
				}
				continue
			}
			for k := range end.Places {
				d := e.apart(v, &end.Places[k]) / end.near
				if d < 1 {
					return uint8(i), float64(tick) - entered(before, d) //nolint:gosec // at most endMost
				}
				closest = min(closest, d)
			}
		}
		before = closest
		e.law.Tick(v)
		if e.gone(v) {
			return EndGone, float64(tick)
		}
	}
	return EndNone, float64(e.system.Ticks)
}

// entered is how much of the last tick was spent inside an end's nearness, going
// evenly from before to now of it, both squared.
func entered(before, now float64) float64 {
	if math.IsInf(before, 1) || before <= 1 || now <= 0 {
		return 0
	}
	return min(max(math.Log(now)/math.Log(now/before), 0), 1)
}

const (
	// periodMost is the longest cycle that is told from a set.
	periodMost = 64
	// periodMatch is how close a cycle has to come to where it was.
	periodMatch = 1e-5
	// periodDrift is how far on it may still move from there.
	periodDrift = 1e-2
	// learnMisses is after how many points that end in nothing new no more are
	// looked at.
	learnMisses = 12
)

// Learn looks at where v, which Settle left unsettled, goes on to, and reports
// whether that is an end not known before.
func (e *Ends) Learn(v State) bool {
	if e.misses >= learnMisses || len(e.List) >= endMost {
		return false
	}
	if at, found := e.rest(v); found {
		if end, found := e.held([]State{at}); found {
			return e.learned(end, true)
		}
	}
	for range 3 {
		if period := e.period(v); period > 0 {
			return e.learned(e.cycle(v, period))
		}
		for range e.system.Ticks / 4 {
			e.law.Tick(&v)
			if e.gone(&v) {
				return e.learned(End{}, false)
			}
		}
	}
	return e.learned(e.set(v))
}

func (e *Ends) learned(end End, found bool) bool {
	if !found {
		e.misses++
		return false
	}
	e.misses = 0
	e.List = append(e.List, end)
	return true
}

// period is after how many ticks v is back, or 0.
func (e *Ends) period(v State) int {
	from := v
	for p := 1; p <= periodMost; p++ {
		e.law.Tick(&v)
		if e.apart(&v, &from) < periodMatch*periodMatch {
			return p
		}
	}
	return 0
}

// cycle is the end of period ticks that v is at, if it holds what comes near it
// and is not known.
func (e *Ends) cycle(v State, period int) (End, bool) {
	from := v
	for range 200 {
		for range period {
			e.law.Tick(&v)
		}
	}
	if !(e.apart(&v, &from) < periodDrift*periodDrift) || e.period(v) != period {
		return End{}, false // it only went by slowly
	}
	var places []State
	for range period {
		places = append(places, v)
		e.law.Tick(&v)
	}
	return e.held(places)
}

// held is the rest or the cycle of places, if it is not known and holds what
// comes near it.
func (e *Ends) held(places []State) (End, bool) {
	v, out := places[0], End{Kind: EndRest, Places: places}
	if len(places) > 1 {
		out.Kind = EndCycle
	}
	for i := range e.List {
		if known := &e.List[i]; known.Kind != EndSet && e.beside(known, &v) {
			return End{}, false
		}
	}
	patience, drawing := e.patience(places)
	if !drawing {
		return End{}, false
	}
	for _, near := range [...]float64{0.3, 0.2, 0.12, 0.07, 0.04, 0.02, 0.01, 0.004, 0.001} {
		if e.draws(out.Places, near, patience) {
			out.near = near * near * 0.8
			return out, true
		}
	}
	return End{}, false
}

// patience is how many ticks a point beside places is given to close in on them,
// by how fast what is just beside them does, and whether that does at all.
func (e *Ends) patience(places []State) (ticks int, drawing bool) {
	var round matrix
	for i := range round {
		round[i][i] = 1
	}
	for _, p := range places {
		slope, _ := e.slope(p)
		round = slope.times(round)
	}
	const squarings = 14
	for range squarings {
		round = round.times(round)
	}
	left := max(round.most(), 1e-300)
	if left > 0.1 {
		return 0, false
	}
	const thirds, spare = 8, 30
	rounds := thirds*math.Log(3)*(1<<squarings)/-math.Log(left) + spare
	return int(rounds) * len(places), true
}

// draws reports whether points near away from places all close in on them.
func (e *Ends) draws(places []State, near float64, patience int) bool {
	for at := 0; at < len(places); at += max(len(places)/3, 1) {
		for _, way := range e.ways() {
			v := places[at]
			for axis := range v {
				v[axis] += near * way[axis]
			}
			if !e.closesIn(v, places, at, near, patience) {
				return false
			}
		}
	}
	return true
}

// ways are directions all around, 1 long in the system's sizes: along each
// coordinate and between them all.
func (e *Ends) ways() (out []State) {
	axes := 0
	for axis, size := range e.system.Size {
		if size > 0 {
			axes = axis + 1
			for _, s := range [2]float64{-size, size} {
				way := State{}
				way[axis] = s
				out = append(out, way)
			}
		}
	}
	for signs := range 1 << axes {
		if axes == len(State{}) && bits.OnesCount(uint(signs))%2 == 1 {
			continue // half of so many are enough
		}
		way := State{}
		for axis := range axes {
			way[axis] = e.system.Size[axis] / math.Sqrt(float64(axes)) * float64(2*(signs>>axis&1)-1)
		}
		out = append(out, way)
	}
	return out
}

// closesIn reports whether v, near away from the place at of places, comes to a
// third of that in time and never strays far on the way.
func (e *Ends) closesIn(v State, places []State, at int, near float64, patience int) bool {
	for range patience {
		at = (at + 1) % len(places)
		e.law.Tick(&v)
		switch d := e.apart(&v, &places[at]); {
		case d < near*near/9:
			return true
		case !(d < closeStray*closeStray*near*near):
			return false
		}
	}
	return false
}

const (
	// closeStray is how many times as far off as it began a point may go before
	// it closes in: what turns about an end does so on a long ellipse.
	closeStray = 40

	setTicks  = 12000 // how long a set is followed to see where it goes
	setShown  = 1500  // how many ticks of that are kept
	setShared = 0.5   // how much of one has to be in another for them to be one
	setNudge  = 1e-3  // how far beside a set it has to draw
	setPull   = 600   // how many ticks it is given for that, and then watched
)

// set is the set that v goes about, if it does for long and it is not known.
func (e *Ends) set(v State) (End, bool) {
	low, high := v, v
	for range setTicks / 4 {
		e.law.Tick(&v)
		if e.gone(&v) {
			return End{}, false
		}
		for i := range v {
			low[i], high[i] = min(low[i], v[i]), max(high[i], v[i])
		}
	}
	out := End{Kind: EndSet, boxes: newBoxes(e.system.Size, low, high)}
	shared := make([]int, len(e.List))
	mark := func(p State) { out.boxes.mark(&p) }
	for tick := range setTicks {
		if tick < setShown {
			out.Places = append(out.Places, v)
		}
		for i := range e.List {
			if known := &e.List[i]; known.Kind == EndSet {
				if known.boxes.hold(&v) {
					shared[i]++
				}
			} else if e.beside(known, &v) {
				return End{}, false
			}
		}
		e.law.Trace(&v, mark)
		if e.gone(&v) {
			return End{}, false
		}
	}
	for _, n := range shared {
		if float64(n) > setShared*setTicks {
			return End{}, false
		}
	}
	holds := e.pulls(&out, v)
	return out, holds
}

// pulls reports whether what is just beside v, a place of set, goes on to be in
// it. An orbit on a border goes about there for ever too, and holds nothing.
func (e *Ends) pulls(set *End, v State) bool {
	for _, side := range [2]float64{-1, 1} {
		p, held := v, 0
		for axis, size := range e.system.Size {
			p[axis] += side * float64(1+axis) * setNudge * size
		}
		for tick := range 2 * setPull {
			e.law.Tick(&p)
			if e.gone(&p) {
				return false
			}
			if tick >= setPull && set.boxes.hold(&p) {
				held++
			}
		}
		if float64(held) < setShared*setPull || e.period(p) > 0 {
			return false
		}
	}
	return true
}

// beside reports whether v is so near a place of a rest or a cycle that it ends
// in it.
func (e *Ends) beside(end *End, v *State) bool {
	for k := range end.Places {
		if e.apart(v, &end.Places[k]) < end.near {
			return true
		}
	}
	return false
}

// boxes are the small boxes a set goes through, of the box around all of it.
type boxes struct {
	low, per State // a corner, and boxes per unit
	across   [3]int
	marked   []uint64
}

// boxesAcross is how many boxes there are along each side.
const boxesAcross = 64

func newBoxes(size, low, high State) boxes {
	b := boxes{low: low, across: [3]int{1, 1, 1}}
	for i := range b.across {
		if size[i] == 0 {
			continue
		}
		wide := max(high[i]-low[i], 1e-6*size[i]) * 1.06
		b.low[i] = (low[i]+high[i])/2 - wide/2
		b.across[i] = boxesAcross
		b.per[i] = boxesAcross / wide
	}
	b.marked = make([]uint64, (b.across[0]*b.across[1]*b.across[2]+63)/64)
	return b
}

// box is the number of v's box, or -1 outside them all.
func (b *boxes) box(v *State) int {
	at := 0
	for i := range b.across {
		k := (v[i] - b.low[i]) * b.per[i]
		if !(k >= 0 && k < float64(b.across[i])) {
			return -1
		}
		at = at*b.across[i] + int(k)
	}
	return at
}

func (b *boxes) mark(v *State) {
	if i := b.box(v); i >= 0 {
		b.marked[i/64] |= 1 << (i % 64)
	}
}

func (b *boxes) hold(v *State) bool {
	i := b.box(v)
	return i >= 0 && b.marked[i/64]&(1<<(i%64)) != 0
}

// Order is the place of each of List in an order that does not depend on which was
// found first: round from the right, or from left to right.
func (e *Ends) Order() []int {
	mids := make([]State, len(e.List))
	for i, end := range e.List {
		for _, p := range end.Places {
			for k := range p {
				mids[i][k] += p[k] / float64(len(end.Places))
			}
		}
	}
	by := make([]int, len(e.List))
	for i := range by {
		by[i] = i
	}
	round := func(p State) float64 {
		a := math.Atan2(p[1], p[0]) / (2 * math.Pi)
		return a - math.Floor(a+1e-6)
	}
	slices.SortStableFunc(by, func(i, j int) int {
		if e.system.Round {
			return cmp.Compare(round(mids[i]), round(mids[j]))
		}
		return cmp.Or(cmp.Compare(mids[i][0], mids[j][0]), cmp.Compare(mids[i][1], mids[j][1]))
	})
	out := make([]int, len(by))
	for place, i := range by {
		out[i] = place
	}
	return out
}

// Seed looks for the ends from a few places all over v's map, once, for about as
// long as given at a time, and reports whether it has looked from them all.
func (e *Ends) Seed(v View, long time.Duration) bool {
	const count = seedAcross * seedAcross
	if e.system.open() {
		return true
	}
	for begin := time.Now(); e.sown < count && time.Since(begin) < long; {
		const k = 2.0 / seedAcross
		at := e.sown * seedStride % count
		e.sown++
		e.found(v.Start((float64(at%seedAcross)+0.5)*k-1, (float64(at/seedAcross)+0.5)*k-1), 0)
	}
	return e.sown == count
}

const (
	// seedAcross is how many places across Seed looks from, and seedStride how
	// far on the next one is.
	seedAcross = 4
	seedStride = 7
)
