package keysynth

import "math"

// MaxVoices is as many notes as the Keys sound at once, on the page and
// natively: enough for a MIDI file's chords under the sustain pedal, few
// enough that a burst of notes cannot choke the audio thread.
const MaxVoices = 64

// StealIndex is which of n sounding notes, oldest first, gives way to a new
// one when there are MaxVoices: the oldest already let go, which is fading
// anyway, or failing that the oldest held.
func StealIndex(n int, letGo func(i int) bool) int {
	for i := range n {
		if letGo(i) {
			return i
		}
	}
	return 0
}

// VelocityGain is a note's gain at MIDI velocity v (0..127): a power curve,
// so a soft note is quiet and not merely a little less loud.
func VelocityGain(v int) float64 {
	v = min(max(v, 0), 127)
	return math.Pow(float64(v)/127, 1.5)
}
