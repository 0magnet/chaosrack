package vibration

import "github.com/0magnet/chaosrack/pkg/beampath"

// stillSteps is how fine a mesh the still lines are looked for on, each way.
const stillSteps = 96

// The sides of the mesh's triangles that go up from a corner: along u, along v
// and across both.
const (
	sideAlong = iota
	sideAcross
	sideBoth
	sidesPerCorner
)

// stillCut is where a still line goes over a side of the mesh, and the places it
// goes to from there, counted from 1.
type stillCut struct {
	at    beampath.Point
	next  [2]int
	drawn bool
}

func (c *stillCut) ends() (n int) {
	for _, to := range c.next {
		if to != 0 {
			n++
		}
	}
	return n
}

// still draws the lines of the face that do not move, each in as few strokes of
// the beam as it can. They are found on a mesh of triangles, on whose sides a
// still line comes in and goes out.
func (f *face) still(path *beampath.Path) {
	cuts := f.stillCuts()
	follow := func(first int) {
		last := cuts[first].at
		to := func(at beampath.Point) {
			// Where a line goes over the mesh's corners it is cut twice in one place.
			if d := [3]float64{at[0] - last[0], at[1] - last[1], at[2] - last[2]}; d[0]*d[0]+d[1]*d[1]+d[2]*d[2] > 1e-8 {
				path.To(at, stillHue, sandLight)
				last = at
			}
		}
		path.Begin(last, stillHue, sandLight)
		cuts[first].drawn = true
		for at := first; ; {
			on := -1
			for _, n := range cuts[at].next {
				if n != 0 && !cuts[n-1].drawn {
					on = n - 1
					break
				}
			}
			if on < 0 {
				if at != first && cuts[first].ends() == 2 { // a ring
					to(cuts[first].at)
				}
				return
			}
			to(cuts[on].at)
			cuts[on].drawn = true
			at = on
		}
	}
	// First the lines with ends, from an end, and then the rings.
	for _, ends := range []int{1, 2} {
		for i := range cuts {
			if !cuts[i].drawn && cuts[i].ends() == ends {
				follow(i)
			}
		}
	}
}

func (f *face) stillCuts() (cuts []stillCut) {
	const across = stillSteps + 1
	along, over := f.sampled(stillSteps)
	bends := make([]float64, across*across)
	for i := range across {
		for j := range across {
			// A little off the mesh's own corners, which a line may run along.
			bends[i*across+j] = f.sum(along, over, i, j) + 1e-9
		}
	}
	numbers := make([]int, sidesPerCorner*across*across)
	cut := func(low, high, way int) int {
		n := &numbers[sidesPerCorner*low+way]
		if *n == 0 {
			t := bends[low] / (bends[low] - bends[high])
			between := func(a, b int) float64 { return (float64(a) + t*float64(b-a)) / stillSteps }
			rest, _ := f.at(between(low/across, high/across), between(low%across, high%across))
			cuts = append(cuts, stillCut{at: rest})
			*n = len(cuts)
		}
		return *n
	}
	join := func(from, to int) {
		if c := &cuts[from-1]; c.next[0] == 0 {
			c.next[0] = to
		} else {
			c.next[1] = to
		}
	}
	for i := range stillSteps {
		for j := range stillSteps {
			a := i*across + j
			b, c, d := a+across, a+across+1, a+1
			for _, triangle := range [2][3][3]int{
				{{a, b, sideAlong}, {b, c, sideAcross}, {a, c, sideBoth}},
				{{a, d, sideAcross}, {d, c, sideAlong}, {a, c, sideBoth}},
			} {
				from := 0
				for _, s := range triangle {
					if (bends[s[0]] > 0) == (bends[s[1]] > 0) {
						continue
					}
					if n := cut(s[0], s[1], s[2]); from == 0 {
						from = n
					} else {
						join(from, n)
						join(n, from)
					}
				}
			}
		}
	}
	return cuts
}
