package videochain

import "math"

// blurMost is the most rows or columns that a blur reaches to either side.
const blurMost = 32

// blurs are the picture before, small and blurred, as the feedback needs it: row 0 the
// bottom, four numbers a pixel.
type blurs struct {
	w, h         int
	small, along []float32
	soft, wide   []float32
}

// blur makes them out of was.
func (c *Chain) blur(was []float32, s *Step) {
	b := &c.blurs
	if w, h := smallSize(c.w, c.h); b.w != w || b.h != h {
		*b = blurs{w: w, h: h}
		for _, p := range []*[]float32{&b.small, &b.along, &b.soft, &b.wide} {
			*p = make([]float32, 4*w*h)
		}
	}
	rowsShared(b.h, func(y int) {
		for x := range b.w {
			var sum [4]float32
			for k := range 4 {
				u, v := (float32(x)+0.25+0.5*float32(k%2))/float32(b.w), (float32(y)+0.25+0.5*float32(k/2))/float32(b.h)
				for i, one := range pixelBetween(was, c.w, c.h, u, v) {
					sum[i] += one / 4
				}
			}
			copy(b.small[4*(y*b.w+x):], sum[:])
		}
	})
	b.smooth(b.soft, s[stepBlur])
	if s[stepNegative] > 0 {
		b.smooth(b.wide, s[stepBlurWide])
	}
}

// smooth makes to out of the small picture, blurred by rows rows of it.
func (b *blurs) smooth(to []float32, rows float32) {
	if rows <= 0 {
		copy(to, b.small)
		return
	}
	reach := blurReach(rows)
	weights := make([]float32, reach+1)
	sum := float32(0)
	for i := range weights {
		weights[i] = float32(math.Exp(-float64(i*i) / float64(2*rows*rows)))
		sum += weights[i]
		if i > 0 {
			sum += weights[i]
		}
	}
	for i := range weights {
		weights[i] /= sum
	}
	pass := func(to, from []float32, y, dx, dy int) {
		for x := range b.w {
			var out [4]float32
			for i, k := range weights {
				p := 4 * (min(y+i*dy, b.h-1)*b.w + min(x+i*dx, b.w-1))
				q := 4 * (max(y-i*dy, 0)*b.w + max(x-i*dx, 0))
				if i == 0 {
					k /= 2
				}
				for j := range out {
					out[j] += k * (from[p+j] + from[q+j])
				}
			}
			copy(to[4*(y*b.w+x):], out[:])
		}
	}
	rowsShared(b.h, func(y int) { pass(b.along, b.small, y, 1, 0) })
	rowsShared(b.h, func(y int) { pass(to, b.along, y, 0, 1) })
}

// blurReach is how far to either side a blur of rows rows reaches.
func blurReach(rows float32) int { return min(int(math.Ceil(2.6*float64(rows))), blurMost) }

// softened is p, the picture before at u and v, with the feedback's FOCUS and NEGATIVE.
func (b *blurs) softened(p [4]float32, u, v float32, s *Step) [4]float32 {
	soft, much := pixelBetween(b.soft, b.w, b.h, u, v), min(s[stepBlur], 1)
	for i := range soft {
		soft[i] = p[i] + much*(soft[i]-p[i])
	}
	if n := s[stepNegative]; n > 0 {
		wide := pixelBetween(b.wide, b.w, b.h, u, v)
		for i := range 3 {
			one := soft[i] + n*(maskContrast*(soft[i]-wide[i])+0.5*wide[3]-wide[i])
			soft[i] = min(max(one, 0), soft[3])
		}
	}
	for i := range p {
		p[i] += s[stepCatch] * (soft[i] - p[i])
	}
	return p
}
