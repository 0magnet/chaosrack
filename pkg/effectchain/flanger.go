package effectchain

// flangerSeconds is the longest the copy is late: TIME at its top, swung.
const flangerSeconds = 0.025

// flanger adds the sound to itself a few milliseconds late, which leaves
// notches evenly apart, and a slow sine moves how late.
type flanger struct {
	sides [2]flangerSide
}

type flangerSide struct {
	sweep swing
	past  *line
	late  ramp // in samples
}

func newFlanger(rate float64) *flanger {
	f := &flanger{}
	for i := range f.sides {
		f.sides[i].past = newLine(int(flangerSeconds * rate))
	}
	return f
}

func (f *flanger) start(b *block) {
	for i := range f.sides {
		s := &f.sides[i]
		s.sweep.start(b.now[FlangerWidth] / 2 * float64(i))
		s.past.clear()
		s.late.start(s.lateNow(b))
	}
}

// lateNow is how many samples late the copy is as the tick ends.
func (s *flangerSide) lateNow(b *block) float64 {
	return max(2, b.now[FlangerTime]/1000*(1+0.95*b.now[FlangerDepth]*s.sweep.now)*b.rate)
}

func (f *flanger) run(b *block) {
	f.sides[0].run(b, b.l, 0)
	f.sides[1].run(b, b.r, b.now[FlangerWidth]/2)
}

func (s *flangerSide) run(b *block, x []float64, lead float64) {
	if b.from == 0 {
		s.sweep.next(b.now[FlangerRate], lead, b.rate)
		s.late.next(s.lateNow(b))
	}
	for i := range b.n {
		back := b.at(FlangerFeedback, i)
		late := s.past.read(s.late.at(b.from + i))
		in := x[i] + back*late
		s.past.put(in)
		x[i] = combGain(back) * (in + late)
	}
}
