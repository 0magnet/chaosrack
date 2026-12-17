package rackhost

import (
	"sync"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/frametrace"
)

// Measures is what the rack hears and sees now, by name, for a program
// following it (OSC, MCP): the sound's level, its bands and brightness, the
// camera's modulation sources, and the recent frames' times. The sound is
// measured on the newest colorFFT samples of the rack's signal, unsmoothed;
// the camera's are what the Mod matrix reads (attractor.CameraModValue), at
// rest with no camera.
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
	r.frames.measuresAdd(out)
	return out
}

// frameClock is when the rack drew its frames, by the wall clock: the
// front end's frame time, as the page's measures have it from its rAF.
type frameClock struct {
	mu     sync.Mutex
	last   time.Time
	recent attractor.FrameRecent
	probe  frametrace.Recorder // smoothness_probe's timeline (frameprobe.go)
}

// drawn records a frame drawn at now.
func (f *frameClock) drawn(now time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.last.IsZero() {
		f.recent.Add(float64(now.Sub(f.last)) / float64(time.Millisecond))
	}
	f.probeFrame(now)
	f.last = now
}

func (f *frameClock) measuresAdd(out map[string]float64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.recent.MeasuresAdd(out)
}

// ModelControl is the id of the control that chooses the model, the
// selector this rack keeps in a bay (the page's mode-select).
func (r *Rack) ModelControl() string { return r.selector }
