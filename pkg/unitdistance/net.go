package unitdistance

import (
	"math"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/beadmesh"
	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/harmony"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// Pattern is which set of dots a Net draws, in the plane or in space.
type Pattern int

// The patterns.
const (
	PatternSquare     Pattern = iota // a square grid, or cubes
	PatternTriangular                // a triangular grid, or balls stacked closely
	PatternField                     // the disproof's recipe: twelvefold, or the icosahedron's
	PatternSums                      // triangles added together, or tetrahedra
)

// PatternNames are the patterns' names, in their order.
var PatternNames = []string{"square grid", "triangular grid", "number field", "added triangles"}

const (
	// SizeMax is the most of a Net's Size.
	SizeMax = 10
	// StepCount is how many steps each pattern has.
	StepCount = 5
)

// steps are each pattern's steps, squared and over the Divisor squared,
// the first four shortest first, flat and solid. The fifth came later, and is
// last so that a saved step stays what it was.
var steps = [2][4][StepCount]Number{
	{
		{{A: 1}, {A: 5}, {A: 25}, {A: 65}, {A: 10}},
		{{A: 4}, {A: 28}, {A: 196}, {A: 364}, {A: 52}},
		{{8, -4}, {A: 4}, {16, -4}, {16, 4}, {20, -8}},
		{{A: 4732}, {A: 14196}, ThirdsStep, {A: 118300}, {A: 56784}},
	},
	{
		{{A: 1}, {A: 5}, {A: 14}, {A: 17}, {A: 9}},
		{{A: 2}, {A: 6}, {A: 14}, {A: 26}, {A: 10}},
		{{A: 16}, {34, -6}, {26, 2}, {34, 10}, {A: 32}},
		{{A: 20}, {A: 30}, TetrahedraStep, {A: 90}, {A: 110}},
	},
}

// SetOf is the pattern's dots at size, from 1 to SizeMax.
func SetOf(p Pattern, solid bool, size int) *Set {
	size = min(max(size, 1), SizeMax)
	half := (size + 1) / 2
	if solid {
		switch p {
		case PatternTriangular:
			return Stacked(2 * size)
		case PatternField:
			return Icosahedral(14+3*size, 14+3*size)
		case PatternSums:
			return Tetrahedra(min(half, 4))
		}
		return Cube(half + 2)
	}
	switch p {
	case PatternTriangular:
		return Triangular(size + 1)
	case PatternField:
		return Twelvefold(4 + 4*size)
	case PatternSums:
		return Triangles(half)
	}
	return Square(size + 6)
}

// StepOf is the pattern's step of that place, from 1 to StepCount.
func StepOf(p Pattern, solid bool, step int) Number {
	k := 0
	if solid {
		k = 1
	}
	return steps[k][min(max(p, 0), PatternSums)][min(max(step, 1), StepCount)-1]
}

// StepName is step's length as written on the picture: exactly where it is a
// whole number or the root of one, or else to two places. An added pattern's
// unit is its triangles' side.
func (s *Set) StepName(p Pattern, step Number) string {
	over := s.Divisor * s.Divisor
	if p == PatternSums {
		over = ThirdsStep.A
		if s.Divisor == 1 {
			over = TetrahedraStep.A
		}
	}
	if step.B == 0 && step.A%over == 0 {
		n := step.A / over
		if r := int(math.Round(math.Sqrt(float64(n)))); r*r == n {
			return strconv.Itoa(r)
		}
		return "√" + strconv.Itoa(n)
	}
	return strconv.FormatFloat(math.Sqrt(s.Value(step)/float64(over)), 'f', 2, 64)
}

// Net is a set of dots with every pair one step apart joined.
type Net struct {
	Listener *harmony.Listener
	Pattern  Pattern
	Step     int // which of the pattern's steps, 1 to StepCount
	Size     int // 1 to SizeMax
	Solid    bool
	Sweep    float64 // how fast rings of light go out, 0 to 1
	Names    bool
	View     beampath.View // the side it is seen from, for its caption (beam.go)

	beampath.Fitting[float64]

	clock   float64
	refit   bool
	made    settings
	set     *Set
	places  []beadmesh.Point // fitted to the model
	pairs   []pair
	hues    []float64 // the directions there are
	chains  []chain   // the pairs in the beam's order, nil until it draws (beam.go)
	near    float64   // the least distance between dots, on the model
	arrived float64   // 0 to 1, since the set changed
	heard   float64   // how much any note sounds
	mesh    beadmesh.Mesh
}

// Refit has the net laid out again, to fit the picture.
func (n *Net) Refit() {
	n.Fitting.Refit()
	n.refit = true
}

type settings struct {
	pattern    Pattern
	step, size int
	solid      bool
}

type pair struct {
	from, to int
	hue      float64 // its direction, half a turn from 0 to 1
	way      int     // the direction's place in hues
}

// Extent is half the side of the square the model fills.
const Extent = 3.0

// NewNet is a Net that has heard nothing.
func NewNet() *Net {
	return &Net{Listener: harmony.NewListener(), Pattern: PatternField, Step: 3, Size: 8}
}

// Hear takes the next samples of the signal, rate a second.
func (n *Net) Hear(x []float32, rate int) { n.Listener.Hear(x, rate) }

// Reach is how far the figure goes from its middle.
func (n *Net) Reach() float64 { return Extent }

// Advance moves the net on dt seconds.
func (n *Net) Advance(dt float64) {
	now := settings{n.Pattern, n.Step, n.Size, n.Solid}
	if n.set == nil || now != n.made || n.refit {
		first := n.set == nil
		n.make(now)
		n.arrived = 0
		if first {
			n.arrived = 1
		}
	}
	if dt <= 0 {
		return
	}
	dt = min(dt, 0.25)
	n.Listener.Advance(dt)
	n.clock += dt * min(max(n.Sweep, 0), 1)
	n.arrived = min(n.arrived+dt/0.7, 1)
	loud := 0.0
	for _, l := range n.Listener.Level {
		loud = max(loud, l)
	}
	n.heard = loud
}

// Counts are how many dots there are and how many pairs a step apart.
func (n *Net) Counts() (dots, pairs int) {
	if n.set == nil {
		n.Advance(0)
	}
	return len(n.places), len(n.pairs)
}

func (n *Net) make(now settings) {
	n.made, n.refit = now, false
	n.set = SetOf(now.pattern, now.solid, now.size)
	n.places = n.places[:0]
	var middle beadmesh.Point
	for i := range n.set.Spots {
		p := n.set.Place(i)
		n.places = append(n.places, p)
		for k := range p {
			middle[k] += p[k] / float64(len(n.set.Spots))
		}
	}
	far, near := 0.0, math.Inf(1)
	for i := range n.places {
		p := &n.places[i]
		for k := range p {
			p[k] -= middle[k]
		}
		if now.solid {
			far = max(far, math.Sqrt(p[0]*p[0]+p[1]*p[1]+p[2]*p[2]))
		} else {
			far = max(far, math.Abs(p[0]), math.Abs(p[1]))
		}
	}
	k := n.Held([2]any{now.pattern, now.solid}, func() float64 { return Extent * 0.93 / max(far, 1e-9) })
	for i := range n.places {
		for a := range 3 {
			n.places[i][a] *= k
		}
		for j := range i {
			d := 0.0
			for a := range 3 {
				d += (n.places[i][a] - n.places[j][a]) * (n.places[i][a] - n.places[j][a])
			}
			near = min(near, d)
		}
	}
	n.near = math.Sqrt(near)
	n.pairs, n.hues, n.chains = n.pairs[:0], n.hues[:0], nil
	ways := map[int]int{}
	for _, q := range n.set.Pairs(StepOf(now.pattern, now.solid, now.step)) {
		hue := bearing(n.places[q[0]], n.places[q[1]])
		key := int(math.Round(hue * 1e6))
		way, ok := ways[key]
		if !ok {
			way = len(n.hues)
			ways[key] = way
			n.hues = append(n.hues, hue)
		}
		n.pairs = append(n.pairs, pair{q[0], q[1], hue, way})
	}
}

// bearing is the direction from a to b or back, as a part of half a turn from
// level, 0 to 1; one that leaves the plane is moved on by how steeply.
func bearing(a, b beadmesh.Point) float64 {
	x, y, z := b[0]-a[0], b[1]-a[1], b[2]-a[2]
	if z < -1e-9 || math.Abs(z) <= 1e-9 && (y < -1e-9 || math.Abs(y) <= 1e-9 && x < 0) {
		x, y, z = -x, -y, -z
	}
	turn := math.Atan2(y, x) / math.Pi
	steep := math.Atan2(z, math.Hypot(x, y)) / math.Pi * 2
	turn = math.Mod(turn+steep*0.35+2, 1)
	if turn > 1-1e-9 {
		turn = 0
	}
	return turn
}

// lights are how lit each direction is by the notes: each lights the one
// nearest its own, C's level and the next eleven a twelfth of half a turn on each.
func (n *Net) lights() []float64 {
	out := make([]float64, len(n.hues))
	for c, level := range n.Listener.Level {
		if level < 0.02 {
			continue
		}
		best, way := 2.0, -1
		for i, h := range n.hues {
			if d := math.Abs(math.Remainder(h-float64(c)/harmony.Classes, 1)); d < best-1e-9 {
				best, way = d, i
			}
		}
		for i, h := range n.hues {
			if way >= 0 && math.Abs(math.Remainder(h-n.hues[way], 1)) < 1e-6 {
				out[i] = max(out[i], level)
			}
		}
	}
	return out
}

// Surface is the net now.
func (n *Net) Surface() *rasterview.Surface {
	if n.set == nil {
		n.Advance(0)
	}
	m := &n.mesh
	m.Reset()
	const lift = Extent * 0.05
	at := make([]beadmesh.Point, len(n.places))
	for i, p := range n.places {
		at[i] = p
		at[i][1] += lift
	}
	crowd := math.Sqrt(float64(max(len(n.pairs), 1)))
	thick := min(max(Extent*0.16/crowd, Extent*0.0022), Extent*0.012)
	if n.made.solid {
		thick *= 0.9
	}
	lit := n.lights()
	grown := n.arrived * n.arrived * (3 - 2*n.arrived)
	dark := 0.62 - 0.4*n.heard
	// In silence rings of light go out from the middle.
	ring := func(i int) float64 {
		p := n.places[i]
		out := math.Sqrt(p[0]*p[0]+p[1]*p[1]+p[2]*p[2]) / Extent
		wave := 0.5 + 0.5*math.Cos(2*math.Pi*(1.1*out-0.5*n.clock))
		return (1 - n.heard) * wave * wave * 0.5
	}
	for i, q := range n.pairs {
		a, b := at[q.from], at[q.to]
		l := lit[q.way]
		if !n.made.solid {
			// Each at a depth of its own, spread by the golden ratio so that no
			// direction covers the rest, the lit ones in front.
			_, spread := math.Modf(float64(i) * 0.6180339887)
			z := Extent * (0.03*l - 0.055 + 0.03*spread)
			a[2], b[2] = z, z
		}
		if grown < 1 {
			for k := range 3 {
				middle := (a[k] + b[k]) / 2
				a[k], b[k] = middle+(a[k]-middle)*grown, middle+(b[k]-middle)*grown
			}
		}
		bright := [2]float64{(dark + 0.75*l + ring(q.from)), (dark + 0.75*l + ring(q.to))}
		w := thick * (0.85 + 0.75*l)
		m.Rod(a, b, [2]float64{w, w}, [2]float64{q.hue, q.hue}, bright, 3)
	}
	r := min(n.near*0.24, Extent*0.03)
	r = max(r, thick*1.9)
	for i, p := range at {
		m.Bead(p, r, beadmesh.White, 0.85+0.5*ring(i), len(at) < 100)
	}
	if n.Names {
		dots, pairs := n.Counts()
		text := strconv.Itoa(dots) + " DOTS  " + strconv.Itoa(pairs) + " PAIRS  STEP " +
			n.stepName()
		m.Lettering(text, beadmesh.Point{0, -Extent * 1.02, Extent * 0.05}, Extent*0.07, beadmesh.White, 0.9)
	}
	return m.Surface()
}

// Press tells it which of the rack's keys are down (harmony.Listener).
func (n *Net) Press(held, struck []int) { n.Listener.Press(held, struck) }

func (n *Net) stepName() string {
	return n.set.StepName(n.made.pattern, StepOf(n.made.pattern, n.made.solid, n.made.step))
}

// StepShown is the step's length in the four characters of a readout, r for
// the root.
func (n *Net) StepShown() string {
	if n.set == nil {
		n.Advance(0)
	}
	return strings.Replace(n.stepName(), "√", "r", 1)
}
