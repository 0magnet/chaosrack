package rackhost

import (
	"errors"

	listened "github.com/0magnet/chaosrack/pkg/listen"
	"github.com/0magnet/chaosrack/pkg/notesched"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// An agent observing the rack (pkg/rackmcp's perform_observe and listen):
// what the speakers play is kept, on the player's clock, the samples made
// since the rack started, and the speakers are kept playing so that clock
// runs. The notes, the frames and the sound all count time on it.

// observeLead is how far after the clock now an observation starts, so its
// first notes are heard whole, with what was before them.
const observeLead = 0.05

// observedMax is the most an observation keeps, in samples.
const observedMax = 60 * sampleRate

// observedSound is what the speakers played while an observation runs.
type observedSound struct {
	on    bool
	start int64 // the player's clock at l[0]
	l, r  []float32
}

// add keeps what the speakers were just given, which ends at clock.
func (o *observedSound) add(l, r []float32, clock int64) {
	if !o.on || len(o.l) >= observedMax {
		return
	}
	if len(o.l) == 0 {
		o.start = clock - int64(len(l))
	}
	n := min(len(l), observedMax-len(o.l))
	o.l = append(o.l, l[:n]...)
	o.r = append(o.r, r[:n]...)
}

// ObserveStart starts keeping what the speakers play, keeps them playing,
// and plays notes, their times from the clock time it answers.
func (r *Rack) ObserveStart(notes []notesched.Note) (float64, error) {
	s := r.sound
	s.mu.Lock()
	s.observed = observedSound{on: true}
	s.held = true
	anchor := s.player.now() + observeLead
	if len(notes) > 0 {
		t := notesched.New(notes, 0)
		t.Play(anchor)
		s.player.notes = t
		s.touched = true
	}
	s.mu.Unlock()
	s.tell()
	return anchor, nil
}

// ObserveClock is the clock now: the samples the speakers were given, in
// seconds.
func (r *Rack) ObserveClock() (float64, error) {
	s := r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.player.now(), nil
}

// ObserveFrame draws the scene w by h, and says the clock time it was drawn
// at and the measures then.
func (r *Rack) ObserveFrame(w, h int) (*rackpic.Image, float64, map[string]float64, error) {
	at, _ := r.ObserveClock() //nolint:errcheck // a native clock does not fail
	img, err := r.Scene(w, h, 1)
	if err != nil {
		return nil, at, nil, err
	}
	if img == nil {
		return nil, at, nil, errors.New("the scene drew nothing")
	}
	return img, at, r.Measures(), nil
}

// ObserveStop stops keeping the sound, lets the speakers go quiet again if
// nothing else is heard, and answers what they played.
func (r *Rack) ObserveStop() (listened.Capture, error) {
	s := r.sound
	s.mu.Lock()
	o := s.observed
	s.observed = observedSound{}
	s.held = false
	s.mu.Unlock()
	s.tell()
	return listened.Capture{Rate: sampleRate, Start: float64(o.start) / sampleRate, L: o.l, R: o.r}, nil
}
