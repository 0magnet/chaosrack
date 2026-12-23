package rackhost

import (
	"math"
	"testing"
)

// The Keys pinned to RACK while the capture is the rack's own speakers are in
// the rack's signal once: the capture's copy, a buffer late, canceled some
// notes of a chord and doubled others.
func TestAPinnedSourceIsHeardOnceBesideTheRacksOwnSpeakers(t *testing.T) {
	const n = 4096
	for _, loopback := range []bool{false, true} {
		s := &sound{}
		b := &s.rack
		s.spk[0][srcKY], s.spk[1][srcKY], s.spk[0][0], s.spk[1][0] = 1, 1, 1, 1
		b.cap = [2][2]float64{{1, 0}, {0, 1}}
		if loopback {
			b.own = &speakersOwn{spk: &s.spk}
		}
		b.gain[0][srcKY] = 0.5
		for i := range n {
			var v [nSources]float64
			key, gen := math.Sin(0.05*float64(i)), 0.25*math.Sin(0.011*float64(i))
			v[srcKY], v[0] = key, gen
			b.keys = [2]float64{key, key}
			if loopback {
				b.own.keys, b.own.sides = b.keys, [2]float32{float32(key + gen), float32(key + gen)}
			}
			b.push(&v, 0, 0)
			wantL, wantR := 0.5*key, 0.0
			if loopback {
				wantL, wantR = 0.5*key+gen, key+gen
			}
			if l, r := float64(b.ring[0][i]), float64(b.ring[1][i]); math.Abs(l-wantL) > 1e-6 || math.Abs(r-wantR) > 1e-6 {
				t.Fatalf("own speakers %v, sample %d: %.4f and %.4f, want %.4f and %.4f", loopback, i, l, r, wantL, wantR)
			}
		}
		if loopback {
			if l, _ := b.capWindow(1); math.Abs(float64(l[0])-math.Sin(0.05*(n-1))-0.25*math.Sin(0.011*(n-1))) > 1e-6 {
				t.Error("CAP L is not all the speakers play")
			}
		}
	}
}
