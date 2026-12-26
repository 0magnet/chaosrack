package flame

import (
	"image"
	"math"
)

// paletteSteps is how many colors a palette has here, as section 5 has them.
const paletteSteps = 256

// Light is how the counts are made into a picture.
type Light struct {
	// Palette is the colors a map's place picks from, 0 to 1 a channel.
	Palette [paletteSteps][3]float32
	// Gamma lifts what is dim, and Vibrancy is how much of that keeps the colors as
	// they are and does not wash them out, 0 to 1 (section 6).
	Gamma, Vibrancy float64
}

// cell is the colors of the points that came to it, added up, and how many there
// were: the three channels and the alpha of section 5.
type cell [4]float32

// counts are cells in rows from the bottom up.
type counts struct {
	w, h int
	cell []cell
}

// sized makes c w by h cells, empty.
func (c *counts) sized(w, h int) {
	if c.w, c.h = w, h; len(c.cell) != w*h {
		c.cell = make([]cell, w*h)
		return
	}
	clear(c.cell)
}

// histogram is where the points have been, and the same in cells twice and four
// times as wide: where hits are few, those say how many there should be.
type histogram struct {
	fine, wide, widest counts
	half               [2]float64 // from the picture's middle to its edges
	hits               float64
}

// play has w take n steps of g, and counts where it comes to.
func (h *histogram) play(w *walker, g *game, palette *[paletteSteps][3]float32, n int) {
	across := float64(h.fine.w) / (2 * h.half[0]) * g.scale
	up := float64(h.fine.h) / (2 * h.half[1]) * g.scale
	left, bottom := g.x*across-float64(h.fine.w)/2, g.y*up-float64(h.fine.h)/2
	wide, high, cells := uint(h.fine.w), uint(h.fine.h), h.fine.cell //nolint:gosec // never below 0
	for range n {
		w.next(g)
		if w.dropped > 0 {
			w.dropped--
			continue
		}
		// Rounded down, for a place just off the edge not to be counted on it.
		x, y := math.Floor(w.x*across-left), math.Floor(w.y*up-bottom)
		i, j := uint(int64(x)), uint(int64(y)) //nolint:gosec // below 0 is past the end, and skipped
		if i >= wide || j >= high {
			continue
		}
		c, p := &cells[j*wide+i], &palette[int(w.color*(paletteSteps-1)+0.5)&(paletteSteps-1)]
		c[0] += p[0]
		c[1] += p[1]
		c[2] += p[2]
		c[3]++
	}
	h.hits += float64(n)
}

// widen adds c up in cells twice as wide.
func (c *counts) widen(to *counts) {
	to.sized(c.w/2, c.h/2)
	for j := range to.h {
		a := c.cell[2*j*c.w:][:c.w]
		b := c.cell[(2*j+1)*c.w:][:c.w]
		out := to.cell[j*to.w:][:to.w]
		for i := range out {
			p, q, r, s := &a[2*i], &a[2*i+1], &b[2*i], &b[2*i+1]
			if p[3]+q[3]+r[3]+s[3] == 0 {
				continue
			}
			for k := range out[i] {
				out[i][k] = p[k] + q[k] + r[k] + s[k]
			}
		}
	}
}

const (
	// LogFrom is how much brighter a count of the picture's mean is than the
	// straight part of the logarithm, and LogFull how many times the mean is fully
	// lit.
	LogFrom = 4.0
	LogFull = 400.0
	// FewHits is a count that is taken as it is. A lower one is made up from the
	// wider cells round it, as section 8's filter is wider where hits are few.
	FewHits = 12
	// EdgeFrom is how far out the picture is whole, 1 being its edge, where it has
	// faded to nothing: a flame has no end, and would be cut off by a rectangle.
	EdgeFrom = 0.72

	gammaSteps = 1024
	logCounts  = 2048
)

// painter makes the picture from the counts, some rows at a time.
type painter struct {
	vibrant float32
	gamma   [gammaSteps + 2]float32 // a light's brightness after gamma
	log     [logCounts]float32      // how bright a count is
	from    *counts                 // the cells that are the picture's
	above   [2]*counts              // and the wider ones
	mean    float64                 // hits a cell of from, spread evenly
}

// begin readies the painter for a picture of h, whose size it returns: whole, or of
// the wider cells.
func (p *painter) begin(h *histogram, light *Light, whole bool) (int, int) {
	p.vibrant = float32(min(max(light.Vibrancy, 0), 1))
	for i := range p.gamma {
		p.gamma[i] = float32(math.Pow(float64(i)/gammaSteps, 1/max(light.Gamma, 0.1)))
	}
	h.fine.widen(&h.wide)
	h.wide.widen(&h.widest)
	p.from, p.above = &h.wide, [2]*counts{&h.widest}
	if whole {
		p.from, p.above = &h.fine, [2]*counts{&h.wide, &h.widest}
	}
	p.mean = h.hits / float64(p.from.w*p.from.h)
	for i := range p.log {
		p.log[i] = float32(p.bright(float64(i)))
	}
	return p.from.w, p.from.h
}

// bright is how bright a count is, 0 to 1 (section 4).
func (p *painter) bright(count float64) float64 {
	return min(math.Log1p(LogFrom*count/max(p.mean, 1e-9))/math.Log1p(LogFrom*LogFull), 1)
}

// lifted is brightness b after gamma.
func (p *painter) lifted(b float32) float32 {
	at := min(max(b, 0), 1) * gammaSteps
	i := int(at)
	return p.gamma[i] + (p.gamma[i+1]-p.gamma[i])*(at-float32(i))
}

// rows paints the picture's rows from to to, counted from the top.
func (p *painter) rows(pic *image.RGBA, from, to int) {
	l := p.from
	across := make([]float32, l.w) // the fourth power of how far out each column is
	for i := range across {
		across[i] = outward(i, l.w)
	}
	for row := from; row < to; row++ {
		j := l.h - 1 - row
		out := pic.Pix[row*pic.Stride:][:l.w*4]
		up := outward(j, l.h)
		line := l.cell[j*l.w:][:l.w]
		for i := range line {
			c := line[i]
			if c[3] < FewHits {
				c = p.spread(c, i, j)
			}
			o := out[4*i:][:4]
			n := c[3]
			if n <= 0 {
				o[0], o[1], o[2], o[3] = 0, 0, 0, 0
				continue
			}
			var lit float32
			if n < logCounts-1 {
				m := int(n)
				lit = p.log[m] + (p.log[m+1]-p.log[m])*(n-float32(m))
			} else {
				lit = float32(p.bright(float64(n)))
			}
			if out := up + across[i]; out > EdgeFrom*EdgeFrom*EdgeFrom*EdgeFrom {
				lit *= edge(out)
			}
			keep, top, after := 1/n, float32(0), p.lifted(lit)
			for a := range 3 {
				v := c[a] * keep
				if p.vibrant < 1 {
					v = p.vibrant*v*after + (1-p.vibrant)*p.lifted(v*lit)
				} else {
					v *= after
				}
				v = min(v, 1)
				top = max(top, v)
				o[a] = uint8(v*255 + 0.5)
			}
			o[3] = uint8(top*255 + 0.5)
		}
	}
}

// spread is c, the few hits of the picture's cell i, j, with the wider cells round
// it making up for how few they are.
func (p *painter) spread(c cell, i, j int) cell {
	w := p.above[0].between(2*i+1, 2*j+1, 4)
	if p.above[1] != nil && w[3] < FewHits {
		w = share(w, p.above[1].between(2*i+1, 2*j+1, 8))
	}
	return share(c, w)
}

// share is c where it is to be trusted and the part of w, the four times as large
// cell round it, that would be its own where not. It is once it has enough hits, or
// would have if it were like the cells round it: it is then empty for a reason.
func share(c, w cell) cell {
	own := min(max(c[3], w[3]/4)/FewHits, 1)
	for k := range c {
		c[k] = c[k]*own + w[k]*(1-own)/4
	}
	return c
}

// between is the counts at i, j, given in parts of these cells, between the four
// nearest.
func (c *counts) between(i, j, parts int) (sum cell) {
	i, j = i+parts/2, j+parts/2
	x, y := i/parts, j/parts
	right, above := float32(i%parts)/float32(parts), float32(j%parts)/float32(parts)
	left, nearX := max(x-1, 0), min(x, c.w-1)
	below, nearY := max(y-1, 0), min(y, c.h-1)
	p, q := &c.cell[below*c.w+left], &c.cell[below*c.w+nearX]
	r, s := &c.cell[nearY*c.w+left], &c.cell[nearY*c.w+nearX]
	if p[3]+q[3]+r[3]+s[3] == 0 {
		return sum
	}
	for k := range sum {
		low, high := p[k]+(q[k]-p[k])*right, r[k]+(s[k]-r[k])*right
		sum[k] = low + (high-low)*above
	}
	return sum
}

// outward is the fourth power of how far out cell i of n is, 1 at the edge: two of
// them added up go round a rectangle with its corners well rounded.
func outward(i, n int) float32 {
	at := (2*float32(i)+1)/float32(n) - 1
	return at * at * at * at
}

// edge is how much is left of the light so far out, by outward's two parts.
func edge(out float32) float32 {
	at := (1 - float32(math.Sqrt(math.Sqrt(float64(out))))) / (1 - EdgeFrom)
	at = min(max(at, 0), 1)
	return at * at * (3 - 2*at)
}
