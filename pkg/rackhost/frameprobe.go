package rackhost

import (
	"time"

	"github.com/0magnet/chaosrack/pkg/frametrace"
)

// What pkg/rackmcp's smoothness_probe records of a native rack: the frames
// the front end draws (frameClock.drawn) and what happened between them, on
// the wall clock in milliseconds.

// msOf is t in milliseconds on the probe's clock.
func msOf(t time.Time) float64 { return float64(t.UnixNano()) / 1e6 }

// probeFrame records a frame drawn at now while a probe runs. Called with
// f.mu held.
func (f *frameClock) probeFrame(now time.Time) {
	if f.probe.On() {
		f.probe.Frame(msOf(now), false)
	}
}

// probeEvent records what happened from start to end while a probe runs.
func (f *frameClock) probeEvent(start, end time.Time, kind, what string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.probe.On() {
		f.probe.EventTimed(msOf(start), msOf(end), kind, what)
	}
}

// FrameProbeStart starts recording the rack's frames.
func (r *Rack) FrameProbeStart() error {
	r.frames.mu.Lock()
	defer r.frames.mu.Unlock()
	r.frames.probe.Start(msOf(time.Now()))
	return nil
}

// FrameProbeStop ends the recording and answers it.
func (r *Rack) FrameProbeStop() (frametrace.Timeline, error) {
	r.frames.mu.Lock()
	defer r.frames.mu.Unlock()
	return r.frames.probe.Stop(msOf(time.Now()), 0), nil
}

// setProbed is Set's work recorded while a probe runs: a model switched or
// a control changed, with how long setting it took.
func (r *Rack) setProbed(id string, set func() error) error {
	if !r.frames.probing() {
		return set()
	}
	key := id
	if id == "mode-select" && r.selector != "" {
		key = r.selector
	}
	r.mu.Lock()
	before := r.value(key)
	r.mu.Unlock()
	start := time.Now()
	err := set()
	r.mu.Lock()
	after := r.value(key)
	r.mu.Unlock()
	if after != before {
		kind, what := frametrace.KindControl, id
		if key == r.selector {
			kind, what = frametrace.KindModel, after
		}
		r.frames.probeEvent(start, time.Now(), kind, what)
	}
	return err
}

// probing reports whether a probe runs.
func (f *frameClock) probing() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.probe.On()
}
