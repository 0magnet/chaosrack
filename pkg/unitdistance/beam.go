package unitdistance

import (
	"math"
	"slices"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/beadmesh"
	"github.com/0magnet/chaosrack/pkg/beampath"
)

// The dots and the pairs as one beam draws them, on an XY scope: the beam goes
// along each line of steps that follow one another in one direction, all the
// lines of that direction before the next one, back and forth so that the way
// between them is short, and then stands on each dot.

// chain is dots that follow one another, a step apart in one direction.
type chain struct {
	way  int
	dots []int
}

// chainsMake puts the pairs in the order the beam draws them.
func (n *Net) chainsMake() {
	n.chains = n.chains[:0]
	// By the direction itself: in space two may have one hue.
	type direction [3]int
	var ways []direction
	steps := map[direction][][2]int{}
	hues := map[direction]int{}
	for _, q := range n.pairs {
		a, b := q.from, q.to
		if backward(n.places[a], n.places[b]) {
			a, b = b, a
		}
		var d direction
		for k := range d {
			d[k] = int(math.Round((n.places[b][k] - n.places[a][k]) * 1e4))
		}
		if steps[d] == nil {
			ways, hues[d] = append(ways, d), q.way
		}
		steps[d] = append(steps[d], [2]int{a, b})
	}
	next, led := make([]int, len(n.places)), make([]bool, len(n.places))
	for _, d := range ways {
		for i := range next {
			next[i], led[i] = -1, false
		}
		for _, s := range steps[d] {
			next[s[0]], led[s[1]] = s[1], true
		}
		var own []chain
		for i, to := range next {
			if to < 0 || led[i] {
				continue
			}
			c := chain{way: hues[d], dots: []int{i}}
			for ; to >= 0; to = next[to] {
				c.dots = append(c.dots, to)
			}
			own = append(own, c)
		}
		n.chains = append(n.chains, n.nearestFirst(own)...)
	}
}

// backward reports whether the step from a to b goes against its direction
// (bearing).
func backward(a, b beadmesh.Point) bool {
	x, y, z := b[0]-a[0], b[1]-a[1], b[2]-a[2]
	return z < -1e-9 || math.Abs(z) <= 1e-9 && (y < -1e-9 || math.Abs(y) <= 1e-9 && x < 0)
}

// nearestFirst puts the chains in the order of the nearest end first, each
// begun at that end.
func (n *Net) nearestFirst(chains []chain) []chain {
	for i := range chains {
		best, least, turned := i, math.Inf(1), false
		for j := i; j < len(chains) && i > 0; j++ {
			end := n.places[chains[i-1].dots[len(chains[i-1].dots)-1]]
			dots := chains[j].dots
			for k, d := range [2]int{dots[0], dots[len(dots)-1]} {
				if gap := apart(end, n.places[d]); gap < least-1e-9 {
					best, least, turned = j, gap, k == 1
				}
			}
		}
		chains[i], chains[best] = chains[best], chains[i]
		if turned {
			slices.Reverse(chains[i].dots)
		}
	}
	return chains
}

func apart(a, b beadmesh.Point) float64 {
	x, y, z := b[0]-a[0], b[1]-a[1], b[2]-a[2]
	return x*x + y*y + z*z
}

// Beam puts the net now in path.
func (n *Net) Beam(path *beampath.Path) {
	if n.set == nil {
		n.Advance(0)
	}
	path.Reset()
	if n.chains == nil {
		n.chainsMake()
	}
	lit := n.lights()
	// Few lines are as bright as a trace. Many lie over one another, and are
	// told apart by being less than that, but never by much.
	dim := min(max(24/math.Sqrt(float64(max(len(n.pairs), 1))), restLeast), 1) * (1 - 0.6*n.heard)
	ring := func(i int) float64 {
		if n.Sweep <= 0 {
			return 0
		}
		out := math.Sqrt(apart(n.places[i], beadmesh.Point{})) / Extent
		wave := 0.5 + 0.5*math.Cos(2*math.Pi*(1.1*out-0.5*n.clock))
		return (1 - n.heard) * wave * wave * 0.9
	}
	for _, c := range n.chains {
		light := dim + 1.4*lit[c.way]
		hue := n.hues[c.way]
		path.Begin(n.places[c.dots[0]], hue, light+ring(c.dots[0]))
		for _, d := range c.dots[1:] {
			path.To(n.places[d], hue, light+ring(d))
		}
	}
	spot := min(n.near*0.16, Extent*0.014)
	for i, p := range n.places {
		path.Rest(p, spot, dotHue, 2.4-0.4*n.heard+0.6*ring(i))
	}
	if n.Names {
		text := strconv.Itoa(len(n.places)) + " DOTS  " + strconv.Itoa(len(n.pairs)) + " PAIRS"
		view := n.View
		if view.Across == (beampath.Point{}) {
			view = beampath.ViewFront
		}
		path.Text(text+"  STEP "+n.stepName(), view.Moved(beampath.Point{}, 0, -Extent*1.05), view.Across, view.Up, Extent*0.075, dotHue, 1.9)
	}
}

// dotHue is the dots' place along the colors: the level direction's own.
const dotHue = 0

// restLeast is the least light a line has in silence, 1 as a trace is.
const restLeast = 0.62
