package outline

import (
	"container/heap"
	"errors"
	"fmt"
	"math"
	"slices"
)

// A wireframe has no beginning and no order. The route is one closed walk
// along all of its lines: at a corner where several meet it goes straight on
// where it can, and where an odd number meet some line has to be gone along
// twice, which is as few and as short as a simple search finds.

// Limits of a wireframe that is played.
const (
	routeLinesMost = 6000
	routeOddMost   = 160
)

// Why a wireframe is not played.
var (
	ErrRouteNone = errors.New("it has no lines")
	ErrRouteLong = errors.New("it has too many lines for one cycle")
)

// PiecesError is the error of a wireframe that is not in one piece.
type PiecesError int

func (n PiecesError) Error() string { return fmt.Sprintf("it is in %d separate pieces", int(n)) }

// routeNet is a wireframe as its corners and its lines.
type routeNet struct {
	at    []Point
	lines [][2]int
	// from is the lines at each corner.
	from [][]int
	size []float64
}

// routeNetOf is the wireframe of points joined by edges, corners in one place
// made one and a line drawn twice taken once.
func routeNetOf(points []Point, edges []uint16) *routeNet {
	reach := 0.0
	for _, p := range points {
		for _, x := range p {
			reach = max(reach, math.Abs(x))
		}
	}
	grid := 1e-5 * max(reach, 1e-12)
	n := &routeNet{}
	corners := map[[3]int64]int{}
	corner := func(i uint16) int {
		p := points[i]
		key := [3]int64{int64(math.Round(p[0] / grid)), int64(math.Round(p[1] / grid)), int64(math.Round(p[2] / grid))}
		j, ok := corners[key]
		if !ok {
			j = len(n.at)
			corners[key] = j
			n.at = append(n.at, p)
			n.from = append(n.from, nil)
		}
		return j
	}
	taken := map[[2]int]bool{}
	for i := 0; i+1 < len(edges); i += 2 {
		if int(edges[i]) >= len(points) || int(edges[i+1]) >= len(points) {
			continue
		}
		a, b := corner(edges[i]), corner(edges[i+1])
		if a > b {
			a, b = b, a
		}
		if a != b && !taken[[2]int{a, b}] {
			taken[[2]int{a, b}] = true
			n.lineAdd(a, b)
		}
	}
	return n
}

func (n *routeNet) lineAdd(a, b int) {
	i := len(n.lines)
	n.lines = append(n.lines, [2]int{a, b})
	n.size = append(n.size, distance(n.at[a], n.at[b]))
	n.from[a], n.from[b] = append(n.from[a], i), append(n.from[b], i)
}

// far is line i's end that is not corner c.
func (n *routeNet) far(i, c int) int { return n.lines[i][0] + n.lines[i][1] - c }

// pieces is how many separate pieces the lines make.
func (n *routeNet) pieces() int {
	seen, count := make([]bool, len(n.at)), 0
	for c := range n.at {
		if seen[c] || len(n.from[c]) == 0 {
			continue
		}
		count++
		seen[c] = true
		for next := []int{c}; len(next) > 0; {
			at := next[len(next)-1]
			next = next[:len(next)-1]
			for _, i := range n.from[at] {
				if to := n.far(i, at); !seen[to] {
					seen[to] = true
					next = append(next, to)
				}
			}
		}
	}
	return count
}

// Route is a closed walk along every line of the wireframe of points joined
// by edges, as the corners it goes through, the first not said again.
func Route(points []Point, edges []uint16) ([]Point, error) {
	if len(edges) > 2*routeLinesMost {
		return nil, ErrRouteLong
	}
	n := routeNetOf(points, edges)
	switch p := n.pieces(); {
	case p == 0:
		return nil, ErrRouteNone
	case p > 1:
		return nil, PiecesError(p)
	}
	if !n.even() {
		return nil, ErrRouteLong
	}
	var out []Point
	for _, c := range n.walk() {
		out = append(out, n.at[c])
	}
	return out, nil
}

// even doubles lines until an even number meet at every corner, joining the
// odd corners in pairs, the nearest first. False with too many of them.
func (n *routeNet) even() bool {
	var odd []int
	for c := range n.from {
		if len(n.from[c])%2 == 1 {
			odd = append(odd, c)
		}
	}
	if len(odd) > routeOddMost {
		return false
	}
	type pair struct {
		a, b int
		far  float64
	}
	var pairs []pair
	back := map[int][]int{}
	for _, a := range odd {
		away, via := n.nearest(a)
		back[a] = via
		for _, b := range odd {
			if b > a {
				pairs = append(pairs, pair{a, b, away[b]})
			}
		}
	}
	slices.SortStableFunc(pairs, func(p, q pair) int {
		// Rounded, so that lines of one length pair up the same everywhere.
		if d := math.Round(1e6 * (p.far - q.far)); d != 0 {
			return int(math.Copysign(1, d))
		}
		return 0
	})
	joined := map[int]bool{}
	for _, p := range pairs {
		if joined[p.a] || joined[p.b] {
			continue
		}
		joined[p.a], joined[p.b] = true, true
		for c := p.b; c != p.a; {
			i := back[p.a][c]
			to := n.far(i, c)
			n.lineAdd(c, to)
			c = to
		}
	}
	return true
}

// routeStep is a corner to go on from, and how far off it is.
type routeStep struct {
	at  int
	far float64
}

type routeSteps []routeStep

func (s routeSteps) Len() int           { return len(s) }
func (s routeSteps) Less(i, j int) bool { return s[i].far < s[j].far }
func (s routeSteps) Swap(i, j int)      { s[i], s[j] = s[j], s[i] }

// Push and Pop are container/heap's.
func (s *routeSteps) Push(x any) { *s = append(*s, x.(routeStep)) } //nolint:errcheck // only these are pushed
func (s *routeSteps) Pop() any {
	old := *s
	x := old[len(old)-1]
	*s = old[:len(old)-1]
	return x
}

// nearest is how far every corner is from a along the lines, and the line each
// is reached by.
func (n *routeNet) nearest(a int) (away []float64, via []int) {
	away, via = make([]float64, len(n.at)), make([]int, len(n.at))
	for i := range away {
		away[i], via[i] = math.Inf(1), -1
	}
	away[a] = 0
	next := routeSteps{{a, 0}}
	for len(next) > 0 {
		s := heap.Pop(&next).(routeStep) //nolint:errcheck // only these are pushed
		if s.far > away[s.at] {
			continue
		}
		for _, i := range n.from[s.at] {
			if to, far := n.far(i, s.at), s.far+n.size[i]; far < away[to]-1e-12 {
				away[to], via[to] = far, i
				heap.Push(&next, routeStep{to, far})
			}
		}
	}
	return away, via
}

// walk goes along every line once and back to where it began (Hierholzer's
// way), straight on at each corner where it can.
func (n *routeNet) walk() []int {
	used := make([]bool, len(n.lines))
	type visit struct{ corner, before int }
	start := n.lines[0][0]
	var out []int
	for at := []visit{{start, -1}}; len(at) > 0; {
		v := at[len(at)-1]
		if i := n.straightest(v.corner, v.before, used); i >= 0 {
			used[i] = true
			at = append(at, visit{n.far(i, v.corner), v.corner})
			continue
		}
		out = append(out, v.corner)
		at = at[:len(at)-1]
	}
	return out[:len(out)-1]
}

// straightest is the line not used yet at corner c that turns least from the
// way there from before, or -1.
func (n *routeNet) straightest(c, before int, used []bool) int {
	best, most := -1, math.Inf(-1)
	for _, i := range n.from[c] {
		if used[i] {
			continue
		}
		on := 0.0
		if before >= 0 {
			to := n.far(i, c)
			for a := range 3 {
				on += (n.at[c][a] - n.at[before][a]) * (n.at[to][a] - n.at[c][a])
			}
			on /= n.size[i]
		}
		if on > most+1e-9 {
			best, most = i, on
		}
	}
	return best
}
