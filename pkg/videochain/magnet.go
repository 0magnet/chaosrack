package videochain

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/tubemagnet"
)

// The magnet at the tube (pkg/tubemagnet) on a color picture. The three beams fly at
// three angles, so that it throws them apart a little. It has them come through the
// shadow mask aslant as well, and as it throws a beam farther, that beam lands on its
// neighbor's dots of phosphor, on the next one's, and on its own again.

const (
	// magnetApart is how much farther than green the magnet throws blue, and red less.
	magnetApart = 0.03
	// landingApart is the same for where they land among the dots, and landingRound how
	// far the beam is thrown, in halves of the height, as it goes once round the three.
	landingApart, landingRound = 0.1, 0.35
)

// landingWays are the three ways across the dots of a shadow mask, which stand in
// triangles.
var landingWays = [3][2]float64{{0, 1}, {-math.Sqrt(3) / 2, -0.5}, {math.Sqrt(3) / 2, -0.5}}

// landing is how much of beam gun lands on each of the three colors where the magnet
// throws it by dx and dy. They add up to 1, and unthrown it is all on its own.
func landing(gun int, dx, dy float64) (on [3]float32) {
	turn := 2 * math.Pi / landingRound * (1 + landingApart*float64(gun-1))
	var c, s float64
	for _, way := range landingWays {
		sin, cos := math.Sincos(turn * (way[0]*dx + way[1]*dy))
		c, s = c+cos, s+sin
	}
	for k := range on {
		sin, cos := math.Sincos(2 * math.Pi / 3 * float64(k-gun))
		on[k] = float32(max(1.0/3+2.0/9*(c*cos-s*sin), 0))
	}
	return on
}

// magnetPlaces are where each beam was aimed for each pixel and what it lights there,
// kept while the magnet stands: green's throw, and three weights for each beam.
type magnetPlaces struct {
	of     [8]float32
	thrown []float32
}

const magnetNumbers = 2 + 9

// Bend is where the magnet has the places of the picture come from.
type Bend struct {
	poles  [2]tubemagnet.Pole
	aspect float64
}

// Bend is that of a w by h picture.
func (s Settings) Bend(w, h int) Bend {
	step := s.Step(0, w, h)
	return step.bend()
}

func (s *Step) bend() Bend {
	b := Bend{aspect: float64(s[stepAspect])}
	for i := range b.poles {
		p := s[stepPole+4*i:]
		b.poles[i] = tubemagnet.Pole{X: float64(p[0]), Y: float64(p[1]), Distance: float64(p[2]), Strength: float64(p[3])}
	}
	return b
}

// Up reports whether there is a magnet at all.
func (b *Bend) Up() bool { return b.poles[0].Strength != 0 }

// The places that BendPlaces works out, across and down.
const (
	bendWide = 64
	bendHigh = 48
)

// BendPlaces are a Bend's at every place, worked out at some and mixed between them.
type BendPlaces struct {
	of     Bend
	thrown []float32
}

// Take has them be those of b.
func (p *BendPlaces) Take(b Bend) {
	if p.of == b {
		return
	}
	p.of = b
	if b.poles[0].Strength == 0 {
		return
	}
	if p.thrown == nil {
		p.thrown = make([]float32, 2*(bendWide+1)*(bendHigh+1))
	}
	for i := range len(p.thrown) / 2 {
		x, y := float64(i%(bendWide+1))/bendWide, float64(i/(bendWide+1))/bendHigh
		dx, dy := tubemagnet.Thrown(b.poles, (2*x-1)*b.aspect, 1-2*y)
		p.thrown[2*i], p.thrown[2*i+1] = float32(dx/2/b.aspect), float32(dy/2)
	}
}

// From is the place that the magnet throws to u, v, 0 to 1 across and down from the top
// left. It is out of the picture where the tube stays dark.
func (p *BendPlaces) From(u, v float32) (fromU, fromV float32) {
	du, dv := p.at(u, v)
	return u - du, v + dv
}

// Lands is where the magnet throws a beam that is aimed at u, v, as far as it throws the
// one that lands there.
func (p *BendPlaces) Lands(u, v float32) (toU, toV float32) {
	du, dv := p.at(u, v)
	return u + du, v - dv
}

func (p *BendPlaces) at(u, v float32) (du, dv float32) {
	if p.of.poles[0].Strength == 0 {
		return 0, 0
	}
	x, y := min(max(u, 0), 1)*bendWide, min(max(v, 0), 1)*bendHigh
	i, j := min(int(x), bendWide-1), min(int(y), bendHigh-1)
	x, y = x-float32(i), y-float32(j)
	at := p.thrown[2*(j*(bendWide+1)+i):]
	under := at[2*(bendWide+1):]
	var d [2]float32
	for k := range d {
		d[k] = (at[k]*(1-x)+at[k+2]*x)*(1-y) + (under[k]*(1-x)+under[k+2]*x)*y
	}
	return d[0], d[1]
}

// Straight is the picture Next made last as it was before the magnet, new each time.
func (c *Chain) Straight() []byte {
	out := make([]byte, 4*c.w*c.h)
	c.rows(func(y int) {
		to := out[4*c.w*(c.h-1-y):]
		for i, one := range c.kept[0][4*c.w*y : 4*c.w*(y+1)] {
			to[i] = byte(min(max(one, 0), 1)*255 + 0.5)
		}
	})
	return out
}

// magnetTake works them out if the magnet has moved.
func (c *Chain) magnetTake(s *Step) {
	m := &c.magnet
	of := [8]float32(s[stepPole:])
	if m.thrown != nil && m.of == of {
		return
	}
	m.of = of
	if m.thrown == nil {
		m.thrown = make([]float32, magnetNumbers*c.w*c.h)
	}
	bend := s.bend()
	poles, aspect := bend.poles, bend.aspect
	c.rows(func(y int) {
		at := (float64(y)+0.5)/float64(c.h)*2 - 1
		for x := range c.w {
			out := m.thrown[magnetNumbers*(y*c.w+x):][:magnetNumbers]
			dx, dy := tubemagnet.Thrown(poles, ((float64(x)+0.5)/float64(c.w)*2-1)*aspect, at)
			out[0], out[1] = float32(dx/2/aspect), float32(dy/2)
			for gun := range 3 {
				on := landing(gun, dx, dy)
				copy(out[2+3*gun:], on[:])
			}
		}
	})
}

// bend makes row y of what the tube shows out of the new picture.
func (c *Chain) bend(y int, s *Step) {
	now, out := c.kept[0], c.out[4*c.w*(c.h-1-y):]
	v := (float32(y) + 0.5) / float32(c.h)
	glass := float32(1) // where the beam does not go the tube is dark
	if s[stepKey] > 0 {
		glass = 0
	}
	for x := range c.w {
		m := c.magnet.thrown[magnetNumbers*(y*c.w+x):][:magnetNumbers]
		u := (float32(x) + 0.5) / float32(c.w)
		p := [4]float32{3: glass}
		for gun := range 3 {
			far := 1 + magnetApart*float32(gun-1)
			a, b := u-far*m[0], v-far*m[1]
			if a < 0 || a > 1 || b < 0 || b > 1 {
				continue
			}
			aimed := pixelBetween(now, c.w, c.h, a, b)
			for k := range 3 {
				p[k] += aimed[gun] * m[2+3*gun+k]
			}
			if gun == 1 {
				p[3] = aimed[3]
			}
		}
		for k, one := range p {
			out[4*x+k] = byte(min(max(one, 0), p[3], 1)*255 + 0.5)
		}
	}
}
