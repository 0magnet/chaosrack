package effectchain

import "math"

// filterOctaves is how far DPTH swings the filter either way at 1.
const filterOctaves = 3

// filter is the filter sweep: a resonant filter whose edge a slow sine moves
// (the state variable filter of Zavalishin, The Art of VA Filter Design, 4).
type filter struct {
	sweep swing
	edge  ramp // as the integrators take it
	a, b  [2]float64
}

func newFilter() *filter { return &filter{} }

func (f *filter) start(b *block) {
	f.sweep.start(0)
	clear(f.a[:])
	clear(f.b[:])
	f.edge.start(f.edgeNow(b))
}

func (f *filter) edgeNow(b *block) float64 {
	return edgeOf(b.now[FilterCutoff]*math.Pow(2, filterOctaves*b.now[FilterDepth]*f.sweep.now), b.rate)
}

func (f *filter) run(b *block) {
	if b.from == 0 {
		f.sweep.next(b.now[FilterRate], 0, b.rate)
		f.edge.next(f.edgeNow(b))
	}
	for i := range b.n {
		kind := b.at(FilterKind, i)
		low := max(0, 1-kind)
		band := max(0, 1-math.Abs(kind-1))
		high := max(0, kind-1)
		resonance := b.at(FilterResonance, i)
		damp := 2 - 1.9*resonance
		gain := 1 - 0.4*resonance
		g := f.edge.at(b.from + i)
		whole := 1 / (1 + g*(g+damp))
		for side := range 2 {
			x := b.l
			if side == 1 {
				x = b.r
			}
			hp := (x[i] - (g+damp)*f.a[side] - f.b[side]) * whole
			bp := g*hp + f.a[side]
			lp := g*bp + f.b[side]
			f.a[side] = g*hp + bp
			f.b[side] = g*bp + lp
			x[i] = gain * (low*lp + band*damp*bp + high*hp)
		}
	}
}
