package padic

import (
	"math"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

// The tree as one beam draws it, on an XY scope.
//
// A number is held as its digits in base the prime, and each digit pushes the
// beam its own way: the beam is at the sum of the pushes, as a ladder of
// resistors sums a counter's outputs. On the line digit k pushes by p to the k.
// On the tree it pushes in a direction of its own for each value, the less the
// larger k is, and up. Slide mixes the two sets of pushes.
//
// The digits are let in one after another from the first, and out again, which
// walks the tree along its branches: each is drawn there and back, and the
// beam is never blanked. It rests on each number when all its digits are in.

// treeSpread is how much less each digit pushes than the one before, across
// and up.
var treeSpread = map[int]struct{ across, up float64 }{
	2: {0.72, 0.86}, 3: {0.55, 0.72}, 5: {0.4, 0.6}, 7: {0.34, 0.55},
}

// push is where a digit's value sends the beam.
type push = beampath.Point

// pushes are each digit's, by its place from 0 and its value, at Slide and in
// as many dimensions as the tree has now.
func (t *Tree) pushes(p, levels int) [][]push {
	s := t.slid()
	spread := treeSpread[p]
	var wide, tall float64
	for k := range levels {
		wide += math.Pow(spread.across, float64(k))
		tall += math.Pow(spread.up, float64(k))
	}
	last := float64(max(Power(p, levels)-1, 1))
	out := make([][]push, levels)
	for k := range out {
		out[k] = make([]push, p)
		across := math.Pow(spread.across, float64(k)) / wide * Extent * 0.95
		up := math.Pow(spread.up, float64(k)) / tall * Extent * treeCrown * t.depth
		turn := float64(k) * 0.9
		if p == 2 {
			turn = float64(k) * math.Pi / 2 // the tree of H's
		}
		for d := range out[k] {
			sin, cos := math.Sincos(2*math.Pi*float64(d)/float64(p) + turn)
			line := float64(d) * float64(Power(p, k)) / last * 2 * Extent * 0.95
			out[k][d] = push{
				line*(1-s) + across*cos*s,
				(across*sin*(1-t.depth) + up) * s,
				across * sin * t.depth * s,
			}
		}
	}
	return out
}

// treeCrown is how high the tree is over its trunk, and treeTrunk how long
// that is, in Extents.
const (
	treeCrown = 1.35
	treeTrunk = 0.5
)

// walker is the beam on its way through the tree.
type walker struct {
	path    *beampath.Path
	slew    float64
	drive   beampath.Point // between the two lags
	at      beampath.Point
	started bool
}

// moveSteps is how many pieces a move of the beam is drawn in.
const moveSteps = 7

// move sends the beam toward to for one digit's time. It gets there as an
// amplifier does, through two lags: fast at first, and slower the nearer, so
// that it is brightest where it arrives. With no slew it goes straight there
// at one speed.
func (w *walker) move(to beampath.Point, age, light float64) {
	if !w.started {
		w.started, w.at, w.drive = true, to, to
		w.path.Begin(to, age, light)
		return
	}
	if w.slew <= 0 {
		w.path.To(to, age, light)
		w.at, w.drive = to, to
		return
	}
	whole := 0.0
	for i := range to {
		whole = math.Hypot(whole, to[i]-w.at[i])
	}
	stay := math.Exp(-1 / (moveSteps * 0.42 * w.slew))
	for range moveSteps {
		moved := 0.0
		for i := range to {
			w.drive[i] = to[i] + (w.drive[i]-to[i])*stay
			next := w.drive[i] + (w.at[i]-w.drive[i])*stay
			moved = math.Hypot(moved, next-w.at[i])
			w.at[i] = next
		}
		speed := moved * moveSteps / max(whole, 1e-6)
		w.path.To(w.at, age, light*min(1.35/(speed+0.35), 1.6))
	}
}

// Beam puts the tree now in path.
func (t *Tree) Beam(path *beampath.Path) {
	if t.depth < 0 {
		t.Advance(0)
	}
	path.Reset()
	p, levels, count := t.size()
	pushes, s := t.pushes(p, levels), t.slid()
	loudest := 0.0
	lit := make([][]float64, levels+1)
	for k := range lit {
		lit[k] = make([]float64, Power(p, k))
	}
	for n, l := range t.lit {
		loudest = max(loudest, l)
		for k := range lit {
			i := n % len(lit[k])
			lit[k][i] = max(lit[k][i], l)
		}
	}
	dim := 0.5 - 0.28*loudest
	origin := beampath.Point{-Extent * 0.95 * (1 - s), -Extent * (0.5*(1-s) + (treeCrown-treeTrunk)/2*s*t.depth)}
	w := walker{path: path, slew: min(max(t.Slew, 0), 1)}
	hue := func(k int) float64 { return 0.08 + 0.84*float64(k)/float64(levels) }
	light := func(k, n int) float64 { return dim + 1.1*lit[k][n] }
	root := origin
	root[1] -= Extent * treeTrunk * s * t.depth
	w.move(root, 0, light(0, 0))
	w.move(origin, hue(0), light(0, 0))
	spot := Extent * min(0.012, 0.22/math.Sqrt(float64(count)))
	t.tops = t.tops[:0]
	var climb func(k, n int, at beampath.Point)
	climb = func(k, n int, at beampath.Point) {
		if k == levels {
			t.rest(&w, n, at, p, levels, s, spot, dim)
			return
		}
		for d := range p {
			next, to := n+d*Power(p, k), at
			for i := range to {
				to[i] += pushes[k][d][i]
			}
			w.move(to, hue(k+1), light(k+1, next))
			climb(k+1, next, to)
			w.move(at, hue(k), light(k+1, next))
		}
	}
	climb(0, 0, origin)
	w.move(root, 0, light(0, 0))
	if t.Names {
		t.namesBeam(path, p, levels)
	}
}

// rest has the beam stand on number n, at a place. On the line it goes up
// there first, the higher the more often the prime divides n.
func (t *Tree) rest(w *walker, n int, at beampath.Point, p, levels int, s, spot, dim float64) {
	v, l := float64(Valuation(n, p, levels)), t.lit[n]
	hue := 0.92
	top := at
	if up := (1 - s) * (1 - s) * (0.12 + v) / (0.12 + float64(levels)); up > 0.01 {
		top[1] += up * Extent * 1.3
		hue -= 0.84 * v / float64(levels) * (1 - s)
	}
	w.move(top, hue, dim+0.2+l)
	w.path.Rest(w.at, spot*(0.8+0.5*v/float64(levels))*(1+1.3*l), hue, 0.95+0.65*l)
	t.tops = append(t.tops, numberTop{n, top})
	if top != at {
		w.move(at, hue, dim+l)
	}
}

// namesBeam writes the numbers sounding, or 0 and the powers of the prime.
func (t *Tree) namesBeam(path *beampath.Path, p, levels int) {
	heard := false
	for _, l := range t.lit {
		heard = heard || l > 0.3
	}
	for _, top := range t.tops {
		n, at := top.number, top.at
		power := n == 0 || Power(p, Valuation(n, p, levels)) == n
		if heard && t.lit[n] <= 0.3 || !heard && !power {
			continue
		}
		at[1] += Extent * 0.075
		path.Text(strconv.Itoa(n), at, beampath.Point{1}, beampath.Point{0, 1}, Extent*0.07, 0.92, 0.9)
	}
}

// numberTop is where the beam stood on a number.
type numberTop struct {
	number int
	at     beampath.Point
}
