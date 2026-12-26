package effectchain

import "math"

// shifterBackSeconds is how late what FBK puts back in is.
const shifterBackSeconds = 0.03

// shifterStages are the squared poles of the two rows of allpass stages, a
// quarter turn apart from 20 Hz up (Olli Niemitalo, Hilbert transform, 2003).
var shifterStages = [8]float64{
	0.6923878 * 0.6923878, 0.9360654322959 * 0.9360654322959, 0.9882295226860 * 0.9882295226860, 0.9987488452737 * 0.9987488452737,
	0.4021921162426 * 0.4021921162426, 0.8561710882420 * 0.8561710882420, 0.9722909545651 * 0.9722909545651, 0.9952884791278 * 0.9952884791278,
}

// shifter moves every partial by the same number of hertz, by turning the
// sound and itself a quarter turn late round each other.
type shifter struct {
	phase float64
	sides [2]shifterSide
}

type shifterSide struct {
	back *line
	// in and out are what went into and came out of each stage, one sample and
	// two samples ago.
	in, out [16]float64
	late    float64
}

func newShifter(rate float64) *shifter {
	s := &shifter{}
	for i := range s.sides {
		s.sides[i].back = newLine(int(shifterBackSeconds * rate))
	}
	return s
}

func (s *shifter) start(_ *block) {
	s.phase = 0
	for i := range s.sides {
		p := &s.sides[i]
		p.back.clear()
		clear(p.in[:])
		clear(p.out[:])
		p.late = 0
	}
}

func (s *shifter) run(b *block) {
	for i := range b.n {
		s.phase += b.at(ShifterHertz, i) / b.rate
		s.phase -= math.Floor(s.phase)
		c := math.Cos(turn * s.phase)
		q := math.Sin(turn * s.phase)
		back := b.at(ShifterFeedback, i)
		b.l[i] = s.sides[0].next(b.l[i], back, c, q)
		b.r[i] = s.sides[1].next(b.r[i], back, c, q)
	}
}

// next is a sample shifted, c and q being the turn's cosine and sine.
func (p *shifterSide) next(x, back, c, q float64) float64 {
	x += back * bent(p.back.back(len(p.back.past)-1))
	straight := p.late
	p.late = p.row(0, x)
	y := straight*c + p.row(4, x)*q
	p.back.put(y)
	return y
}

// row is x through the four stages from first.
func (p *shifterSide) row(first int, x float64) float64 {
	for k := first; k < first+4; k++ {
		y := shifterStages[k]*(x+p.out[2*k+1]) - p.in[2*k+1]
		p.in[2*k+1] = p.in[2*k]
		p.in[2*k] = x
		p.out[2*k+1] = p.out[2*k]
		p.out[2*k] = y
		x = y
	}
	return x
}
