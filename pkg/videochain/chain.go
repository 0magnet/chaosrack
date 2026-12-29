package videochain

import (
	"math"
	"runtime"
	"sync"
)

// Chain is the effects on this machine's processor, for a rack that is no page. It
// gives the picture that Script does.
type Chain struct {
	w, h int
	// shaped is the new picture folded, keyed and turned, and kept the last two
	// made of it: four numbers a pixel, premultiplied, row 0 the bottom.
	shaped []float32
	kept   [2][]float32
	out    []byte

	// places is where in the picture the mirror has each pixel, kept while it stands.
	places    []float32
	placesFor [4]float32

	levels levels
	blurs  blurs
	magnet magnetPlaces
}

// Forget has the next picture be the first.
func (c *Chain) Forget() { *c = Chain{} }

// Next is the picture of w by h pixels, 4 bytes each with row 0 the top, with the
// effects on it, as step says. While goes is false no time goes by: it is the last
// picture again at other knobs. The colors are premultiplied. The bytes are new each
// time.
func (c *Chain) Next(pix []byte, w, h int, step Step, goes bool) []byte {
	if len(pix) < 4*w*h || w <= 0 || h <= 0 {
		return nil
	}
	if c.w != w || c.h != h {
		*c = Chain{w: w, h: h, shaped: make([]float32, 4*w*h)}
		c.kept = [2][]float32{make([]float32, 4*w*h), make([]float32, 4*w*h)}
	}
	if goes {
		c.kept[0], c.kept[1] = c.kept[1], c.kept[0]
	}
	c.out = make([]byte, 4*w*h)
	folded := step[stepFold] > 0
	if of := [4]float32{step[stepFold], step[stepFoldAngle]}; folded && (c.places == nil || c.placesFor != of) {
		c.places, c.placesFor = make([]float32, 2*w*h), of
		c.rows(func(y int) { c.fold(y, &step) })
	}
	if step.leveled() {
		c.levels.take(&step)
	}
	c.rows(func(y int) { c.shape(y, pix, &step, folded) })
	if step.blurred() {
		c.blur(c.kept[1], &step)
	}
	c.rows(func(y int) { c.remember(y, &step) })
	if step.magnetized() {
		c.magnetTake(&step)
		c.rows(func(y int) { c.bend(y, &step) })
	}
	return c.out
}

// rows has do make every row, on as many processors as there are.
func (c *Chain) rows(do func(y int)) { rowsShared(c.h, do) }

// rowsShared is do for each of high rows, on as many processors as there are.
func rowsShared(high int, do func(y int)) {
	n := min(runtime.GOMAXPROCS(0), high)
	var wait sync.WaitGroup
	for k := range n {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for y := high * k / n; y < high*(k+1)/n; y++ {
				do(y)
			}
		}()
	}
	wait.Wait()
}

// fold works out where the mirror has the pixels of row y.
func (c *Chain) fold(y int, s *Step) {
	n, angle, aspect := math.Pi/float64(s[stepFold]), float64(s[stepFoldAngle]), float64(s[stepAspect])
	back := func(x float64) float32 { return float32(1 - math.Abs(x-2*math.Floor(x/2)-1)) }
	for x := range c.w {
		px, py := ((float64(x)+0.5)/float64(c.w)-0.5)*aspect, (float64(y)+0.5)/float64(c.h)-0.5
		a := math.Atan2(px, py) - angle + n
		a -= 2 * n * math.Floor(a/(2*n))
		sin, cos := math.Sincos(math.Abs(a-n) + angle)
		out := math.Hypot(px, py)
		at := c.places[2*(y*c.w+x):]
		at[0], at[1] = back(out*sin/aspect+0.5), back(out*cos+0.5)
	}
}

// shape makes row y of shaped out of pix.
func (c *Chain) shape(y int, pix []byte, s *Step, folded bool) {
	row := c.shaped[4*y*c.w : 4*(y+1)*c.w]
	v := (float32(y) + 0.5) / float32(c.h)
	straight := pix[4*c.w*(c.h-1-y):]
	color := func(u, v float32) (r, g, b float32) { return c.color(pix, u, v) }
	leveled, much := s.leveled(), s[stepLevels+5]
	if leveled {
		color = func(u, v float32) (r, g, b float32) {
			r, g, b = c.color(pix, u, v)
			return c.levels.color(r, g, b, much)
		}
	}
	for x := range c.w {
		u := (float32(x) + 0.5) / float32(c.w)
		var r, g, b float32
		if folded {
			at := c.places[2*(y*c.w+x):]
			u, v = at[0], at[1]
			r, g, b = color(u, v)
		} else {
			r, g, b = float32(straight[4*x])/255, float32(straight[4*x+1])/255, float32(straight[4*x+2])/255
			if leveled {
				r, g, b = c.levels.color(r, g, b, much)
			}
		}
		a := float32(1)
		if s[stepKey] > 0 {
			a = keyed(r, g, b, s)
		}
		if d := s[stepSplit]; d > 0 {
			r, _, _ = color(u+d, v)
			_, _, b = color(u-d, v)
		}
		r, g, b = turned(r, g, b, s[stepHueCos], s[stepHueSin], 1)
		row[4*x], row[4*x+1], row[4*x+2], row[4*x+3] = r*a, g*a, b*a, a
	}
}

// color is pix at u and v, mixed of the four pixels nearest.
func (c *Chain) color(pix []byte, u, v float32) (r, g, b float32) {
	i, j, fx, fy := c.between(u, v)
	i1, j1 := min(max(i+1, 0), c.w-1), min(max(j+1, 0), c.h-1)
	i, j = max(i, 0), max(j, 0)
	low, high := pix[4*c.w*(c.h-1-j):], pix[4*c.w*(c.h-1-j1):]
	mix := func(k int) float32 {
		a, b := float32(low[4*i+k]), float32(low[4*i1+k])
		d, e := float32(high[4*i+k]), float32(high[4*i1+k])
		a, d = a+fx*(b-a), d+fx*(e-d)
		return (a + fy*(d-a)) / 255
	}
	return mix(0), mix(1), mix(2)
}

// between is the pixel left of and under u and v, -1 at the least, and how far
// over to the next ones they are.
func (c *Chain) between(u, v float32) (i, j int, fx, fy float32) { return between(c.w, c.h, u, v) }

func between(w, h int, u, v float32) (i, j int, fx, fy float32) {
	x, y := min(max(u, 0), 1)*float32(w)+0.5, min(max(v, 0), 1)*float32(h)+0.5
	i, j = int(x), int(y)
	fx, fy = x-float32(i), y-float32(j)
	return min(i-1, w-1), min(j-1, h-1), fx, fy
}

// keyed is how much is left of a color by the key.
func keyed(r, g, b float32, s *Step) float32 {
	y := lumaR*r + lumaG*g + lumaB*b
	u, v := chromaU*(b-y), chromaV*(r-y)
	m := float32(math.Sqrt(float64(u*u + v*v)))
	if m <= 0.04 {
		return 1
	}
	off := float32(math.Acos(float64(min(max((u*s[stepKeyU]+v*s[stepKeyV])/m, -1), 1))))
	return 1 - (1-smooth(s[stepKeyWide], s[stepKeyWide]+0.15, off))*smooth(0.04, 0.1, m)
}

func smooth(from, to, x float32) float32 {
	t := min(max((x-from)/(to-from), 0), 1)
	return t * t * (3 - 2*t)
}

// turned is a color with its hue turned, as bright as it was. One that would go
// past most, or under nothing, is paler for it.
func turned(r, g, b, cos, sin, most float32) (float32, float32, float32) {
	if sin == 0 {
		return r, g, b
	}
	y := lumaR*r + lumaG*g + lumaB*b
	u, v := chromaU*(b-y), chromaV*(r-y)
	db, dr := (u*cos-v*sin)/chromaU, (u*sin+v*cos)/chromaV
	dg := -(lumaR*dr + lumaB*db) / lumaG
	k := float32(1)
	for _, d := range [3]float32{dr, dg, db} {
		if room := most - y; d > 0 && d > room {
			k = min(k, room/d)
		} else if d < 0 && -d > y {
			k = min(k, y/-d)
		}
	}
	return y + k*dr, y + k*dg, y + k*db
}

// remember makes row y of the new picture: the edges, and what stays of the
// pictures before.
func (c *Chain) remember(y int, s *Step) {
	now, was := c.kept[0], c.kept[1]
	aspect := s[stepAspect]
	edges, feedback, trail := s[stepEdges] >= 0, s[stepFeedback], s[stepTrail]
	v := (float32(y)+0.5)/float32(c.h) - 0.5
	out := c.out[4*c.w*(c.h-1-y):]
	for x := range c.w {
		i := 4 * (y*c.w + x)
		p := [4]float32(c.shaped[i : i+4])
		if edges {
			p = c.edged(x, y, p, s)
		}
		best, most := p, float32(0)
		if feedback > 0 {
			u := ((float32(x)+0.5)/float32(c.w) - 0.5) * aspect * s[stepSmaller]
			w := v * s[stepSmaller]
			u, w = (u*s[stepTurnCos]+w*s[stepTurnSin])/aspect+0.5-s[stepSide], w*s[stepTurnCos]-u*s[stepTurnSin]+0.5-s[stepUp]
			if u >= 0 && u <= 1 && w >= 0 && w <= 1 {
				last := pixelBetween(was, c.w, c.h, u, w)
				if s.blurred() {
					last = c.blurs.softened(last, u, w, s)
				}
				best, most = mixed(p, last, best, feedback, s[stepFeedbackHueCos], s[stepFeedbackHueSin], most)
			}
		}
		if trail > 0 {
			best, _ = mixed(p, [4]float32(was[i:i+4]), best, trail, s[stepTrailHueCos], s[stepTrailHueSin], most)
		}
		copy(now[i:i+4], best[:])
		for k, one := range best {
			out[4*x+k] = byte(min(max(one, 0), 1)*255 + 0.5)
		}
	}
}

// edged is p, the pixel at x and y, with its edges in place of it, or over what MIX
// leaves of it.
func (c *Chain) edged(x, y int, p [4]float32, s *Step) [4]float32 {
	r := int(s[stepReach])
	left, right := 4*max(x-r, 0), 4*min(x+r, c.w-1)
	row := func(y int) []float32 { return c.shaped[4*c.w*min(max(y, 0), c.h-1):] }
	high, mid, low := row(y+r), row(y), row(y-r)
	for k := range 3 {
		a, b, d := high[left+k], high[4*x+k], high[right+k]
		g, h, i := low[left+k], low[4*x+k], low[right+k]
		across := d + 2*mid[right+k] + i - a - 2*mid[left+k] - g
		up := a + 2*b + d - g - 2*h - i
		edge := float32(math.Sqrt(float64(across*across+up*up))) * 0.25 * s[stepEdges] * p[3]
		p[k] = min(edge+s[stepEdgesMix]*p[k], p[3])
	}
	return p
}

// pixelBetween is the picture was, w by h, at u and v, mixed of the four pixels nearest.
func pixelBetween(was []float32, w, h int, u, v float32) (out [4]float32) {
	i, j, fx, fy := between(w, h, u, v)
	i1, j1 := min(max(i+1, 0), w-1), min(max(j+1, 0), h-1)
	i, j = max(i, 0), max(j, 0)
	low, high := was[4*w*j:], was[4*w*j1:]
	for k := range out {
		a, d := low[4*i+k], high[4*i+k]
		a, d = a+fx*(low[4*i1+k]-a), d+fx*(high[4*i1+k]-d)
		out[k] = a + fy*(d-a)
	}
	return out
}

// mixed is x with as much of h, its hue turned, as h is brighter and much says, or
// best where that adds more than it.
func mixed(x, h, best [4]float32, much, cos, sin, most float32) ([4]float32, float32) {
	h[0], h[1], h[2] = turned(h[0], h[1], h[2], cos, sin, h[3])
	over := lumaR*(h[0]-x[0]) + lumaG*(h[1]-x[1]) + lumaB*(h[2]-x[2])
	k := much * min(max(over*32, 0), 1)
	if k*over <= most {
		return best, most
	}
	for i := range 3 {
		x[i] += k * (h[i] - x[i])
	}
	x[3] += k * max(h[3]-x[3], 0)
	return x, k * over
}
