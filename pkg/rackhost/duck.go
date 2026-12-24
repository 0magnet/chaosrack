package rackhost

import (
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/rhythm"
)

// ducking is DUCK at work on the speakers: the drums' column stays, and the
// rest is turned down by it.
type ducking struct {
	rhythm.Duck
	env    rhythm.DuckFollower
	amount keysynth.LevelGlide
}

// hit is drum voice v struck wait samples from now.
func (d *ducking) hit(v, wait int) {
	if d.Amount != 0 && d.Hears(v) {
		d.env.Hit(wait)
	}
}

// next is the rest's gain at the next sample, 1 where it does nothing.
func (d *ducking) next() float64 {
	e := d.env.Next(sampleRate, d.Tau())
	return rhythm.DuckGain(d.amount.Next(d.Amount, levelShare), e)
}

// duckWire has the drums, wherever they are played, work DUCK.
func (s *sound) duckWire() {
	s.mat.struck = s.duck.hit
	hit := func(note, wait int) { s.duck.hit(rhythm.DuckVoiceOf(note), wait) }
	s.drums.struck = hit
	for i := range s.loop.layers {
		s.loop.layers[i].drums.struck = hit
	}
}

// duckSet reads one of DUCK's controls. Called with r.mu and the sound's lock
// held.
func (r *Rack) duckSet(id string) {
	d := &r.sound.duck
	switch id {
	case rhythm.DuckID:
		d.Amount = r.number(id)
	case rhythm.DuckReleaseID:
		d.Release = r.number(id)
	case rhythm.DuckFromID:
		d.From = r.value(id)
	}
}

// clockNow is where the Matrix's clock is.
func (m *matrix) clockNow() keysynth.Clock {
	step := m.stepSeconds() * sampleRate
	return keysynth.Clock{BPM: m.bpm, PerBar: max(m.beats, 1), Running: m.ticking(),
		Beats: (float64(m.columns) - m.until/step) / rhythm.GridPerBeat}
}

// ticking reports whether the clock goes: the Matrix plays, or CLOCK keeps it
// going without.
func (m *matrix) ticking() bool { return m.playing() || m.clock }

// clockShare tells every bank of notes where the clock is, for its LFO and its
// echo, as the next samples are about to be made.
func (s *sound) clockShare() {
	c := s.mat.clockNow()
	s.keys.beat, s.mat.synth.beat = c, c
	for i := range s.loop.layers {
		s.loop.layers[i].keys.beat = c
	}
}

var duckControls = []string{rhythm.DuckID, rhythm.DuckReleaseID, rhythm.DuckFromID}

// ducked is the speakers' next sample, l and r, with all but the drums in it,
// drum before their pins, turned down by DUCK.
func (s *sound) ducked(l, r, drum float64) (float64, float64) {
	rest := s.duck.next()
	if rest == 1 {
		return l, r
	}
	dl, dr := drum*s.spkNow[0][srcDR], drum*s.spkNow[1][srcDR]
	return (l-dl)*rest + dl, (r-dr)*rest + dr
}
