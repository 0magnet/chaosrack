package dynamics

import (
	"math"
	"sort"
	"sync"
)

// The repeating loops hidden in a flow. A chaotic attractor is threaded by
// endlessly many closed orbits, every one of them unstable, so the flow
// passes close to each now and then and never stays. LoopsFind looks for the
// shortest: it follows the flow, notes where it came back near to where it
// was some turns before, and closes the gap by Newton's method.
//
// D. Viswanath, "Symbolic dynamics and periodic orbits of the Lorenz
// attractor", Nonlinearity 16, 1035 (2003), finds them for the Lorenz flow.

const (
	loopsMost      = 8   // loops of a flow that can be held
	loopTurnsMost  = 12  // turns a loop may take to close
	loopTurnSteps  = 160 // steps a turn, at least, unless the flow's own are longer
	loopNewtonMost = 14
	loopClosed     = 1e-9 // the gap left, as a share of the attractor's size
	loopFar        = 1e6
)

type state4 = [4]float64

// Loop is one closed orbit of a flow.
type Loop struct {
	Turns  int     // times round before it closes
	Period float64 // in the flow's own time
	// Growth is how many times a small distance from the loop grows in one
	// trip round it, the largest of its Floquet multipliers.
	Growth float64

	at       []state4  // evenly spaced in time, the last a step before the first
	along    []state4  // the flow there
	step     float64   // the time from one to the next
	ext      state4    // the attractor's size, 1 for a state that does not move
	per      state4    // one over ext
	stretch  []float64 // how fast the flow pulls neighbors apart at each at most
	speed    float64   // the root mean square speed round the loop
	cells    loopCells
	fine     []state4 // at, fines places to a sample and its start again (Ride)
	fines    int
	fineOnce sync.Once // whoever rides the loop first makes them
}

// Exponent is the rate at which a small distance from the loop grows.
func (l *Loop) Exponent() float64 { return math.Log(max(l.Growth, 1e-9)) / l.Period }

// At is the loop's point at time t.
func (l *Loop) At(t float64) [4]float64 {
	p := t / l.step
	p -= math.Floor(p/float64(len(l.at))) * float64(len(l.at))
	i := min(int(p), len(l.at)-1)
	return l.between(i, p-float64(i))
}

// loopFineLeast is how many places round a loop its table for reading has.
const loopFineLeast = 8192

// fineMake makes the table Ride reads.
func (l *Loop) fineMake() {
	l.fines = (loopFineLeast + len(l.at) - 1) / len(l.at)
	l.fine = make([]state4, 0, len(l.at)*l.fines+1)
	for i := range l.at {
		for k := range l.fines {
			l.fine = append(l.fine, l.between(i, float64(k)/float64(l.fines)))
		}
	}
	l.fine = append(l.fine, l.at[0])
}

// between is the point s of the way from sample i to the next, by the cubic
// that has the flow's direction at both.
func (l *Loop) between(i int, s float64) (p state4) {
	j := i + 1
	if j == len(l.at) {
		j = 0
	}
	a, b, da, db := &l.at[i], &l.at[j], &l.along[i], &l.along[j]
	r := 1 - s
	h0, h1 := (1+2*s)*r*r, (3-2*s)*s*s
	g0, g1 := s*r*r*l.step, -s*s*r*l.step
	for k := range p {
		p[k] = h0*a[k] + h1*b[k] + g0*da[k] + g1*db[k]
	}
	return p
}

// loopSearch is a flow being looked through.
type loopSearch struct {
	f     Deriv4
	h     float64
	dims  int
	ext   state4
	lo    state4
	hi    state4
	axis  int     // the coordinate whose rise through level counts a turn
	level float64 //
	turn  float64 // the usual time from one to the next
	cross []loopCrossing
}

type loopCrossing struct {
	at state4
	t  float64
}

func stateFar(v state4) bool {
	for _, c := range v {
		if !(math.Abs(c) < loopFar) {
			return true
		}
	}
	return false
}

// loopEffort is how long a flow is looked through.
type loopEffort struct {
	settle int  // steps before it is on its attractor
	looked int  // steps it is measured over
	turns  int  // and followed for
	tries  int  // near returns tried for each number of turns
	first  bool // the first loop closed will do, rather than the least unstable
}

var (
	// loopEffortWhole is for the table of loops (loopseeds.go), made once.
	loopEffortWhole = loopEffort{settle: 12000, looked: 24000, turns: 1600, tries: 14}
	// loopEffortQuick is for a rack that waits for the answer.
	loopEffortQuick = loopEffort{settle: 6000, looked: 8000, turns: 400, tries: 8, first: true}
)

// loopsFind is the shortest loops of the field f started at ic, one for each
// number of turns that has any, fewest turns first. The same flow gives the
// same loops every time.
func loopsFind(f Deriv4, step float64, ic state4, settle float64) (*loopSearch, []*Loop) {
	q := &loopSearch{f: f, h: step, axis: -1}
	e := loopEffortWhole
	e.settle = max(e.settle, int(settle/step))
	if !(step > 0) || !q.follow(ic, e) {
		return nil, nil
	}
	var out []*Loop
	for n := 1; n <= loopTurnsMost; n++ {
		if l := q.closing(n, e); l != nil {
			out = append(out, l)
		}
	}
	return q, out
}

// loopNear is the loop of s that Newton's method reaches from a point and a
// period close to its own, or nil when it lands anywhere else.
func loopNear(f Deriv4, s flowLoops, seed loopSeed, at state4, period float64) *Loop {
	inf := math.Inf(1)
	q := &loopSearch{
		f: f, h: s.step, axis: s.axis, level: at[s.axis], ext: s.ext, dims: s.dims(),
		lo: state4{-inf, -inf, -inf, -inf}, hi: state4{inf, inf, inf, inf},
	}
	l := q.close(at, period)
	if l == nil || l.Turns != seed.turns || q.gap(l.at[0], at) > 0.35 {
		return nil
	}
	return l
}

// loopSearched is the loop of s with as many turns as seed, looked for by
// following the flow from ic, or nil.
func loopSearched(f Deriv4, s flowLoops, seed loopSeed, ic state4) *Loop {
	q := &loopSearch{f: f, h: s.step, axis: s.axis}
	if !q.follow(ic, loopEffortQuick) {
		return nil
	}
	return q.closing(seed.turns, loopEffortQuick)
}

func (s flowLoops) dims() int {
	if s.ext[3] == 1 {
		return 3
	}
	return 4
}

// follow runs the flow, measures it, and notes every turn.
func (q *loopSearch) follow(at state4, e loopEffort) bool {
	h := q.h
	for range e.settle {
		if at = RK4x4(q.f, h, at); stateFar(at) {
			return false
		}
	}
	run := make([]state4, e.looked)
	for i := range run {
		if at = RK4x4(q.f, h, at); stateFar(at) {
			return false
		}
		run[i] = at
	}
	if !q.section(run) {
		return false
	}
	// A flow whose own step is far finer than a turn is followed in longer
	// ones, though not much longer: many go round slowly and then dash.
	if long := min(q.turn/loopTurnSteps, 4*h); long > h && !e.first {
		h = long
		q.h = h
	}
	was, t := at, 0.0
	for steps := int(float64(e.turns) * q.turn / h); steps > 0; steps-- {
		if at = RK4x4(q.f, h, was); stateFar(at) {
			return false
		}
		if a, b := was[q.axis]-q.level, at[q.axis]-q.level; a < 0 && b >= 0 {
			s := a / (a - b)
			q.cross = append(q.cross, loopCrossing{RK4x4(q.f, s*h, was), t + s*h})
		}
		was, t = at, t+h
	}
	return len(q.cross) > 2
}

// section takes the coordinate that rises through its middle most regularly
// as the one that counts turns, and measures the attractor.
func (q *loopSearch) section(run []state4) bool {
	q.lo, q.hi = run[0], run[0]
	var mean state4
	for _, v := range run {
		for k, c := range v {
			q.lo[k], q.hi[k] = min(q.lo[k], c), max(q.hi[k], c)
			mean[k] += c / float64(len(run))
		}
	}
	size := 0.0
	for k := range q.ext {
		q.ext[k] = q.hi[k] - q.lo[k]
		size = max(size, q.ext[k])
	}
	if size < 1e-6 {
		return false
	}
	q.dims = 4
	if q.ext[3] == 0 {
		q.dims = 3
	}
	fixed := q.axis
	best := math.Inf(1)
	for k := range q.dims {
		if fixed >= 0 && k != fixed {
			continue // the table of loops says which
		}
		var n, sum, sq float64
		last := -1
		for i := 1; i < len(run); i++ {
			if run[i-1][k] < mean[k] && run[i][k] >= mean[k] {
				if last >= 0 {
					d := float64(i - last)
					n, sum, sq = n+1, sum+d, sq+d*d
				}
				last = i
			}
		}
		if n < 3 {
			continue
		}
		m := sum / n
		if uneven := math.Sqrt(max(sq/n-m*m, 0)) / m; uneven < best-1e-9 {
			best, q.axis, q.level, q.turn = uneven, k, mean[k], m*q.h
		}
	}
	for k := range q.ext {
		if q.ext[k] == 0 {
			q.ext[k] = 1
		}
	}
	return !math.IsInf(best, 1)
}

func (q *loopSearch) gap(a, b state4) float64 {
	sum := 0.0
	for k := range q.dims {
		d := (a[k] - b[k]) / q.ext[k]
		sum += d * d
	}
	return math.Sqrt(sum)
}

// closing is the least unstable loop of n turns found, or nil.
func (q *loopSearch) closing(n int, e loopEffort) *Loop {
	type near struct {
		i   int
		gap float64
	}
	all := make([]near, 0, len(q.cross))
	for i := range max(len(q.cross)-n, 0) {
		all = append(all, near{i, q.gap(q.cross[i].at, q.cross[i+n].at)})
	}
	sort.Slice(all, func(a, b int) bool {
		if all[a].gap != all[b].gap {
			return all[a].gap < all[b].gap
		}
		return all[a].i < all[b].i
	})
	var best *Loop
	for _, c := range all[:min(e.tries, len(all))] {
		if c.gap > 0.2 {
			break
		}
		a := q.cross[c.i]
		l := q.close(a.at, q.cross[c.i+n].t-a.t)
		if l != nil && l.Turns == n && (best == nil || l.Growth < best.Growth*0.999) {
			best = l
			if e.first {
				break
			}
		}
	}
	return best
}

// flow is where v is after time t, in whole steps of about q.h.
func (q *loopSearch) flow(v state4, t float64) state4 {
	n := max(int(math.Ceil(t/q.h)), 1)
	h := t / float64(n)
	for range n {
		v = RK4x4(q.f, h, v)
	}
	return v
}

// close turns a near return into a loop: Newton's method on the point and the
// period together, the point kept on the section.
func (q *loopSearch) close(at state4, t float64) *Loop {
	d := q.dims
	var spread [4][4]float64
	from := t
	for range loopNewtonMost {
		// Before the flow is run for it: a poor step can ask for a million turns.
		if !(t >= from/2 && t <= from*2) {
			return nil
		}
		end := q.flow(at, t)
		if stateFar(end) {
			return nil
		}
		gap := q.gap(end, at)
		for k := range d {
			by := 1e-6 * q.ext[k]
			up, down := at, at
			up[k] += by
			down[k] -= by
			u, w := q.flow(up, t), q.flow(down, t)
			for r := range d {
				spread[r][k] = (u[r] - w[r]) / (2 * by)
			}
		}
		if gap < loopClosed {
			return q.sampled(at, t, spread)
		}
		dx, dy, dz, dw := q.f(end[0], end[1], end[2], end[3])
		v := state4{dx, dy, dz, dw}
		var m [5][6]float64
		for r := range d {
			for k := range d {
				m[r][k] = spread[r][k]
			}
			m[r][r]--
			m[r][d] = v[r]
			m[r][d+1] = at[r] - end[r]
		}
		m[d][q.axis] = 1
		if !solve(&m, d+1) {
			return nil
		}
		// A long first stride leaves the attractor: no more than a tenth of it.
		stride := 0.0
		for k := range d {
			stride = max(stride, math.Abs(m[k][d+1])/q.ext[k])
		}
		scale := min(1, 0.1/max(stride, 1e-12))
		for k := range d {
			at[k] += scale * m[k][d+1]
		}
		t += scale * m[d][d+1]
	}
	return nil
}

// solve is Gauss's elimination on the n rows of m, the answers left in its
// column n.
func solve(m *[5][6]float64, n int) bool {
	for c := range n {
		p := c
		for r := c + 1; r < n; r++ {
			if math.Abs(m[r][c]) > math.Abs(m[p][c]) {
				p = r
			}
		}
		m[c], m[p] = m[p], m[c]
		if !(math.Abs(m[c][c]) > 1e-13) {
			return false
		}
		for r := range n {
			if r == c {
				continue
			}
			by := m[r][c] / m[c][c]
			for k := c; k <= n; k++ {
				m[r][k] -= by * m[c][k]
			}
		}
	}
	for r := range n {
		m[r][n] /= m[r][r]
	}
	return true
}

// sampled is the loop through at of period t, or nil for a rest point or
// anything off the attractor.
func (q *loopSearch) sampled(at state4, t float64, spread [4][4]float64) *Loop {
	n := max(int(math.Ceil(t/q.h)), 24)
	l := &Loop{Period: t, step: t / float64(n), ext: q.ext}
	v := at
	for i := range n {
		dx, dy, dz, dw := q.f(v[0], v[1], v[2], v[3])
		l.at = append(l.at, v)
		l.along = append(l.along, state4{dx, dy, dz, dw})
		l.speed += (dx*dx + dy*dy + dz*dz + dw*dw) / float64(n)
		for k := range q.dims {
			if room := 0.1 * q.ext[k]; v[k] < q.lo[k]-room || v[k] > q.hi[k]+room {
				return nil
			}
		}
		was := v
		v = RK4x4(q.f, l.step, v)
		if i > 0 && i < n-1 && was[q.axis] < q.level && v[q.axis] >= q.level || i == n-1 {
			l.Turns++
			// Through its start early, it is a shorter loop gone round again.
			if a, b := was[q.axis]-q.level, v[q.axis]-q.level; i < n-1 {
				if q.gap(RK4x4(q.f, a/(a-b)*l.step, was), at) < 1e-3 {
					return nil
				}
			}
		}
	}
	l.speed = math.Sqrt(l.speed)
	size := 0.0
	for k := range q.dims {
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, p := range l.at {
			lo, hi = min(lo, p[k]), max(hi, p[k])
		}
		size = max(size, (hi-lo)/q.ext[k])
	}
	if size < 0.02 {
		return nil
	}
	l.Growth = growth(spread, q.dims)
	for k := range l.per {
		l.per[k] = 1 / l.ext[k]
	}
	l.stretch = l.stretchings(q.f, q.dims)
	l.cells.fill(l)
	return l
}

// growth is the largest multiplier of m, by squaring it: |mᴺ|^(1/N).
func growth(m [4][4]float64, d int) float64 {
	logs := 0.0
	n := 1.0
	for range 12 {
		big := 0.0
		for r := range d {
			for c := range d {
				big = max(big, math.Abs(m[r][c]))
			}
		}
		if !(big > 0) {
			return 0
		}
		logs += math.Log(big) / n
		var sq [4][4]float64
		for r := range d {
			for c := range d {
				for k := range d {
					sq[r][c] += m[r][k] / big * m[k][c] / big
				}
			}
		}
		m = sq
		n *= 2
	}
	return math.Exp(logs)
}
