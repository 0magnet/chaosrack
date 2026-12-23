package rackhost

import (
	"math"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// The Mixer's SPREAD on the Keys: each voice of a chord on its own one of
// RACK L, RACK R, MOD A and MOD B (keysynth.SpreadDeal), as the page deals
// them. The speakers' Keys are made as ever, room and all; the dealt ones are
// without the room, which has no voices to deal.

// keySpread is the dealing: whether it is on, and a buffer's worth of each
// channel.
type keySpread struct {
	on    bool
	dealt [keysynth.SpreadChannels][]float32
}

// keyDeal is a voice dealt to channel at the bank's sample at.
type keyDeal struct{ at, channel int }

// keyShare is how much of a voice each channel has, and what is still to
// come to it, soonest first.
type keyShare struct {
	deals   []keyDeal
	channel int // the one it is on or moving to
	dealt   bool
	gain    [keysynth.SpreadChannels]float64
}

var keySpreadStep = 1 - math.Exp(-1/(keysynth.SpreadGlide*sampleRate))

// next moves the voice's shares on to the bank's sample at.
func (s *keyShare) next(at int) {
	for len(s.deals) > 0 && at >= s.deals[0].at {
		s.channel = s.deals[0].channel
		s.deals = s.deals[1:]
		if !s.dealt {
			s.dealt = true
			s.gain[s.channel] = 1 // a new voice starts where it belongs
		}
	}
	if !s.dealt {
		return
	}
	for c := range s.gain {
		to := 0.0
		if c == s.channel {
			to = 1
		}
		s.gain[c] += (to - s.gain[c]) * keySpreadStep
	}
}

// deal deals the notes down at the bank's sample at across the channels.
func (k *keyBank) deal(at int) {
	var down []*keyVoice
	var midis []int
	for _, v := range k.voices {
		held := v.releasedAt < 0 && (v.releaseAt < 0 || v.begin+v.releaseAt > at)
		if n := len(v.strikes); n > 0 {
			last := v.strikes[n-1]
			held = !last.cut && (last.dur < 0 || last.at+last.dur > at)
		}
		if v.begin <= at && held {
			down = append(down, v)
			midis = append(midis, v.midi)
		}
	}
	for i, c := range keysynth.SpreadDeal(midis) {
		down[i].share.deals = append(down[i].share.deals, keyDeal{at, c})
	}
}

// spreadSet turns the dealing on or off, and says which pins go with it.
// Called with r.mu and the sound's lock held.
func (r *Rack) spreadSet() (more [][2]string) {
	s := r.sound
	on := r.number(attractor.MixSpreadID) > 0.5
	if on == s.keys.spread.on {
		return nil
	}
	s.keys.spread.on = on
	if on {
		s.keys.deal(s.keys.clock)
	}
	for _, p := range attractor.MixSpreadPins(on) {
		more = append(more, [2]string{"mix-" + p.Row + "-" + p.Source, strconv.FormatFloat(float64(p.Gain), 'g', -1, 32)})
	}
	return more
}
