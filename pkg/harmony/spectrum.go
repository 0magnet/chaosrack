package harmony

import "github.com/0magnet/chaosrack/pkg/acoustics"

// spectrumSpan is how many dB under the loudest one a level still shows.
const spectrumSpan = 36.0

// Spectrum fills out, acoustics.NoteBins long, with how strong the signal is at
// each third of a semitone, overtones and all, 0 to 1. It is all 0 in silence.
func (l *Listener) Spectrum(out []float64) {
	clear(out)
	if l.analyzer == nil || l.silent >= 0.25 {
		return
	}
	loudest := acoustics.NoteFloorDB
	for _, db := range l.levels {
		loudest = max(loudest, db)
	}
	there := min(max((loudest-quietFrom)/(quietTo-quietFrom), 0), 1)
	for i, db := range l.levels {
		out[i] = there * max((db-loudest)/spectrumSpan+1, 0)
	}
}
