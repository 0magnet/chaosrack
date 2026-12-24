package rackhost

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	wavfile "github.com/0magnet/chaosrack/pkg/listen"
)

// The Record module's sound take, as the page's (attractor's recordwav_js.go):
// what the speakers play, as it is, in a WAV file where takes go.

// wavTake is one running. While it does the speakers keep playing, silence too,
// so that nothing is left out.
type wavTake struct {
	on    bool
	start time.Time
	l, r  []float32
}

// add keeps what the speakers were just given. Called with the sound's lock
// held.
func (t *wavTake) add(l, r []float32) {
	if t.on && len(t.l) < attractor.RecWAVSecondsMost*sampleRate {
		t.l, t.r = append(t.l, l...), append(t.r, r...)
	}
}

// wavPress starts a take of the sound, or ends the one running. Called with
// r.mu held.
func (r *Rack) wavPress() bool {
	s := r.sound
	s.mu.Lock()
	on := s.wav.on
	if !on {
		s.wav = wavTake{on: true, start: s.now()}
	}
	s.mu.Unlock()
	if on {
		r.wavEnd()
	}
	return true
}

// wavEnd writes the take out, if one runs, off the panel's turn. Called with
// r.mu held.
func (r *Rack) wavEnd() {
	s := r.sound
	s.mu.Lock()
	t := s.wav
	s.wav = wavTake{}
	s.mu.Unlock()
	if !t.on {
		return
	}
	dir := r.saveDir
	go func() {
		name := filepath.Join(dir, "chaosrack-"+t.start.Format("20060102-150405")+".wav")
		err := errors.New("the speakers played nothing")
		var b []byte
		if len(t.l) > 0 {
			b = wavfile.WAV(wavfile.Capture{L: t.l, R: t.r, Rate: sampleRate}, false)
			err = os.WriteFile(name, b, 0o644) //nolint:gosec // a take, for the user to open
		}
		line := attractor.RecLogLine("wav", len(t.l)/sampleRate, len(b))
		if err != nil {
			line = "not saved: " + err.Error()
		}
		r.mu.Lock()
		defer r.mu.Unlock()
		r.showMeter([]attractor.Readout{{ID: "rec-log", Text: line}})
	}()
}

// wavLook runs the counter, and ends a take that has run its length. Called
// with r.mu held, each time the panel looks.
func (r *Rack) wavLook() {
	s := r.sound
	s.mu.Lock()
	on, secs := s.wav.on, len(s.wav.l)/sampleRate
	s.mu.Unlock()
	if !on {
		return
	}
	r.showMeter([]attractor.Readout{{ID: "rec-status", Text: attractor.RecTimecode(secs)}})
	if secs >= attractor.RecWAVSecondsMost {
		r.wavEnd()
	}
}
