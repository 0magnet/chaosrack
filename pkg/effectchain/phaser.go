package effectchain

import "math"

const (
	phaserStages  = 6 // two for a notch
	phaserOctaves = 2 // how far DPTH swings the notches either way at 1
)

// phaser adds the sound to itself through allpass stages, each a quarter turn
// late at the center, which leaves notches that a slow sine moves.
type phaser struct {
	sides [2]phaserSide
}

type phaserSide struct {
	sweep swing
	coef  ramp
	past  [phaserStages]float64
	last  float64
}

func newPhaser() *phaser { return &phaser{} }

func (p *phaser) start(b *block) {
	for i := range p.sides {
		s := &p.sides[i]
		s.sweep.start(b.now[PhaserWidth] / 2 * float64(i))
		s.coef.start(s.coefNow(b))
		clear(s.past[:])
		s.last = 0
	}
}

// coefNow is the stages' coefficient as the tick ends.
func (s *phaserSide) coefNow(b *block) float64 {
	t := edgeOf(b.now[PhaserCenter]*math.Pow(2, phaserOctaves*b.now[PhaserDepth]*s.sweep.now), b.rate)
	return (t - 1) / (t + 1)
}

func (p *phaser) run(b *block) {
	p.sides[0].run(b, b.l, 0)
	p.sides[1].run(b, b.r, b.now[PhaserWidth]/2)
}

func (s *phaserSide) run(b *block, x []float64, lead float64) {
	if b.from == 0 {
		s.sweep.next(b.now[PhaserRate], lead, b.rate)
		s.coef.next(s.coefNow(b))
	}
	for i := range b.n {
		back := b.at(PhaserFeedback, i)
		a := s.coef.at(b.from + i)
		in := x[i] + back*s.last
		v := in
		for k := range phaserStages {
			y := a*v + s.past[k]
			s.past[k] = v - a*y
			v = y
		}
		s.last = v
		x[i] = combGain(back) * (in + v)
	}
}
