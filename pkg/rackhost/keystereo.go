package rackhost

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// The Keys left and right (keysynth.Stereo), as the page has them
// (keysstereo_js.go). A bank renders its middle, which is all there is of it
// while nothing is up, and here is the side, what the left has more of.

// keyStereo is the side of a bank's sound and what makes it.
type keyStereo struct {
	side []float32
	// on is whether there is anything in the side.
	on    bool
	sound *keysynth.StereoSound
	// room is the echo and the reverb of the side: a note fanned out has its
	// echo on its own side.
	room *keysynth.RoomSound
	// fan is FAN as it glides there, and angle where that sets the outermost
	// notes through the buffer being made, one every cutEvery samples.
	fan   float64
	angle []float64
}

func newKeyStereo() keyStereo {
	return keyStereo{sound: keysynth.NewStereoSound(sampleRate), room: keysynth.NewRoomSound(sampleRate)}
}

// ringing reports whether something of the side is still to come.
func (s *keyStereo) ringing(r keysynth.Room) bool { return s.sound.Ringing() || s.room.Ringing(r) }

// keyFanStep is how far the fan and a note's place in it go every cutEvery
// samples.
var keyFanStep = 1 - math.Exp(-cutEvery/(keysynth.StereoGlide*sampleRate))

// fanRun moves the fan on through the n samples about to be made, and
// reports whether it is open.
func (k *keyBank) fanRun(n int) bool {
	s, to := &k.stereo, k.p.Stereo.Fan
	if s.fan == 0 && to <= 0 {
		return false
	}
	s.side = grown(s.side, n)
	clear(s.side)
	s.angle = s.angle[:0]
	for j := 0; j < n; j += cutEvery {
		s.fan += (to - s.fan) * keyFanStep
		if math.Abs(to-s.fan) < 1e-6 {
			s.fan = to
		}
		s.angle = append(s.angle, s.fan*keysynth.StereoFanAngle)
	}
	return true
}

// run puts the room and the chorus and the pan on the bank's sound, mid
// being its middle with its room already on.
func (s *keyStereo) run(p *keysynth.Params, mid []float32, fanned bool) {
	s.on = fanned || s.room.Ringing(p.Room) || !s.sound.Resting(p.Stereo)
	if !s.on {
		s.room.Add(keysynth.Room{}, nil)
		s.sound.Run(p.Stereo, nil, nil)
		return
	}
	if !fanned {
		s.side = grown(s.side, len(mid))
		clear(s.side)
	}
	s.room.Add(p.Room, s.side)
	s.sound.Run(p.Stereo, mid, s.side)
}

// at is the bank's sound left and right at sample j of the buffer made last,
// mid being its middle there.
func (s *keyStereo) at(mid float64, j int) (l, r float64) {
	if !s.on {
		return mid, mid
	}
	d := float64(s.side[j])
	return mid + d, mid - d
}

// keyFanMove is a note's place in the fan from the bank's sample at.
type keyFanMove struct {
	at    int
	place float64
}

// keyFan is where a note is in the fan, and what is still to come to it,
// soonest first.
type keyFan struct {
	moves     []keyFanMove
	place, to float64
	placed    bool
	// mid and side are its gains now, and how far they go every sample.
	mid, side         float64
	midStep, sideStep float64
}

// next moves the note on from the bank's sample at, over the n samples it
// then sounds, in a fan that has its outermost notes at angle.
func (f *keyFan) next(at int, angle float64, n int) {
	fresh := f.moved(at + n)
	f.place += (f.to - f.place) * keyFanStep
	side, mid := math.Sincos(angle * f.place)
	if fresh || !f.placed {
		f.mid, f.side = mid, side
	}
	f.midStep, f.sideStep = (mid-f.mid)/float64(n), (side-f.side)/float64(n)
}

// rest has the note where it is to go by the bank's sample at, in a fan that
// is closed.
func (f *keyFan) rest(at int) {
	f.moved(at)
	f.place, f.mid, f.side = f.to, 1, 0
}

// moved takes the moves due before the bank's sample at, and reports whether
// they gave the note its first place, where it starts.
func (f *keyFan) moved(at int) (fresh bool) {
	for len(f.moves) > 0 && f.moves[0].at < at {
		f.to = f.moves[0].place
		f.moves = f.moves[1:]
		if !f.placed {
			f.place, f.placed, fresh = f.to, true, true
		}
	}
	return fresh
}

// gains is the note's gain in the middle and on the side, a sample at a time.
func (f *keyFan) gains() (mid, side float64) {
	f.mid += f.midStep
	f.side += f.sideStep
	return f.mid, f.side
}

// fanOut gives the notes held at the bank's sample at, the arpeggiator's keys
// among them, their places in the fan.
func (k *keyBank) fanOut(at int) {
	var held []*keyVoice
	var midis []int
	for _, v := range k.voices {
		if v.heldAt(at) {
			held = append(held, v)
			midis = append(midis, v.midi)
		}
	}
	for m := range k.arp.held {
		midis = append(midis, m)
	}
	for i, place := range keysynth.FanPlaces(midis)[:len(held)] {
		held[i].fan.moves = append(held[i].fan.moves, keyFanMove{at, place})
	}
}
