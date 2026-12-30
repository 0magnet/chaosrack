package rackhost

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// The hand on the Keys (keysynth.Expression), as the page has it
// (keysexpression_js.go): the bend and the pressure every note follows, the
// slide each has of its own, and how bright its strike was.

// keyHand is a bank's bend and pressure on their way to where they are set,
// and their values through the buffer being made, one every cutEvery samples.
type keyHand struct {
	glide         keysynth.GlideNote
	press         float64 // the pressure asked for, 0 to 1
	pedal         keysynth.Pedal
	bendNow       float64
	pressNow      float64
	bends, forces []float64
}

var (
	keyBendStep  = 1 - math.Exp(-cutEvery/(keysynth.BendGlide*sampleRate))
	keyPressStep = 1 - math.Exp(-cutEvery/(keysynth.PressGlide*sampleRate))
)

// handRun moves the bend and the pressure on through the n samples about to
// be made.
func (k *keyBank) handRun(n int) {
	h := &k.touch
	h.bends, h.forces = h.bends[:0], h.forces[:0]
	follow := func(x *float64, to, step float64) float64 {
		if *x += (to - *x) * step; math.Abs(to-*x) < 1e-5 {
			*x = to
		}
		return *x
	}
	for j := 0; j < n; j += cutEvery {
		h.bends = append(h.bends, 100*follow(&h.bendNow, k.p.Expression.Bend, keyBendStep))
		h.forces = append(h.forces, follow(&h.pressNow, h.press, keyPressStep))
	}
}

// strength is how far open a strike has the note's filter, 1 for fully.
func (v *keyVoice) strength(open float64) {
	k := open / v.open
	if k == 1 {
		return
	}
	v.open = open
	v.cutTo, v.cutD, v.cutUp = v.cutTo*k, v.cutD*k, v.cutUp*k
	if v.n == 0 {
		v.lp.lowpass(v.cutTo+v.cutD, v.reso)
		v.lpSide = v.lp
	}
}
