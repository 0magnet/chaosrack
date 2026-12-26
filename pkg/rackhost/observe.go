package rackhost

import (
	"errors"
	"math"
	"strconv"

	listened "github.com/0magnet/chaosrack/pkg/listen"
	"github.com/0magnet/chaosrack/pkg/notesched"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// An agent observing the rack (pkg/rackmcp's perform_observe and listen):
// what the speakers play is kept, on the player's clock, the samples made
// since the rack started, and the speakers are kept playing so that clock
// runs. The notes, the frames and the sound all count time on it. The Keys
// and the Drums are kept apart as well, as the speakers hear each, and every
// voice the player starts is logged.

// observeLead is how far after the clock now an observation starts, so its
// first notes are heard whole, with what was before them.
const observeLead = 0.05

// observedMax is the most an observation keeps, in samples.
const observedMax = 60 * sampleRate

// observedSound is what the speakers played while an observation runs:
// both speakers, the Keys and the Drums each as the speakers hear it, and
// the voices started.
type observedSound struct {
	on     bool
	tap    string // the point heard, listen.TapSpeakers for the speakers
	start  int64  // the player's clock at l[0]
	l, r   []float32
	ky, dr []float32
	played []listened.Played
}

// add keeps what the speakers were just given, which ends at clock, and
// the Keys and the Drums in them.
func (o *observedSound) add(l, r, ky, dr []float32, clock int64) {
	if !o.on || len(o.l) >= observedMax {
		return
	}
	if len(o.l) == 0 {
		o.start = clock - int64(len(l))
	}
	n := min(len(l), observedMax-len(o.l))
	o.l = append(o.l, l[:n]...)
	o.r = append(o.r, r[:n]...)
	o.ky = append(o.ky, ky[:n]...)
	o.dr = append(o.dr, dr[:n]...)
}

// voiceLogged logs a voice the player started, or could not, at clock
// sample at for a note due at due seconds. Called with the sound's lock
// held.
func (o *observedSound) voiceLogged(d notesched.Due, at int64, started bool, why string) {
	if !o.on {
		return
	}
	src := "keys"
	if d.Channel == notesched.DrumChannel {
		src = "drums"
	}
	t := float64(at) / sampleRate
	o.played = append(o.played, listened.Played{Source: src, Key: d.Key, Velocity: d.Velocity, Channel: d.Channel + 1,
		Due: d.At, At: t, LateMS: math.Round((t-d.At)*1e6) / 1e3, Started: started, Why: why})
}

// voiceStolen marks the latest logged voice of midi on the Keys as stolen
// at clock sample at.
func (o *observedSound) voiceStolen(midi int, at int64) {
	if !o.on {
		return
	}
	for i := len(o.played) - 1; i >= 0; i-- {
		p := &o.played[i]
		if p.Source == "keys" && p.Key == midi && p.Started && p.StolenAt == nil {
			t := float64(at) / sampleRate
			p.StolenAt = &t
			p.Why = "stolen for another note at " + strconv.FormatFloat(t, 'f', 3, 64) + " s"
			return
		}
	}
}

// observeTapColumns are the points that are one of the Mixer's columns.
var observeTapColumns = map[string]int{
	"gen1": 0, "gen2": 1, "gen3": 2, "gen4": 3,
	"model-x": srcModel, "model-y": srcModel + 1, "model-z": srcModel + 2,
	"drums": srcDR, "matrix": srcTM, "sounds": srcFX,
}

// ObserveTap has the next observation hear tap (listen.Taps), until its
// stop.
func (r *Rack) ObserveTap(tap string) error {
	t, err := listened.TapNamed(tap)
	if err != nil {
		return err
	}
	if t == "scene" {
		return errors.New(`source "scene": a native rack plays no scene sound`)
	}
	s := r.sound
	s.mu.Lock()
	s.observeTap = t
	s.mu.Unlock()
	return nil
}

// tapping reports whether an observation hears a point other than the
// speakers.
func (o *observedSound) tapping() bool {
	return o.on && o.tap != "" && o.tap != listened.TapSpeakers
}

// observedCapture reports whether an observation hears a point the
// capture is in. Called with the sound's lock held.
func (s *sound) observedCapture() bool {
	o := &s.observed
	return o.on && (o.tap == "capture" || o.tap == "rack" && s.rack.capOn() || o.tap == "mod" && s.mod.capOn())
}

// tapSample is the point an observation hears, left and right, at one
// sample of the columns v, the Keys left and right, and the capture's cl and
// cr.
func (s *sound) tapSample(v *[nSources]float64, ky [2]float64, cl, cr float32) (float32, float32) {
	switch t := s.observed.tap; t {
	case "rack":
		return float32(s.rack.side(v, cl, cr, 0)), float32(s.rack.side(v, cl, cr, 1))
	case "mod":
		return float32(s.mod.side(v, cl, cr, 0)), float32(s.mod.side(v, cl, cr, 1))
	case "capture":
		if own := s.rack.own; own != nil {
			return cl + own.sides[0], cr + own.sides[1]
		}
		return cl, cr
	case "keys":
		return float32(ky[0]), float32(ky[1])
	default:
		x := float32(v[observeTapColumns[t]])
		return x, x
	}
}

// ObserveStart starts keeping what the speakers play, keeps them playing,
// and plays notes, their times from the clock time it answers.
func (r *Rack) ObserveStart(notes []notesched.Note) (float64, error) {
	if !r.poweredNow() {
		return 0, errUnpowered
	}
	s := r.sound
	s.mu.Lock()
	s.observed = observedSound{on: true, tap: s.observeTap}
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
	r.mu.Lock()
	r.needCapture()
	r.mu.Unlock()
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
	s.observeTap = listened.TapSpeakers
	s.held = false
	s.mu.Unlock()
	s.tell()
	r.mu.Lock()
	r.needCapture()
	r.mu.Unlock()
	played := o.played
	if played == nil {
		played = []listened.Played{}
	}
	return listened.Capture{Rate: sampleRate, Start: float64(o.start) / sampleRate, L: o.l, R: o.r,
		Sources: map[string][]float32{"keys": o.ky, "drums": o.dr}, Played: played}, nil
}
