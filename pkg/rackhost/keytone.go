package rackhost

import (
	"image"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// toneRun drives and folds the notes in mid, and in the side beside it if
// there is one, before their room.
func (k *keyBank) toneRun(mid []float32, sided bool) {
	if k.tone == nil {
		if !k.p.Voicing.Bends() {
			return
		}
		k.tone = keysynth.NewToneSound(sampleRate)
	}
	if k.tone.Resting(k.p.Voicing) || !sided {
		k.tone.Run(k.p.Voicing, k.gains, mid, nil)
		return
	}
	side := k.stereo.side
	for i, m := range mid { // left and right, which is what the page bends
		mid[i], side[i] = m+side[i], m-side[i]
	}
	k.tone.Run(k.p.Voicing, k.gains, mid, side)
	for i, l := range mid {
		mid[i], side[i] = (l+side[i])/2, (l-side[i])/2
	}
}

// voiceCurveFrame is the Voice module's screen, w by h. Called with r.mu held.
func (r *Rack) voiceCurveFrame(w, h int) *image.RGBA {
	s := r.sound
	s.mu.Lock()
	tone := s.keys.p.Voicing
	s.mu.Unlock()
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	fillRGBA(m, scopeDark, 1)
	for _, l := range attractor.VoiceCurveLines(tone, float64(w), float64(h)) {
		strokePolyline(m, l.Points, l.Width, wanderBeam, l.Alpha)
	}
	return m
}
