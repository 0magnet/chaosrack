package doublecover

import (
	"math"
	"testing"
)

// networkLines are the networks' lines, by what each is known to be: how many
// corners, how many lines, how many at each corner, and the shortest way round.
var networkKnown = map[string]struct{ corners, lines, each, girth int }{
	"tetrahedron": {4, 6, 3, 3}, "cube": {8, 12, 3, 4}, "dodecahedron": {20, 30, 3, 5}, "K5": {5, 10, 4, 3},
	"K3,3": {6, 9, 3, 4}, "Petersen": {10, 15, 3, 5}, "Heawood": {14, 21, 3, 6}, "flower snark": {20, 30, 3, 5},
}

// Every line of every network is in just two loops, a loop comes to no corner
// twice, and no two loops are the same.
func TestLoopsCoverEachLineTwice(t *testing.T) {
	for _, n := range Networks {
		times := map[[2]int]int{}
		for i, loop := range n.Loops {
			seen := map[int]bool{}
			for k, corner := range loop {
				if seen[corner] || corner < 0 || corner >= len(n.Corners) {
					t.Errorf("%s: loop %d comes to corner %d again", n.Name, i, corner)
				}
				seen[corner] = true
				times[lineOf(loop, k)]++
			}
		}
		for l, c := range times {
			if c != 2 {
				t.Errorf("%s: line %v is run %d times", n.Name, l, c)
			}
		}
		if len(n.Loops) > LoopsMax {
			t.Errorf("%s has %d loops", n.Name, len(n.Loops))
		}
	}
}

// The networks are the ones they are called: the sizes, and the shortest way
// round. The lines of the two that a size does not tell apart are given.
func TestNetworksAreTheOnesNamed(t *testing.T) {
	for _, n := range Networks {
		want := networkKnown[n.Name]
		each := make([]int, len(n.Corners))
		near := make([][]int, len(n.Corners))
		for _, l := range n.Lines {
			for k := range l {
				each[l[k]]++
				near[l[k]] = append(near[l[k]], l[1-k])
			}
		}
		if len(n.Corners) != want.corners || len(n.Lines) != want.lines {
			t.Errorf("%s has %d corners and %d lines", n.Name, len(n.Corners), len(n.Lines))
		}
		for i, c := range each {
			if c != want.each {
				t.Errorf("%s has %d lines at corner %d", n.Name, c, i)
			}
		}
		if g := girth(near); g != want.girth {
			t.Errorf("%s: the shortest way round is %d", n.Name, g)
		}
	}
	// 20 corners and 30 lines are the dodecahedron and the flower snark: in the
	// first the lines can be had in three colors, all three at each corner, and
	// in a snark not, nor in the Petersen network.
	for name, can := range map[string]bool{"dodecahedron": true, "Heawood": true, "flower snark": false, "Petersen": false} {
		for _, n := range Networks {
			if n.Name == name && threeColored(n) != can {
				t.Errorf("%s in three colors: %v", name, !can)
			}
		}
	}
}

func girth(near [][]int) int {
	least := math.MaxInt
	for from := range near {
		far, came := map[int]int{from: 0}, map[int]int{from: -1}
		for queue := []int{from}; len(queue) > 0; queue = queue[1:] {
			at := queue[0]
			for _, next := range near[at] {
				if d, known := far[next]; !known {
					far[next], came[next] = far[at]+1, at
					queue = append(queue, next)
				} else if came[at] != next {
					least = min(least, far[at]+d+1)
				}
			}
		}
	}
	return least
}

// threeColored tries every way to color the lines.
func threeColored(n Network) bool {
	used := make([]int, len(n.Corners))
	var color func(i int) bool
	color = func(i int) bool {
		if i == len(n.Lines) {
			return true
		}
		a, b := n.Lines[i][0], n.Lines[i][1]
		for c := 1; c < 8; c *= 2 {
			if (used[a]|used[b])&c == 0 {
				used[a], used[b] = used[a]|c, used[b]|c
				if color(i + 1) {
					return true
				}
				used[a], used[b] = used[a]&^c, used[b]&^c
			}
		}
		return false
	}
	return color(0)
}

// The one circuit of all the loops goes only along lines, and along each twice.
func TestCircuitIsEveryLineTwice(t *testing.T) {
	for _, n := range Networks {
		times := map[[2]int]int{}
		walk := n.Circuit()
		for i := range walk {
			times[lineOf(walk, i)]++
		}
		if len(walk) != 2*len(n.Lines) || len(times) != len(n.Lines) {
			t.Errorf("%s: %d steps over %d of %d lines", n.Name, len(walk), len(times), len(n.Lines))
		}
		for _, l := range n.Lines {
			if times[l] != 2 {
				t.Errorf("%s: line %v is run %d times", n.Name, l, times[l])
			}
		}
	}
}
