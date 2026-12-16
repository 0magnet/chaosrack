package rackhost

import (
	"github.com/0magnet/chaosrack/pkg/attractor"
)

// Measures is what the rack hears and sees now, by name, for a program
// following it (OSC, MCP): the sound's level, its bands and brightness, and
// the camera's modulation sources. The sound is measured on the newest
// colorFFT samples of the rack's signal, unsmoothed; the camera's are what
// the Mod matrix reads (attractor.CameraModValue), at rest with no camera.
func (r *Rack) Measures() map[string]float64 {
	out := map[string]float64{}
	r.mu.Lock()
	l, rt := r.sound.window(colorFFT)
	if len(l) == colorFFT && len(rt) == colorFFT {
		// The transform keeps one scratch, which the frame shares, so it is
		// called with r.mu held as soundNow calls it.
		attractor.SoundMeasuresAdd(out, l, rt, sampleRate)
	}
	r.mu.Unlock()
	attractor.CameraMeasuresAdd(out, r.camMeasures())
	return out
}

// ModelControl is the id of the control that chooses the model, the
// selector this rack keeps in a bay (the page's mode-select).
func (r *Rack) ModelControl() string { return r.selector }
