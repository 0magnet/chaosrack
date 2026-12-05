// Package synth is a small synthesizer and sequencer a scene plays its own
// music with, in kilobytes rather than the megabytes of a recording, as a
// demoscene intro carries a synth and a score (4klang, Sointu).
//
// A Song is addressed by its sample position, so it renders the same sound
// every time and a loop that wraps plays on without a seam. Each Part tells
// the visuals how loud it is and how long since its last note, so a scene
// moves exactly on the notes rather than on a measure of the sound.
//
//	song := &synth.Song{BPM: 120, Beats: 16, Parts: []*synth.Part{
//		{Name: "kick", Patch: synth.Kick(), Notes: synth.Steps("x...x...x...x...", 36, 0.25)},
//	}}
//	var _ = scenekit.Use(scenekit.Scene{Audio: song.Audio(48000), ...})
package synth

import (
	"math"
	"sort"
)

// Wave is an oscillator's shape.
type Wave int

// Waves an Osc may take.
const (
	Sine Wave = iota
	Saw
	Square
	Triangle
	Noise
)

// Osc is one oscillator of a voice.
type Osc struct {
	Wave  Wave
	Level float64
	// Semitones detunes it from the note, and may be fractional.
	Semitones float64
}

// ADSR is an envelope: attack, decay and release in seconds, sustain the
// level held while the note is down.
type ADSR struct {
	A, D, S, R float64
}

// FilterMode is what a voice's filter lets through.
type FilterMode int

// Filter modes. Off, the zero value, leaves the sound as it is.
const (
	FilterOff FilterMode = iota
	LowPass
	HighPass
	BandPass
)

// Filter is a voice's resonant filter.
type Filter struct {
	Mode FilterMode
	// Cutoff is in Hz. Env opens it by that many octaves at the top of the
	// filter envelope, and KeyTrack moves it with the note, 1 for fully.
	Cutoff    float64
	Resonance float64 // 0 to just under 1
	Env       float64
	KeyTrack  float64
}

// Patch is a sound: what each note of a part is played with.
type Patch struct {
	Osc       []Osc
	Amp       ADSR
	Filter    Filter
	FilterEnv ADSR
	// Sweep bends the pitch down from that many semitones above the note
	// over SweepTime seconds, the thump of a kick drum.
	Sweep, SweepTime float64
	Gain             float64
	Pan              float64 // -1 left to 1 right
}

// Note is one note of a part: At and Len in beats, Pitch a MIDI note number
// (60 is middle C, 69 is A 440 Hz), Vel 0..1.
type Note struct {
	At, Len, Pitch, Vel float64
}

// Part is an instrument and its notes.
type Part struct {
	Name   string
	Patch  Patch
	Notes  []Note
	Voices int // at once, 8 when 0
	// Mute silences the part; a scene can turn it from a control.
	Mute bool

	voices []*voice
	sorted bool
	level  float64
	since  float64 // seconds since the last note began
	heard  bool
	gainL  float64
	gainR  float64
}

// Delay is a tempo-synced ping-pong echo.
type Delay struct {
	Beats, Feedback, Mix float64
}

// Reverb is a small room: Size 0..1, Mix how much of it is heard.
type Reverb struct {
	Size, Mix float64
}

// Song is parts played at a tempo, Beats long and then again.
type Song struct {
	BPM    float64
	Beats  float64 // the song's length, after which it plays again; 0 plays once
	Parts  []*Part
	Delay  Delay
	Reverb Reverb
	Gain   float64 // the whole song's level, 0.5 when 0

	rate  int
	delay [2][]float32
	dpos  int
	room  *room
}

// Audio is the song as a scene's Audio function at rate samples a second.
func (s *Song) Audio(rate int) func(at int64, l, r []float32) {
	return func(at int64, l, r []float32) { s.Render(at, rate, l, r) }
}

// Level is how loud part name's notes are now, 0..1, by its envelopes.
func (s *Song) Level(name string) float64 {
	if p := s.part(name); p != nil {
		return p.level
	}
	return 0
}

// Since is how many seconds since part name's last note began, or -1
// before its first.
func (s *Song) Since(name string) float64 {
	if p := s.part(name); p != nil && p.heard {
		return p.since
	}
	return -1
}

func (s *Song) part(name string) *Part {
	for _, p := range s.Parts {
		if p.Name == name {
			return p
		}
	}
	return nil
}

// event is a note beginning, so many samples into a block.
type event struct {
	at   int
	part *Part
	note Note
}

// Render adds the song from sample at into l and r, at rate samples a
// second.
func (s *Song) Render(at int64, rate int, l, r []float32) {
	if s.BPM <= 0 || rate <= 0 || len(l) == 0 {
		return
	}
	if s.rate != rate {
		s.rate = rate
		s.delay = [2][]float32{}
		s.room = nil
	}
	spb := float64(rate) * 60 / s.BPM // samples a beat
	n := len(l)
	var evs []event
	for _, p := range s.Parts {
		if !p.sorted {
			sort.SliceStable(p.Notes, func(i, j int) bool { return p.Notes[i].At < p.Notes[j].At })
			p.sorted = true
		}
		p.gains()
		for _, nt := range p.Notes {
			s.eventsOf(&evs, p, nt, at, n, spb)
		}
	}
	sort.SliceStable(evs, func(i, j int) bool { return evs[i].at < evs[j].at })
	gain := s.Gain
	if gain == 0 {
		gain = 0.5
	}
	ml, mr := make([]float32, n), make([]float32, n)
	next := 0
	for i := range n {
		for next < len(evs) && evs[next].at == i {
			e := evs[next]
			if !e.part.Mute {
				e.part.start(e.note, spb)
			}
			next++
		}
		for _, p := range s.Parts {
			pl, pr := p.sample(rate)
			ml[i] += pl
			mr[i] += pr
		}
	}
	dt := float64(n) / float64(rate)
	for _, p := range s.Parts {
		p.since += dt
		p.level = 0
		for _, v := range p.voices {
			p.level = max(p.level, v.amp.level*v.vel)
		}
	}
	s.effects(ml, mr, spb)
	for i := range n {
		l[i] += float32(math.Tanh(float64(ml[i]) * gain))
		r[i] += float32(math.Tanh(float64(mr[i]) * gain))
	}
}

// eventsOf adds note nt's beginnings within the n samples from at, each
// time the song comes round to it.
func (s *Song) eventsOf(evs *[]event, p *Part, nt Note, at int64, n int, spb float64) {
	start := int64(math.Round(nt.At * spb))
	if s.Beats <= 0 {
		if start >= at && start < at+int64(n) {
			*evs = append(*evs, event{int(start - at), p, nt})
		}
		return
	}
	size := int64(math.Round(s.Beats * spb))
	if size <= 0 || start >= size {
		return
	}
	// The first time round at or after at: k is the ceiling of d/size, which
	// Go's division, truncating toward zero, gives for d <= 0.
	d := at - start
	k := d / size
	if d > 0 && d%size != 0 {
		k++
	}
	for t := start + k*size; t < at+int64(n); t += size {
		if t >= at {
			*evs = append(*evs, event{int(t - at), p, nt})
		}
	}
}

// start plays note nt on a free voice, or the oldest.
func (p *Part) start(nt Note, spb float64) {
	limit := p.Voices
	if limit <= 0 {
		limit = 8
	}
	var v *voice
	for _, c := range p.voices {
		if c.done() {
			v = c
			break
		}
	}
	if v == nil && len(p.voices) < limit {
		v = &voice{}
		p.voices = append(p.voices, v)
	}
	if v == nil {
		v = p.voices[0]
		for _, c := range p.voices {
			if c.age > v.age {
				v = c
			}
		}
	}
	vel := nt.Vel
	if vel == 0 {
		vel = 1
	}
	held := int(math.Max(nt.Len*spb, 1))
	v.begin(&p.Patch, nt.Pitch, vel, held)
	p.since, p.heard = 0, true
}

// sample is the part's next sample.
func (p *Part) sample(rate int) (float32, float32) {
	var x float64
	for _, v := range p.voices {
		if !v.done() {
			x += v.next(&p.Patch, rate)
		}
	}
	return float32(x * p.gainL), float32(x * p.gainR)
}

// gains works out the part's level on each side, an equal power pan, once
// a block rather than once a sample.
func (p *Part) gains() {
	gain := p.Patch.Gain
	if gain == 0 {
		gain = 1
	}
	pan := min(max(p.Patch.Pan, -1), 1)
	p.gainL = gain * math.Sqrt((1-pan)/2) * math.Sqrt2
	p.gainR = gain * math.Sqrt((1+pan)/2) * math.Sqrt2
}

// effects runs the delay and the reverb over the mix in place.
func (s *Song) effects(l, r []float32, spb float64) {
	if d := s.Delay; d.Mix > 0 && d.Beats > 0 {
		size := max(int(d.Beats*spb), 1)
		if len(s.delay[0]) != size {
			s.delay = [2][]float32{make([]float32, size), make([]float32, size)}
			s.dpos = 0
		}
		fb := float32(min(max(d.Feedback, 0), 0.95))
		mix := float32(d.Mix)
		for i := range l {
			el, er := s.delay[0][s.dpos], s.delay[1][s.dpos]
			// Ping-pong: each side's echo feeds the other.
			s.delay[0][s.dpos] = l[i] + er*fb
			s.delay[1][s.dpos] = r[i] + el*fb
			l[i] += el * mix
			r[i] += er * mix
			s.dpos = (s.dpos + 1) % size
		}
	}
	if rv := s.Reverb; rv.Mix > 0 {
		if s.room == nil {
			s.room = newRoom(s.rate)
		}
		s.room.run(l, r, rv.Size, rv.Mix)
	}
}
