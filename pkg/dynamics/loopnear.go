package dynamics

import "math"

// loopCells finds the part of a loop nearest a point without looking along
// all of it: space in cells, each with some of the samples in it or beside it.
type loopCells struct {
	lo    state4
	per   state4 // cells to a unit
	n     [3]int
	first []int32 // where each cell's samples begin in list
	list  []loopCellSample
}

// loopCellSample is one of the loop's samples, each coordinate as a share of
// the attractor's size.
type loopCellSample struct {
	at     state4
	along  state4 // a unit along the loop
	sample int32
}

const (
	// loopCellsAcross is how many cells an attractor is across: a sample is
	// certain to be found from as far off as one of them is wide.
	loopCellsAcross = 20
	// loopCellsApart is how far apart along the loop the samples in the cells
	// are, in cells. Between two of them Newton's method finds the place.
	loopCellsApart = 0.3
)

// fill sorts l's samples into cells by their first three coordinates.
func (c *loopCells) fill(l *Loop) {
	for k := range 3 {
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, p := range l.at {
			lo, hi = min(lo, p[k]), max(hi, p[k])
		}
		cell := l.ext[k] / loopCellsAcross
		c.lo[k], c.per[k] = lo-1.5*cell, 1/cell
		c.n[k] = int((hi-lo)/cell) + 4
	}
	in := make([][]loopCellSample, c.n[0]*c.n[1]*c.n[2])
	var last state4
	for i, p := range l.at {
		var s loopCellSample
		far := 0.0
		for k := range p {
			s.at[k] = p[k] / l.ext[k]
			far += (s.at[k] - last[k]) * (s.at[k] - last[k])
		}
		if i > 0 && far < loopCellsApart*loopCellsApart/(loopCellsAcross*loopCellsAcross) {
			continue
		}
		size := 0.0
		for k := range p {
			s.along[k] = l.along[i][k] / l.ext[k]
			size += s.along[k] * s.along[k]
		}
		for k := range p {
			s.along[k] /= math.Sqrt(max(size, 1e-300))
		}
		s.sample, last = int32(i), s.at //nolint:gosec // a loop has thousands of samples
		var at [3]int
		for k := range 3 {
			at[k] = int((p[k] - c.lo[k]) * c.per[k])
		}
		for x := max(at[0]-1, 0); x <= min(at[0]+1, c.n[0]-1); x++ {
			for y := max(at[1]-1, 0); y <= min(at[1]+1, c.n[1]-1); y++ {
				for z := max(at[2]-1, 0); z <= min(at[2]+1, c.n[2]-1); z++ {
					j := (x*c.n[1]+y)*c.n[2] + z
					in[j] = append(in[j], s)
				}
			}
		}
	}
	c.first = make([]int32, len(in)+1)
	c.list = c.list[:0]
	for j, s := range in {
		c.list = append(c.list, s...)
		c.first[j+1] = int32(len(c.list)) //nolint:gosec // as above
	}
}

// near are the samples that may be nearest v.
func (c *loopCells) near(v *state4) []loopCellSample {
	j := 0
	for k := range 3 {
		f := (v[k] - c.lo[k]) * c.per[k]
		if !(f >= 0 && f < float64(c.n[k])) {
			return nil
		}
		j = j*c.n[k] + int(f)
	}
	return c.list[c.first[j]:c.first[j+1]]
}

// loopPlace is a place along the loop, in samples, near a point off it.
type loopPlace struct {
	pos float64
	at  state4  // the loop there
	off float64 // how far the point is from it, as a share of the attractor's size
}

// nearest is the loop's place nearest v, or false where v is nowhere near.
func (l *Loop) nearest(v *state4) (p loopPlace, ok bool) {
	list := l.cells.near(v)
	if len(list) == 0 {
		return p, false
	}
	x, y, z, w := v[0]*l.per[0], v[1]*l.per[1], v[2]*l.per[2], v[3]*l.per[3]
	const apart = loopCellsApart / loopCellsAcross
	best, from := math.Inf(1), int32(0)
	for i := range list {
		s := &list[i]
		a, b, c, d := x-s.at[0], y-s.at[1], z-s.at[2], w-s.at[3]
		// How far off the line of the loop through the sample, which is nearer
		// the truth than how far from the sample.
		g := a*a + b*b + c*c + d*d
		if t := a*s.along[0] + b*s.along[1] + c*s.along[2] + d*s.along[3]; t < apart && t > -apart {
			g -= t * t
		}
		if g < best {
			best, from = g, s.sample
		}
	}
	const reach = 1.1 / loopCellsAcross
	if best > reach*reach {
		return p, false
	}
	return l.settle(v, float64(from), 4), true
}

// settle moves along the loop from pos to where v is square on to it, by turns
// of Newton's method.
func (l *Loop) settle(v *state4, pos float64, turns int) (p loopPlace) {
	n := len(l.at)
	for ; ; turns-- {
		i := int(math.Floor(pos))
		s := pos - float64(i)
		if i < 0 || i >= n {
			if i %= n; i < 0 {
				i += n
			}
			pos = float64(i) + s
		}
		p.at = l.between(i, s)
		if turns == 0 {
			break
		}
		j := i + 1
		if j == n {
			j = 0
		}
		a, b := &l.along[i], &l.along[j]
		num, den := 0.0, 0.0
		for k := range 4 {
			t := (a[k] + (b[k]-a[k])*s) * l.step * l.per[k]
			num += (v[k] - p.at[k]) * l.per[k] * t
			den += t * t
		}
		if !(den > 0) {
			break
		}
		move := num / den
		if move > 40 { // comparisons: min and max are slow in wasm
			move = 40
		} else if move < -40 {
			move = -40
		}
		pos += move
	}
	p.pos = pos
	for k := range 4 {
		d := (v[k] - p.at[k]) * l.per[k]
		p.off += d * d
	}
	p.off = math.Sqrt(p.off)
	return p
}
