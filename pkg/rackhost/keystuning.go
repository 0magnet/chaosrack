package rackhost

import "math"

// The Synth bay's tuning on the notes sounding (keysynth.Tuning), as the
// page's (keystuning_js.go).

// seconds is the bank's sample at as a time.
func (k *keyBank) seconds(at int) float64 { return float64(at) / sampleRate }

// heldAt reports whether the note is held at the bank's sample at: started,
// and neither let go nor cut.
func (v *keyVoice) heldAt(at int) bool {
	if v.begin > at {
		return false
	}
	until := math.MaxInt
	if n := len(v.strikes); n > 0 {
		if s := v.strikes[n-1]; s.cut {
			until = s.at
		} else if s.dur >= 0 {
			until = s.at + s.dur
		}
	} else if v.releasedAt >= 0 {
		until = v.begin + v.releasedAt
	} else if v.releaseAt >= 0 {
		until = v.begin + v.releaseAt
	}
	return at < until
}

// tuningLowest is the lowest note held at the bank's sample at, the
// arpeggiator's keys among them, and whether there is one.
func (k *keyBank) tuningLowest(at int) (int, bool) {
	low := math.MaxInt
	for _, v := range k.voices {
		if v.midi < low && v.heldAt(at) {
			low = v.midi
		}
	}
	for m := range k.arp.held {
		low = min(low, m)
	}
	return low, low != math.MaxInt
}

// tuningChord is what a note of midi struck at the bank's sample at is
// measured from in the chord it joins.
func (k *keyBank) tuningChord(midi, at int) int {
	if low, ok := k.tuningLowest(at); ok {
		return min(low, midi)
	}
	return midi
}

// retune has the notes held follow the tuning as it is set now. One let go
// rings out at the pitch it has.
func (k *keyBank) retune() {
	now := k.seconds(k.clock)
	for _, v := range k.voices {
		if v.begin > k.clock || v.heldAt(k.clock) {
			v.tuning.Retune(k.p.Tuning, now, now)
		}
	}
}
