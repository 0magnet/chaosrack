package rackhost

import (
	"strconv"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/meters"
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
		// ComputeFFTMagsPair keeps one scratch, which the frame shares, so
		// it is called with r.mu held as soundNow calls it.
		ml, mr := meters.ComputeFFTMagsPair(l, rt)
		bl, ml2, tl, cl := attractor.BandEnergies(ml, sampleRate)
		br, mr2, tr, cr := attractor.BandEnergies(mr, sampleRate)
		out["sound/left"] = float64(rms(l))
		out["sound/right"] = float64(rms(rt))
		out["sound/level"] = (out["sound/left"] + out["sound/right"]) / 2
		out["sound/bass"] = (bl + br) / 2
		out["sound/mid"] = (ml2 + mr2) / 2
		out["sound/treble"] = (tl + tr) / 2
		out["sound/centroid"] = (cl + cr) / 2
		bands := attractor.ComputeBands(ml, sampleRate)
		right := attractor.ComputeBands(mr, sampleRate)
		for i := range bands {
			out["sound/band"+strconv.Itoa(i)] = float64(bands[i]+right[i]) / 2
		}
	}
	r.mu.Unlock()
	m := r.camMeasures()
	for _, name := range []string{"brightness", "motion", "x", "y"} {
		out["camera/"+name] = float64(attractor.CameraModValue("cam-"+name, m))
	}
	return out
}

// ModelControl is the id of the control that chooses the model, the
// selector this rack keeps in a bay (the page's mode-select).
func (r *Rack) ModelControl() string { return r.selector }
