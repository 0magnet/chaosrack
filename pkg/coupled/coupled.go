// Package coupled is two copies of one chaotic flow that listen to each other.
// Each is drawn toward the other in all three of its coordinates, by the
// strength K of the coupling:
//
//	a' = f(a) + K wa (b - a)
//	b' = (1+m) f(b) + K wb (a - b)
//
// with wa + wb = 1, so that K is what closes the gap whether one listens or
// both do. A gap too small to matter to either then grows as e' = (Df - K) e,
// where Df is the flow's own derivative. That is a gap in the flow alone, times
// exp(-Kt), so its rate is the flow's largest Lyapunov exponent less K: they
// fall into step where K passes the exponent.
//
// H. Fujisaka and T. Yamada, Stability theory of synchronized motion in
// coupled-oscillator systems, Prog. Theor. Phys. 69 (1983) 32-47, have this for
// coupled chaotic oscillators, and L. M. Pecora and T. L. Carroll,
// Synchronization in chaotic systems, Phys. Rev. Lett. 64 (1990) 821-824, for
// one that drives another.
package coupled

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/wander"
)

// Exponents are the largest Lyapunov exponents of wander.Flows, in their
// order, per unit of the equations' own time. TestThresholdIsTheExponent
// measures them again.
var Exponents = [...]float64{0.9056, 0.0714, 0.6785, 0.4387, 0.2364}

const (
	// CoupleMost is the end of the coupling's range, in Lyapunov exponents, so
	// that the point of falling into step is in the middle.
	CoupleMost = 2
	// MismatchLeast is the least the second runs faster than the first, in
	// percent. Two real circuits are never quite alike, and two copies that
	// were could never part again once they had met.
	MismatchLeast = 0.01
	// MismatchMost is the most, in percent.
	MismatchMost = 5

	// stepsPerTurn is how finely the paths are worked out at least.
	stepsPerTurn = 64
	// nudgeTurns is how long a nudge takes, in turns, so that it is not a jump.
	nudgeTurns = 1.0 / 8
	// strayMost is how far out of what the flow covers one of the two may be
	// before it is brought back to the other. A nudge can throw it out for good.
	strayMost = 1.6
	// headStart is how far on the second begins, in turns.
	headStart = 7.3
	// apartTurns is what the distance is averaged over, in turns.
	apartTurns = 1
)

// Settings are the two's knobs.
type Settings struct {
	Flow     int     // which of wander.Flows both run
	Couple   float64 // K, in the flow's Lyapunov exponents
	Mutual   bool    // both listen, and not the second alone
	Mismatch float64 // how much faster the second runs, in percent
	// Nudge pushes the second by as much as it changes, in half widths of the
	// attractor, or each half of that the other way when both listen.
	Nudge float64
}

// Pair is the two, running.
type Pair struct {
	set     Settings
	started bool
	at      [2][3]float64
	push    float64 // what is left of a nudge, in the flow's x
	apart   float64 // the mean square distance lately

	// was is what the two still have, where they are seen and heard, of where
	// they were before they were brought back or the flow was changed: at falling
	// shares of it, left, in the attractor's half widths on each axis.
	was  [2][3]float64
	left float64
}

// Set turns the knobs to s.
func (p *Pair) Set(s Settings) {
	s.Flow = min(max(s.Flow, 0), len(wander.Flows)-1)
	s.Mismatch = min(max(s.Mismatch, MismatchLeast), MismatchMost)
	s.Couple = min(max(s.Couple, 0), CoupleMost)
	was := p.set
	if !p.started {
		p.set = s
		p.begin()
		return
	}
	if was.Flow != s.Flow {
		p.move(func() { p.set = s; p.begin() })
		return
	}
	p.set = s
	if d := s.Nudge - was.Nudge; d != 0 {
		_, reach := p.flow().Covers()
		p.push += d * reach[0]
	}
}

func (p *Pair) flow() *wander.Flow { return &wander.Flows[p.set.Flow] }

// begin puts the two on the attractor, apart.
func (p *Pair) begin() {
	p.started, p.push, p.left = true, 0, 0
	start := p.flow().Start()
	p.at = [2][3]float64{start, start}
	couple := p.set.Couple
	p.set.Couple = 0
	first := p.at[0]
	p.Advance(headStart)
	p.at[0], p.set.Couple = first, couple
	p.apart = p.gap()
}

// Advance runs the two on by so many turns of the flow.
func (p *Pair) Advance(turns float64) {
	if !(turns > 0) {
		return
	}
	n := max(int(math.Ceil(turns*stepsPerTurn)), 1)
	for range n {
		p.step(turns / float64(n))
	}
}

// rates are how fast both are carried on, from at.
func (p *Pair) rates(at *[2][3]float64, k [2]float64) (d [2][3]float64) {
	f := p.flow()
	d[0], d[1] = f.Field(at[0]), f.Field(at[1])
	faster := 1 + p.set.Mismatch/100
	for i := range 3 {
		gap := at[1][i] - at[0][i]
		d[0][i] += float64(k[0] * gap)
		d[1][i] = float64(faster*d[1][i]) - float64(k[1]*gap)
	}
	return d
}

// step is both one step on, by Runge and Kutta's fourth order method.
func (p *Pair) step(turns float64) {
	h := turns * p.flow().Turn()
	k := [2]float64{0, p.set.Couple * Exponents[p.set.Flow]}
	if p.set.Mutual {
		k[0], k[1] = k[1]/2, k[1]/2
	}
	from := func(d *[2][3]float64, h float64) (to [2][3]float64) {
		for i := range to {
			for j := range to[i] {
				to[i][j] = p.at[i][j] + float64(h*d[i][j])
			}
		}
		return to
	}
	d1 := p.rates(&p.at, k)
	at := from(&d1, h/2)
	d2 := p.rates(&at, k)
	at = from(&d2, h/2)
	d3 := p.rates(&at, k)
	at = from(&d3, h)
	d4 := p.rates(&at, k)
	for i := range p.at {
		for j := range p.at[i] {
			p.at[i][j] += float64(h / 6 * (d1[i][j] + float64(2*d2[i][j]) + float64(2*d3[i][j]) + d4[i][j]))
		}
	}
	if p.push != 0 {
		now := p.push * -math.Expm1(-turns/nudgeTurns)
		if p.set.Mutual {
			now /= 2
			p.at[0][0] -= now
		}
		p.at[1][0] += now
		if p.push *= math.Exp(-turns / nudgeTurns); math.Abs(p.push) < 1e-9 {
			p.push = 0
		}
	}
	p.left *= math.Exp(-turns / nudgeTurns)
	for i := range p.at {
		if p.strayed(i) {
			p.back(i)
		}
	}
	p.apart += (p.gap() - p.apart) * -math.Expm1(-turns/apartTurns)
}

// move has change put the two elsewhere, and they are seen to go there.
func (p *Pair) move(change func()) {
	seen := p.seen()
	change()
	p.left, p.was = 0, [2][3]float64{}
	now := p.seen()
	for i := range seen {
		for j, x := range seen[i] {
			if !math.IsNaN(x) {
				p.was[i][j] = x - now[i][j]
			}
		}
	}
	p.left = 1
}

func (p *Pair) strayed(i int) bool {
	middle, reach := p.flow().Covers()
	for j, x := range p.at[i] {
		if !(math.Abs(x-middle[j]) <= strayMost*reach[j]) {
			return true
		}
	}
	return false
}

// back puts one that has run off where the other is, or both at the start.
func (p *Pair) back(i int) {
	if p.strayed(1 - i) {
		p.move(p.begin)
		return
	}
	p.move(func() { p.at[i], p.push = p.at[1-i], 0 })
}

// seen is where the two are seen and heard, about the attractor's middle and
// each axis from -1 to 1.
func (p *Pair) seen() (at [2][3]float64) {
	middle, reach := p.flow().Covers()
	for i := range at {
		for j := range at[i] {
			at[i][j] = (p.at[i][j]-middle[j])/reach[j] + float64(p.left*p.was[i][j])
		}
	}
	return at
}

// gap is the square of the distance between the two, in half widths of the
// attractor at its widest.
func (p *Pair) gap() (sum float64) {
	size := p.size()
	for j := range 3 {
		d := (p.at[1][j] - p.at[0][j]) / size
		sum += d * d
	}
	return sum
}

// size is half the attractor's width at its widest.
func (p *Pair) size() float64 {
	_, reach := p.flow().Covers()
	return max(reach[0], reach[1], reach[2])
}

// Apart is how far apart the two have been over the last turn, as a share of
// the attractor's width.
func (p *Pair) Apart() float64 { return math.Sqrt(p.apart) / 2 }

// Across is x of the first and of the second, each -1 to 1.
func (p *Pair) Across() (x1, x2 float64) {
	at := p.seen()
	return at[0][0], at[1][0]
}

// Places is where each of the two is, about the attractor's middle and with
// its widest from -1 to 1: x across and the flow's own way up.
func (p *Pair) Places() (places [2][3]float64) {
	f, size := p.flow(), p.size()
	_, reach := f.Covers()
	for i, at := range p.seen() {
		for j := range at {
			at[j] *= reach[j] / size
		}
		places[i] = [3]float64{at[0], at[f.Up()], at[3-f.Up()]}
	}
	return places
}
