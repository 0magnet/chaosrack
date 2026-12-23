package padic

import (
	"math"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/acoustics"
	"github.com/0magnet/chaosrack/pkg/beadmesh"
	"github.com/0magnet/chaosrack/pkg/harmony"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// Tree is the whole numbers from 0 up sliding between the ordinary line and
// the tree of a prime, with the numbers of the notes sounding lit.
type Tree struct {
	Listener *harmony.Listener
	Prime    int
	Slide    float64 // 0 the line, 1 the tree
	Levels   int     // how many times the tree branches
	Solid    bool    // in three dimensions
	Move     float64 // how fast it slides by itself, 0 to 1
	Turn     float64 // degrees a second
	Names    bool

	clock, swing, yaw float64
	depth             float64 // 0 flat to 1 solid, on the way to Solid
	lit               []float64
	mesh              beadmesh.Mesh

	spots [][2]float64 // where names stand, so that none covers another
}

// frame is a branch's direction, and one across it.
type frame struct{ along, across beadmesh.Point }

// Extent is the model's size, half the side of the square it fills.
const Extent = 3.0

// levelsMax is how many times a prime's tree branches at most, to keep the
// numbers under about 350.
var levelsMax = map[int]int{2: 8, 3: 5, 5: 3, 7: 3}

// NewTree is a Tree that has heard nothing.
func NewTree() *Tree {
	return &Tree{Listener: harmony.NewListener(), Prime: 2, Slide: 1, Levels: 7, Solid: true, Move: 0.3, Turn: 12, Names: true, depth: -1}
}

// Hear takes the next samples of the signal, rate a second.
func (t *Tree) Hear(x []float32, rate int) { t.Listener.Hear(x, rate) }

// Reach is how far the figure goes from its middle.
func (t *Tree) Reach() float64 { return Extent }

// size is the tree's prime and levels, and how many numbers it has.
func (t *Tree) size() (p, levels, count int) {
	p = t.Prime
	if _, ok := levelsMax[p]; !ok {
		p = 2
	}
	levels = min(max(t.Levels, 1), levelsMax[p])
	return p, levels, Power(p, levels)
}

// Advance moves the tree on dt seconds.
func (t *Tree) Advance(dt float64) {
	to := 0.0
	if t.Solid {
		to = 1
	}
	if t.depth < 0 {
		t.depth = to
	}
	_, _, count := t.size()
	if len(t.lit) != count {
		t.lit = make([]float64, count)
	}
	if dt <= 0 {
		return
	}
	dt = min(dt, 0.25)
	t.Listener.Advance(dt)
	t.clock += dt
	t.swing += dt * min(max(t.Move, 0), 1)
	t.yaw = math.Remainder(t.yaw+dt*t.Turn*math.Pi/180, 2*math.Pi)
	t.depth += (to - t.depth) * (1 - math.Exp(-dt/0.25))
	for n := range t.lit {
		t.lit[n] *= math.Exp(-dt / 0.12)
	}
	for k, level := range t.Listener.Keys {
		if n := KeyNumber(acoustics.NoteLow + k); level > 0 {
			// A number past the last one lies on the twig of its remainder.
			t.lit[n%count] = max(t.lit[n%count], level)
		}
	}
}

// slid is how far toward the tree the numbers are now. Moving by itself it
// goes from SLIDE to the line and back, and stays longest at SLIDE.
func (t *Tree) slid() float64 {
	s := min(max(t.Slide, 0), 1)
	if t.Move <= 0 {
		return s
	}
	const period = 7 // seconds, at MOVE 1
	swing := 0.72 + 0.95*math.Cos(2*math.Pi*t.swing/period)
	return s * ease(swing)
}

func ease(x float64) float64 {
	x = min(max(x, 0), 1)
	return x * x * (3 - 2*x)
}

func mix(a, b beadmesh.Point, k float64) beadmesh.Point {
	return beadmesh.Point{a[0] + (b[0]-a[0])*k, a[1] + (b[1]-a[1])*k, a[2] + (b[2]-a[2])*k}
}

// flatRatio is how much shorter each level's branches are in the plane: short
// enough that the twigs of one branch keep clear of the next one's.
var flatRatio = map[int]float64{2: 0.69, 3: 0.52, 5: 0.37, 7: 0.31}

// The branches in space: how far each leans from the one before, and how much
// shorter it is.
var solidShape = map[int]struct{ lean, ratio float64 }{
	2: {0.56, 0.84}, 3: {0.62, 0.74}, 5: {0.78, 0.6}, 7: {0.85, 0.56},
}

// grow works out where each branch ends at this moment, the tree swaying.
func (t *Tree) grow(p, levels int) (flat, solid [][]beadmesh.Point) {
	flat, solid = make([][]beadmesh.Point, levels+1), make([][]beadmesh.Point, levels+1)
	frames := []frame{{along: beadmesh.Point{0, 1, 0}, across: beadmesh.Point{1, 0, 0}}}
	flat[0], solid[0] = []beadmesh.Point{{}}, []beadmesh.Point{{}}
	step, reach := 1.0, 1.0
	lean := solidShape[p].lean + 0.05*math.Sin(t.clock*0.6)
	for k := 1; k <= levels; k++ {
		before, count := Power(p, k-1), Power(p, k)
		flat[k], solid[k] = make([]beadmesh.Point, count), make([]beadmesh.Point, count)
		next := make([]frame, count)
		// In the plane 2's branches go across and then up, so that its tree is
		// made of H's. The others turn a little at each level.
		turnFlat := float64(k-1) * 0.5
		turnSolid := 0.4 * float64(k-1)
		if p == 2 {
			turnFlat, turnSolid = float64(k-1)*math.Pi/2, math.Pi/2
		}
		turnFlat += 0.07 * math.Sin(t.clock*0.5+float64(k)*0.8)
		for n := range count {
			from, digit := n%before, float64(n/before)
			sin, cos := math.Sincos(2*math.Pi*digit/float64(p) + turnFlat)
			a := flat[k-1][from]
			flat[k][n] = beadmesh.Point{a[0] + step*cos, a[1] + step*sin, 0}

			f := frames[from]
			sin, cos = math.Sincos(2*math.Pi*digit/float64(p) + turnSolid)
			third := cross(f.along, f.across)
			var out frame
			sinLean, cosLean := math.Sincos(lean)
			for i := range 3 {
				side := cos*f.across[i] + sin*third[i]
				out.along[i] = cosLean*f.along[i] + sinLean*side
				out.across[i] = cosLean*side - sinLean*f.along[i]
			}
			next[n] = out
			b := solid[k-1][from]
			for i := range 3 {
				solid[k][n][i] = b[i] + reach*out.along[i]
			}
		}
		frames = next
		step *= flatRatio[p]
		reach *= solidShape[p].ratio
	}
	return flat, solid
}

func cross(a, b beadmesh.Point) beadmesh.Point {
	return beadmesh.Point{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

// fitted scales the levels to the model's size: the flat tree about its root,
// the solid one about its middle, its trunk on the axis it turns on.
func fitted(levels [][]beadmesh.Point, solid bool) {
	var low, high, wide float64
	for _, level := range levels {
		for _, a := range level {
			low, high = min(low, a[1]), max(high, a[1])
			if solid {
				wide = max(wide, math.Hypot(a[0], a[2]))
			} else {
				wide = max(wide, math.Abs(a[0]))
			}
		}
	}
	middle := 0.0
	tall := max(high, -low)
	if solid {
		low -= trunk
		middle, tall = (low+high)/2, (high-low)/2
	}
	even := Extent * 0.97 / max(tall, wide)
	// A tree is wider than it is tall or the other way about: let it fill both.
	k, up := min(Extent*0.97/wide, 1.25*even), min(Extent*0.97/tall, 1.25*even)
	for _, level := range levels {
		for i, a := range level {
			level[i] = beadmesh.Point{a[0] * k, (a[1] - middle) * up, a[2] * k}
		}
	}
}

// trunk is the length of the solid tree's trunk, of its first branches' 1.
const trunk = 0.55

// Surface is the tree now.
func (t *Tree) Surface() *rasterview.Surface {
	if t.depth < 0 {
		t.Advance(0)
	}
	m := &t.mesh
	m.Reset()
	p, levels, count := t.size()
	flat, solid := t.grow(p, levels)
	fitted(flat, false)
	fitted(solid, true)
	slid := t.slid()
	yaw := t.yaw * t.depth
	pitch := 0.22 * t.depth
	// at is where number n's branch of level k ends.
	line := func(n int) beadmesh.Point {
		return beadmesh.Point{(2*float64(n)/float64(max(count-1, 1)) - 1) * Extent * 0.95, -Extent * 0.75, 0}
	}
	places := make([][]beadmesh.Point, levels+1)
	for k := range places {
		places[k] = make([]beadmesh.Point, len(flat[k]))
		for n := range places[k] {
			own := ease(slid*1.35 - 0.35*float64(n)/float64(count))
			tree := mix(flat[k][n], solid[k][n], t.depth)
			tree = beadmesh.Turned(tree, yaw, pitch)
			places[k][n] = mix(line(n), tree, own)
		}
	}
	bark := ease(slid * 1.6) // how much of the branches there is
	thick := func(k int) float64 {
		return Extent * 0.026 * math.Pow(0.72, float64(k)) * (1 + 0.6*t.depth) * bark
	}
	thinnest := Extent * 0.0028 * bark
	hue := func(k int) float64 { return 0.12 + 0.78*float64(k)/float64(levels) }

	// path is how lit each branch is by the numbers at its end.
	path := make([][]float64, levels+1)
	for k := range path {
		path[k] = make([]float64, len(places[k]))
	}
	for n, lit := range t.lit {
		for k := levels; k >= 0 && lit > 0.01; k-- {
			at := n % Power(p, k)
			path[k][at] = max(path[k][at], lit)
		}
	}
	// A pulse runs up from the root, a level at a time.
	pulse := func(k float64) float64 {
		x := math.Mod(t.clock*0.45, 1.6) * float64(levels+1)
		d := x - k
		return 0.28 * math.Exp(-d*d/1.2)
	}
	if t.depth > 0.02 && bark > 0.02 {
		low := beadmesh.Turned(beadmesh.Point{0, -Extent * 0.97, 0}, yaw, pitch)
		w := max(thick(0), thinnest) * t.depth
		m.Rod(mix(line(0), low, ease(slid)), places[0][0], [2]float64{w * 1.5, w}, [2]float64{0.05, hue(0)}, [2]float64{0.8, 0.72 + pulse(0)}, 7)
	}
	for k := 1; k <= levels; k++ {
		sides := 5
		if k > 5 || count > 200 {
			sides = 3
		}
		before := Power(p, k-1)
		for n, to := range places[k] {
			lit := path[k][n]
			bright := [2]float64{0.72 + pulse(float64(k-1)) + 0.4*lit, 0.72 + pulse(float64(k)) + 0.4*lit}
			w := [2]float64{max(thick(k-1), thinnest) + Extent*0.006*lit, max(thick(k), thinnest) + Extent*0.006*lit}
			m.Rod(places[k-1][n%before], to, w, [2]float64{hue(k - 1), hue(k)}, bright, sides)
		}
	}
	// On the line each number stands as high as the prime divides it often.
	for n, a := range places[levels] {
		v := float64(Valuation(n, p, levels))
		own := ease(slid*1.35 - 0.35*float64(n)/float64(count))
		tint := 0.9 - 0.86*v/float64(levels)
		lit := t.lit[n]
		if up := (1 - own) * (1 - own) * (0.12 + v) / (0.12 + float64(levels)); up > 0.01 {
			w := min(Extent*0.011, Extent*0.6/float64(count)) * (1 + 1.5*lit)
			top := beadmesh.Point{a[0], a[1] + up*Extent*1.5, a[2]}
			m.Rod(a, top, [2]float64{w, w}, [2]float64{tint, tint}, [2]float64{0.35 + 0.5*lit, 0.9 + 0.4*lit}, 5)
			a = top
			places[levels][n] = top
		}
		room := Extent * min(0.5/math.Sqrt(float64(count)), 0.09)
		r := room * (0.3 + 0.32*v/float64(levels)) * (1 + 0.9*lit)
		r *= own + (1-own)*0.6
		m.Bead(a, r, tint, 1.05+0.6*lit, count <= 130 && (v > 1 || lit > 0.05))
	}
	if t.Names {
		t.name(places[levels], p, levels, count)
	}
	return m.Surface()
}

// name writes the numbers beside their beads: the ones sounding, then 0, 1 and
// the powers of the prime.
func (t *Tree) name(at []beadmesh.Point, p, levels, count int) {
	t.spots = t.spots[:0]
	const high = Extent * 0.085
	put := func(n int, bright float64) {
		a := at[n]
		text := strconv.Itoa(n)
		wide := beadmesh.LetteringWidth(text, high)
		x := min(max(a[0], wide/2-Extent), Extent-wide/2)
		for _, up := range []float64{1, -1.2, 2.3} {
			y := a[1] + up*high*1.15
			clear := math.Abs(y) < Extent*1.05
			for _, s := range t.spots {
				clear = clear && (math.Abs(s[0]-x) > wide+high*0.4 || math.Abs(s[1]-y) > high*1.25)
			}
			if clear {
				t.spots = append(t.spots, [2]float64{x, y})
				t.mesh.Lettering(text, beadmesh.Point{x, y, a[2] + Extent*0.4}, high, beadmesh.White, bright)
				return
			}
		}
	}
	for n, lit := range t.lit {
		if lit > 0.3 {
			put(n, 0.99)
		}
	}
	put(0, 0.85)
	for k := levels - 1; k >= 0; k-- {
		if n := Power(p, k); n < count && t.lit[n] <= 0.3 {
			put(n, 0.8)
		}
	}
}
