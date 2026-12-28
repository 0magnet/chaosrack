package rackhost

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// keySway is what the LFO's newer destinations and Wander's voltages do to a
// note: factors, 1 at rest. swell and index are gone over to sample by sample,
// a move every cutEvery samples being heard as a rasp.
type keySway struct {
	swell, index swayRamp
	ratio        float64 // the FM modulator's pitch
	parts        bool    // the partials have factors of their own
}

// swayRamp is a factor on its way to where it was last sent, there in cutEvery
// samples.
type swayRamp struct{ now, to, step float64 }

func (r *swayRamp) aim(to float64, start bool) {
	r.now, r.to = r.to, to
	if start {
		r.now = to
	}
	r.step = (r.to - r.now) / cutEvery
}

func (r *swayRamp) next() float64 {
	x := r.now
	r.now += r.step
	return x
}

func newKeySway() keySway {
	one := swayRamp{now: 1, to: 1}
	return keySway{swell: one, index: one, ratio: 1}
}

// sway moves the note as p's LFO, at x, Wander, at w, and the key's pressure say, and answers the
// factors its pitch and its cutoff are moved by beside the LFO's older ones.
func (v *keyVoice) sway(p *keysynth.Params, x float64, w *[3]float64, press float64) (bend, sweep float64) {
	start := v.n == 0
	bend, sweep = 1, 1
	swell, index, ratio := 1.0, 1.0, 1.0
	routes := [5]keysynth.SwayRoute{p.LFO.Route(), p.Sway[0], p.Sway[1], p.Sway[2], p.Expression.Press}
	xs := [5]float64{x, w[0], w[1], w[2], press}
	parts := false
	for i, r := range routes {
		if r.Depth == 0 {
			continue
		}
		switch r.Dest {
		case keysynth.LFODestPitch:
			if i > 0 {
				bend *= keysynth.CentsRatio(r.Cents(xs[i]))
			}
		case keysynth.LFODestFilter:
			if i > 0 {
				sweep *= keysynth.CentsRatio(r.Cents(xs[i]))
			}
		case keysynth.LFODestLevel:
			switch {
			case i == 4:
				swell *= r.PressFactor(xs[i])
			case i > 0:
				swell *= r.Factor(xs[i])
			}
		case keysynth.LFODestIndex:
			index *= r.Factor(xs[i])
		case keysynth.LFODestRatio:
			ratio *= keysynth.CentsRatio(r.Cents(xs[i]))
		}
		parts = parts || r.ToPartials()
	}
	v.swayed.swell.aim(swell, start)
	v.swayed.index.aim(index, start)
	v.swayed.ratio = ratio
	if !parts && !v.swayed.parts {
		return bend, sweep
	}
	settled := true
	for i := range v.parts {
		pt := &v.parts[i]
		f, cents := 1.0, 0.0
		for j, r := range routes {
			switch {
			case !r.ToPartials():
			case r.Dest == keysynth.LFODestInhm:
				cents += r.PartialCents(pt.number, xs[j])
			default:
				f *= keysynth.PartialFactor(v.body, r.Dest, pt.number, p.Strk, xs[j]*r.Depth)
			}
		}
		pt.sway.aim(f, start)
		settled = settled && pt.sway.now == 1 && f == 1
		if stretch := keysynth.CentsRatio(cents); stretch != pt.stretch {
			pt.stretch = stretch
			pt.sw, pt.cw = math.Sincos(pt.w * v.bend * stretch)
		}
	}
	v.swayed.parts = parts || !settled
	return bend, sweep
}
