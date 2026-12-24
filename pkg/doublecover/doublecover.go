// Package doublecover is loops that run over every line of a network exactly
// twice between them, a cycle double cover.
package doublecover

import "math"

// Place is a place on the plane, in a network's drawing.
type Place = [2]float64

// Network is corners with lines between them, and loops that cover it twice.
type Network struct {
	Name    string
	Corners []Place
	Lines   [][2]int
	// Loops are each the corners it goes round by, the last joined to the first.
	Loops [][]int
}

// ring puts count corners round a circle, the first at turn, in parts of a
// whole turn from the top and to the right.
func ring(count int, radius, turn float64) (out []Place) {
	for i := range count {
		sin, cos := math.Sincos(2 * math.Pi * (turn + float64(i)/float64(count)))
		out = append(out, Place{radius * sin, radius * cos})
	}
	return out
}

func rings(parts ...[]Place) (out []Place) {
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

// flowerCorners are the flower snark's: five hubs, the ring of five inside, and
// the ring of ten outside in the order it is gone round by.
func flowerCorners() []Place {
	outside := make([]Place, 10)
	for i := range 5 {
		outside[i] = ring(5, 1, -0.055)[i]
		outside[5+i] = ring(5, 1, 0.055)[i]
	}
	return rings(ring(5, 0.68, 0), ring(5, 0.32, 0), outside)
}

// Networks are the networks, each with loops found by a search and tested to be
// a double cover (doublecover_test.go). Their lines are those of the loops.
var Networks = []Network{
	network("tetrahedron", rings(ring(3, 1, 0), ring(1, 0, 0)),
		[][]int{{0, 1, 2}, {0, 1, 3}, {1, 2, 3}, {0, 2, 3}}),
	network("cube", rings(ring(4, 1, 0.125), ring(4, 0.45, 0.125)),
		[][]int{{0, 1, 2, 3}, {0, 1, 5, 4}, {4, 5, 6, 7}, {0, 3, 7, 4}, {1, 2, 6, 5}, {2, 3, 7, 6}}),
	network("dodecahedron", rings(ring(5, 1, 0), ring(5, 0.72, 0), ring(5, 0.57, 0.1), ring(5, 0.3, 0.1)),
		[][]int{
			{0, 1, 2, 3, 4}, {0, 1, 6, 10, 5}, {0, 4, 9, 14, 5}, {5, 10, 15, 19, 14}, {6, 10, 15, 16, 11}, {15, 16, 17, 18, 19},
			{1, 2, 7, 11, 6}, {7, 11, 16, 17, 12}, {2, 3, 8, 12, 7}, {8, 12, 17, 18, 13}, {3, 4, 9, 13, 8}, {9, 13, 18, 19, 14},
		}),
	network("K5", ring(5, 1, 0),
		[][]int{{0, 1, 2, 3}, {0, 1, 3, 4}, {0, 2, 1, 4}, {0, 2, 4, 3}, {1, 3, 2, 4}}),
	network("K3,3", ring(6, 1, 0),
		[][]int{{0, 1, 2, 3, 4, 5}, {0, 1, 4, 5, 2, 3}, {0, 3, 4, 1, 2, 5}}),
	network("Petersen", rings(ring(5, 1, 0), ring(5, 0.52, 0)),
		[][]int{{0, 1, 2, 3, 4}, {0, 1, 6, 8, 5}, {0, 4, 9, 7, 5}, {2, 3, 8, 5, 7}, {1, 2, 7, 9, 6}, {3, 4, 9, 6, 8}}),
	network("Heawood", ring(14, 1, 1.0/28),
		[][]int{
			{0, 1, 2, 3, 4, 5}, {0, 1, 10, 9, 8, 13}, {0, 5, 6, 11, 12, 13}, {1, 2, 7, 6, 11, 10},
			{4, 5, 6, 7, 8, 9}, {2, 3, 12, 13, 8, 7}, {3, 4, 9, 10, 11, 12},
		}),
	network("flower snark", flowerCorners(),
		[][]int{
			{0, 5, 6, 1, 11, 10}, {0, 10, 19, 4, 14, 15}, {0, 5, 9, 8, 7, 6, 1, 16, 15}, {1, 11, 12, 13, 3, 18, 17, 16},
			{2, 12, 11, 10, 19, 18, 17}, {2, 7, 8, 3, 13, 14, 15, 16, 17}, {2, 7, 6, 5, 9, 4, 14, 13, 12}, {3, 8, 9, 4, 19, 18},
		}),
}

// LoopsMax is the most loops a network has.
const LoopsMax = 12

func network(name string, corners []Place, loops [][]int) Network {
	n := Network{Name: name, Corners: corners, Loops: loops}
	known := map[[2]int]bool{}
	for _, loop := range loops {
		for i := range loop {
			if l := lineOf(loop, i); !known[l] {
				known[l] = true
				n.Lines = append(n.Lines, l)
			}
		}
	}
	return n
}

// lineOf is the line a loop goes along from its i-th corner, the lesser of its
// two corners first.
func lineOf(loop []int, i int) [2]int {
	a, b := loop[i], loop[(i+1)%len(loop)]
	return [2]int{min(a, b), max(a, b)}
}

// Circuit is every loop in one, as corners: where a loop comes to a corner that
// one not yet run goes through, that one is run first. The beam never has to
// leave the network, and has been along each line twice when it is back.
func (n Network) Circuit() []int {
	run := make([]bool, len(n.Loops))
	var from func(loop, start int) []int
	from = func(loop, start int) (out []int) {
		run[loop] = true
		round := n.Loops[loop]
		for i := range round {
			at := round[(start+i)%len(round)]
			out = append(out, at)
			for next, other := range n.Loops {
				if run[next] {
					continue
				}
				for k, corner := range other {
					if corner == at {
						out = append(out, from(next, k)[1:]...)
						out = append(out, at)
						break
					}
				}
			}
		}
		return out
	}
	return from(0, 0)
}
