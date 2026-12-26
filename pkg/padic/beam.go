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
// and up, in space. In the plane it is flatRatio.
var treeSpread = map[int]struct{ across, up float64 }{
	2: {0.78, 0.76}, 3: {0.62, 0.66}, 5: {0.45, 0.55}, 7: {0.38, 0.5},
}

// treeSag is how far the tree's height falls toward its edge, by the square of
// the way out, of the whole height: the crown is a dome, its outer branches lean
// out, and the numbers do not all stand at one height.
const treeSag = 0.62

// push is where a digit's value sends the beam: along the line, and on the tree
// before it is fitted to the picture.
type push struct {
	line float64
	tree beampath.Point
}

// pushes are each digit's, by its place from 0 and its value, in as many
// dimensions as the tree has now.
func (t *Tree) pushes(p, levels int) [][]push {
	spread := treeSpread[p]
	spread.across = flatRatio[p] + (spread.across-flatRatio[p])*t.depth
	last := float64(max(Power(p, levels)-1, 1))
	out := make([][]push, levels)
	for k := range out {
		out[k] = make([]push, p)
		across, up := math.Pow(spread.across, float64(k)), treeRise*math.Pow(spread.up, float64(k))*t.depth
		turn := float64(k) * (0.5 + 0.4*t.depth)
		if p == 2 {
			turn = float64(k) * math.Pi / 2 // the tree of H's
		}
		for d := range out[k] {
			sin, cos := math.Sincos(2*math.Pi*float64(d)/float64(p) + turn)
			out[k][d] = push{
				float64(d) * float64(Power(p, k)) / last,
				beampath.Point{across * cos, across*sin*(1-t.depth) + up, across * sin * t.depth},
			}
		}
	}
	return out
}

// treeRise is how far up the first digit pushes in space, of its way across,
// and treeTrunk how long the trunk is, of the crown's height.
const (
	treeRise  = 1.15
	treeTrunk = 0.2
)

// treeFit puts the tree in the picture.
type treeFit struct {
	slide, depth float64
	sag, wide    float64 // how much the crown sags, and how wide it is
	treeScale
}

// fit is the tree's, from where all its numbers are.
func (t *Tree) fit(pushes [][]push) treeFit {
	f := treeFit{slide: t.slid(), depth: t.depth}
	ends := []beampath.Point{{}}
	for _, digit := range pushes {
		next := make([]beampath.Point, 0, len(ends)*len(digit))
		for _, a := range ends {
			for _, d := range digit {
				next = append(next, beampath.Point{a[0] + d.tree[0], a[1] + d.tree[1], a[2] + d.tree[2]})
			}
		}
		ends = next
	}
	for _, a := range ends {
		f.wide = max(f.wide, math.Hypot(a[0], a[2]))
	}
	height := 0.0 // what the digits push up, beside their ways about
	for _, digit := range pushes {
		for _, d := range digit {
			height += d.tree[1] / float64(len(digit))
		}
	}
	f.sag = treeSag * height
	f.treeScale = t.beamed.Held(t.kind(), func() treeScale {
		var low, high, side float64
		for _, a := range ends {
			y := f.sagged(a)
			low, high = min(low, y), max(high, y)
			side = max(side, math.Abs(a[0]), math.Abs(a[2]))
		}
		low -= treeTrunk * height
		s := treeScale{middle: (low + high) / 2 * t.depth}
		tall := max(high-s.middle, s.middle-low, 1e-9)
		even := Extent * 0.95 / max(tall, side)
		s.k, s.up = min(Extent*0.95/side, 1.3*even), min(Extent*0.95/tall, 1.3*even)
		return s
	})
	return f
}

func (f *treeFit) sagged(a beampath.Point) float64 {
	return a[1] - f.sag*(a[0]*a[0]+a[2]*a[2])/max(f.wide*f.wide, 1e-9)
}

// at is where the beam is with the digits' pushes added up so.
func (f *treeFit) at(sum push) beampath.Point {
	s := f.slide
	return beampath.Point{
		(2*sum.line-1)*Extent*0.95*(1-s) + f.k*sum.tree[0]*s,
		-0.5*Extent*(1-s) + f.up*(f.sagged(sum.tree)-f.middle)*s,
		f.k * sum.tree[2] * s,
	}
}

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
		whole += (to[i] - w.at[i]) * (to[i] - w.at[i])
	}
	whole = math.Sqrt(whole)
	stay := math.Exp(-1 / (moveSteps * 0.42 * w.slew))
	for range moveSteps {
		moved := 0.0
		for i := range to {
			w.drive[i] = to[i] + (w.drive[i]-to[i])*stay
			next := w.drive[i] + (w.at[i]-w.drive[i])*stay
			moved += (next - w.at[i]) * (next - w.at[i])
			w.at[i] = next
		}
		speed := math.Sqrt(moved) * moveSteps / max(whole, 1e-6)
		w.path.To(w.at, age, light*min(1.35/(speed+0.35), 1.6))
	}
}

// The beam's light at rest, and while numbers sound.
const (
	restLight = 1.0
	underNote = 0.45
	noteLight = 1.9
)

// Beam puts the tree now in path.
func (t *Tree) Beam(path *beampath.Path) {
	if t.depth < 0 {
		t.Advance(0)
	}
	path.Reset()
	p, levels, count := t.size()
	pushes, s := t.pushes(p, levels), t.slid()
	fit := t.fit(pushes)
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
	dim := restLight + (underNote-restLight)*loudest
	w := walker{path: path, slew: min(max(t.Slew, 0), 1)}
	hue := func(k int) float64 { return 0.08 + 0.84*float64(k)/float64(levels) }
	light := func(k, n int) float64 { return dim + (noteLight-underNote)*lit[k][n] }
	origin := fit.at(push{})
	root := origin
	root[1] = origin[1] + (-Extent*0.95-origin[1])*s*t.depth
	if t.depth > 0.02 {
		w.move(root, 0, light(0, 0))
	}
	w.move(origin, hue(0), light(0, 0))
	spot := Extent * min(0.02, 0.3/math.Sqrt(float64(count)))
	t.tops = t.tops[:0]
	var climb func(k, n int, sum push)
	climb = func(k, n int, sum push) {
		at := fit.at(sum)
		if k == levels {
			t.rest(&w, n, at, p, levels, s, spot, dim)
			return
		}
		for d := range p {
			next, to := n+d*Power(p, k), sum
			to.line += pushes[k][d].line
			for i := range to.tree {
				to.tree[i] += pushes[k][d].tree[i]
			}
			w.move(fit.at(to), hue(k+1), light(k+1, next))
			climb(k+1, next, to)
			w.move(at, hue(k), light(k+1, next))
		}
	}
	climb(0, 0, push{})
	if t.depth > 0.02 {
		w.move(root, 0, light(0, 0))
	}
	if t.Names {
		t.namesBeam(path, p, levels, spot)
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
	w.move(top, hue, dim+l)
	w.path.Rest(w.at, spot*(0.7+0.8*v/float64(levels))*(1+0.9*l), hue, 0.75+0.75*dim+1.3*l)
	t.tops = append(t.tops, numberTop{n, top})
	if top != at {
		w.move(at, hue, dim+l)
	}
}

// namesBeam writes the numbers sounding and 0, and the powers of the prime as
// far as there is room.
func (t *Tree) namesBeam(path *beampath.Path, p, levels int, spot float64) {
	var labels []beampath.Label
	add := func(top numberTop, light float64, must bool) {
		labels = append(labels, beampath.Label{
			Text: strconv.Itoa(top.number), At: top.at, Room: spot * 1.6, High: Extent * 0.08, Hue: 0.92, Light: light, Must: must,
		})
	}
	for _, top := range t.tops {
		if t.lit[top.number] > 0.3 {
			add(top, 2.4, true)
		}
	}
	for k := levels; k >= 0; k-- { // Power(p, levels) stands for 0
		n := Power(p, k) % Power(p, levels)
		for _, top := range t.tops {
			if top.number == n && t.lit[n] <= 0.3 {
				add(top, 1.9, k == levels)
			}
		}
	}
	t.labels.Write(path, t.View, labels, Extent)
}

// numberTop is where the beam stood on a number.
type numberTop struct {
	number int
	at     beampath.Point
}
