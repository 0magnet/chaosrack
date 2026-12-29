package dla

import "math"

// grid says which cells of a size have a speck in them or beside them, so that a
// wandering one can tell from a look or two how far it may go.
type grid struct {
	size   float64 // a power of 2, and so is part, which is 1 / size
	part   float64
	across int
	near   []bool
	heads  []int32 // the last speck in each cell, 1 up, of the finest grid alone
}

// finest is the size of the cells of the finest grid, in specks.
const finest = 2.0

// gridsMake makes them empty, each with cells twice the size of the last's.
func (c *Cluster) gridsMake() {
	c.cells = c.cells[:cap(c.cells)]
	n := 0
	for size := finest; ; size *= 2 {
		if n == len(c.cells) {
			c.cells = append(c.cells, grid{})
		}
		g := &c.cells[n]
		// Room for one row more on each side than a speck near the edge marks.
		g.size, g.part, g.across = size, 1/size, 2*(int((c.edge+3*touching)/size)+3)
		all := g.across * g.across
		if c.of.Space {
			all *= g.across
		}
		g.near = cleared(g.near, all)
		if n == 0 {
			g.heads = cleared(g.heads, all)
		}
		n++
		if g.across <= 8 {
			break
		}
	}
	c.cells, c.level = c.cells[:n], n-1
}

func cleared[T any](s []T, n int) []T {
	if cap(s) < n {
		return make([]T, n)
	}
	s = s[:n]
	clear(s)
	return s
}

// cell is the one at is in, by its row on each axis.
func (g *grid) cell(at vector) (row [3]int) {
	// No place is as far out as many, so that all are above 0 and rounded down.
	const many = 1 << 20
	for i, v := range at {
		row[i] = int(float64(v*g.part)+many) - many + g.across/2
	}
	return row
}

// index is where a cell is in the grid's lists, or -1 off it.
func (g *grid) index(x, y, z int, space bool) int {
	if x < 0 || y < 0 || x >= g.across || y >= g.across {
		return -1
	}
	i := y*g.across + x
	if !space {
		return i
	}
	if z < 0 || z >= g.across {
		return -1
	}
	return z*g.across*g.across + i
}

func (g *grid) indexOf(row [3]int, space bool) int { return g.index(row[0], row[1], row[2], space) }

// gridsAdd puts speck n in them.
func (c *Cluster) gridsAdd(n int, at vector) {
	space := c.of.Space
	for k := range c.cells {
		g := &c.cells[k]
		row := g.cell(at)
		deep := 0
		if space {
			deep = 1
		}
		for z := -deep; z <= deep; z++ {
			for y := -1; y <= 1; y++ {
				for x := -1; x <= 1; x++ {
					if i := g.index(row[0]+x, row[1]+y, row[2]+z, space); i >= 0 {
						g.near[i] = true
					}
				}
			}
		}
		if k == 0 {
			i := g.indexOf(row, space)
			c.next = append(c.next, g.heads[i])
			g.heads[i] = int32(n + 1) //nolint:gosec // CountMax at most
		}
	}
}

// free is how far a speck at at may go with nothing to touch on the way. on is the
// nearest speck to it, or -1 for the seed, and from where that is, where it may
// touch it next.
func (c *Cluster) free(at vector) (far float64, on int, from vector) {
	from = c.seedNear(at)
	on = -1
	far = at.moved(from, -1).long() - touching
	space := c.of.Space
	// The largest cells with nothing in them nor beside them say how far the nearest is,
	// and are mostly of a size with those of the step before.
	empty := func(k int) bool {
		g := &c.cells[k]
		i := g.indexOf(g.cell(at), space)
		return i < 0 || !g.near[i]
	}
	k := c.level
	if empty(k) {
		for k+1 < len(c.cells) && empty(k+1) {
			k++
		}
	} else {
		k--
		for k >= 0 && !empty(k) {
			k--
		}
	}
	c.level = max(k, 0)
	g := &c.cells[c.level]
	row := g.cell(at)
	if k >= 0 {
		return min(far, g.size-touching+g.inside(at, row, space)), on, from
	}
	deep := 0
	if space {
		deep = 1
	}
	most := g.size - touching + g.inside(at, row, space)
	least := (far + touching) * (far + touching)
	for z := -deep; z <= deep; z++ {
		for y := -1; y <= 1; y++ {
			for x := -1; x <= 1; x++ {
				i := g.index(row[0]+x, row[1]+y, row[2]+z, space)
				if i < 0 {
					continue
				}
				for n := g.heads[i]; n > 0; n = c.next[n-1] {
					s := &c.specks[n-1].at
					dx, dy, dz := at[0]-s[0], at[1]-s[1], at[2]-s[2]
					if d := float64(dx*dx) + float64(dy*dy) + float64(dz*dz); d < least {
						least, on, from = d, int(n-1), *s
					}
				}
			}
		}
	}
	return min(math.Sqrt(least)-touching, most), on, from
}

// inside is how far at is from the nearest side of its cell.
func (g *grid) inside(at vector, row [3]int, space bool) float64 {
	least := g.size
	for i := range at {
		if i == 2 && !space {
			break
		}
		in := at[i] - float64(g.size*float64(row[i]-g.across/2))
		least = min(least, in, g.size-in)
	}
	return least
}

// seedNear is the place of the seed that is nearest to at.
func (c *Cluster) seedNear(at vector) vector {
	switch c.of.Seed {
	case SeedLine:
		return vector{min(max(at[0], -c.seed), c.seed)}
	case SeedRing, SeedShell:
		flat := at
		if c.of.Seed == SeedRing {
			flat[2] = 0
		}
		if out := flat.long(); out > 1e-9 {
			return flat.times(c.seed / out)
		}
		return vector{c.seed}
	}
	return vector{}
}
