//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// The Synth bay's tuning on the notes sounding (keysynth.Tuning), as the
// native rack's (rackhost/keystuning.go). A note's sources start at equal
// temperament and their detune moves them, so the partials, the FM pair and
// the wave move as one and nothing is made for it.

// tuningSet takes a setting of the tuning's, and has the notes held on the
// Keys and the Matrix follow.
func tuningSet(t keysynth.Tuning) {
	synth.Tuning = t
	for _, k := range []*voicePool{&keys.voicePool, &tm.synth} {
		k.retune()
	}
}

// tune gives the note's sources the glides of its tuning's course.
func (v *keyVoice) tune(glides []keysynth.TuningGlide) {
	if len(glides) == 0 {
		return
	}
	for _, s := range v.srcs {
		tuneSource(s, glides)
	}
}

// tuneSource puts glides on source s, if it has a pitch.
func tuneSource(s js.Value, glides []keysynth.TuningGlide) {
	d := s.Get("detune")
	if len(glides) == 0 || !d.Truthy() {
		return
	}
	d.Call("cancelScheduledValues", glides[0].At)
	for _, g := range glides {
		if g.Joined {
			d.Call("linearRampToValueAtTime", g.From, g.At)
		} else {
			d.Call("setValueAtTime", g.From, g.At)
		}
		if g.Over > 0 {
			d.Call("linearRampToValueAtTime", g.To, g.At+g.Over)
		}
	}
}

// heldAt reports whether the note is held at audio time t: started, and
// neither let go nor silenced.
func (v *keyVoice) heldAt(t float64) bool { return v.start <= t && t < v.relAt && t < v.end }

// tuningLowest is the lowest note held at audio time t, and whether there
// is one.
func (k *voicePool) tuningLowest(t float64) (int, bool) {
	low := math.MaxInt
	for _, v := range k.notes {
		if v.midi < low && v.heldAt(t) {
			low = v.midi
		}
	}
	return low, low != math.MaxInt
}

// tuningLowest is voicePool's with the arpeggiator's keys among the notes.
func (k *keyboard) tuningLowest(t float64) (int, bool) {
	low, _ := k.voicePool.tuningLowest(t)
	for m := range k.arp.held {
		low = min(low, m)
	}
	return low, low != math.MaxInt
}

// tuningChord is what the pads are measured from at audio time t in the
// chord: the Keys' lowest held note while they hold one, else the grid's own
// bottom row.
func (to *tonematrix) tuningChord(t float64) int {
	if low, ok := keys.tuningLowest(t); ok {
		return low
	}
	return tmRootMidi()
}

// retune has the notes held follow the tuning as it is set now. One let go
// rings out at the pitch it has.
func (k *voicePool) retune() {
	if len(k.notes) == 0 {
		return
	}
	now := k.master.Get("context").Get("currentTime").Float()
	for _, v := range k.notes {
		if v.start > now || v.heldAt(now) {
			v.tune(v.tuning.Retune(k.params().Tuning, now, now))
		}
	}
}
