package rackhost

import "github.com/0magnet/chaosrack/pkg/keysynth"

// The first wave restarting the second, and the two multiplied
// (keysynth/wavepair.go), as the page plays them in its oscillators.

// keyRing is a note's two waves multiplied.
type keyRing struct {
	on    bool
	env   adEnv
	waves [2]waveOsc
	block biquad // takes off its offset, as the FM's is
}

// pairSet gives a new note its cycles, for a p that has any.
func (v *keyVoice) pairSet(p *keysynth.Params, tables *keysynth.WaveTables, tau float64) {
	ratio := p.SyncRatio()
	if ratio > 0 && v.waves[1].on {
		v.waves[1].cycle = tables.Cycle(p.Shape, ratio, keysynth.WaveHarmonics(v.hz, sampleRate, 1))
	}
	peak := p.RingPeak()
	if peak == 0 {
		return
	}
	r := &v.ring
	r.on, r.block, r.env = true, fmBlock, newEnv(peak, p.Atk, p.Sus, tau)
	for i, w := range p.Waves(v.hz) {
		turns := 1.0
		if i == 1 && ratio > 0 {
			turns = ratio
		}
		r.waves[i] = waveOsc{hz: w.Hz, cycle: tables.Cycle(p.Shape, turns, keysynth.WaveHarmonics(w.Hz, sampleRate, 2))}
	}
}

// cycleNext is the next sample of an oscillator that plays a cycle.
func (v *keyVoice) cycleNext(o *waveOsc) float64 {
	x := keysynth.WaveCycleAt(o.cycle, o.ph)
	o.ph = frac(o.ph + o.hz*v.bend/sampleRate)
	return x
}

// ringNext is the ring's next sample, n into the note.
func (v *keyVoice) ringNext(n int) float64 {
	r := &v.ring
	return r.block.next(r.env.at(n) * v.cycleNext(&r.waves[0]) * v.cycleNext(&r.waves[1]))
}
