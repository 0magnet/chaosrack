package outline

import "math"

// Sound is the outline all the notes of an instrument play, as it turns and
// as it is changed for another. It is run for a stretch of samples, and then
// each note reads it.
type Sound struct {
	rate float64
	// now is what plays, was what it takes over from while fade is not yet 1,
	// and next what waits for that to be done.
	now, was   soundWave
	fade       float64
	next       *Wave
	waiting    bool
	turn       [3][3]float64
	steps      []soundStep
	played     bool // something has been run, so a change must be gradual
	turnGlide  float64
	fadeStride float64
}

// soundWave is a wave and its mix, which goes after where it should be through
// mid, in two steps, so that the turn's pace changes without a corner.
type soundWave struct {
	wave     *Wave
	mid, mix Mix
}

// soundStep is one sample of the stretch.
type soundStep struct {
	now, was Mix
	fade     float64
}

// SoundTurnSeconds is the time constant, in seconds, of each of the two steps
// a turn is followed with, and SoundFadeSeconds how long one outline takes to
// become another.
const (
	SoundTurnSeconds = 0.02
	SoundFadeSeconds = 0.03
)

// NewSound is a Sound at rate samples a second, with no outline.
func NewSound(rate float64) *Sound {
	return &Sound{rate: rate, turn: Facing, fade: 1,
		turnGlide: 1 - math.Exp(-1/(SoundTurnSeconds*rate)), fadeStride: 1 / (SoundFadeSeconds * rate)}
}

// WaveSet has the notes play w, or nothing for nil.
func (s *Sound) WaveSet(w *Wave) {
	s.next, s.waiting = w, true
	if !s.played {
		s.take()
		s.fade = 1
	}
}

// TurnSet has the outline turned by turn, its rows across, up and towards the
// viewer.
func (s *Sound) TurnSet(turn [3][3]float64) {
	s.turn = turn
	if !s.played {
		s.now.settle(&s.turn)
	}
}

func (w *soundWave) settle(turn *[3][3]float64) {
	w.mix = Mix{}
	if w.wave != nil {
		w.mix = w.wave.loud.Mix(*turn)
	}
	w.mid = w.mix
}

// take starts the change to the outline that waits.
func (s *Sound) take() {
	s.waiting = false
	s.was = s.now
	s.now = soundWave{wave: s.next}
	s.now.settle(&s.turn)
	s.fade = 0
}

// Rest forgets what was played: nothing sounds, so the next change is at once.
func (s *Sound) Rest() {
	if s.waiting {
		s.take()
	}
	s.fade, s.was, s.played = 1, soundWave{}, false
	s.now.settle(&s.turn)
}

// Run works out the next n samples of the turn and of the change.
func (s *Sound) Run(n int) {
	s.played = true
	if s.waiting && s.fade >= 1 {
		s.take()
	}
	var now, was Mix
	if s.now.wave != nil {
		now = s.now.wave.loud.Mix(s.turn)
	}
	if s.was.wave != nil {
		was = s.was.wave.loud.Mix(s.turn)
	}
	if cap(s.steps) < n {
		s.steps = make([]soundStep, n)
	}
	s.steps = s.steps[:n]
	for i := range s.steps {
		s.now.follow(&now, s.turnGlide)
		if s.fade < 1 {
			s.was.follow(&was, s.turnGlide)
			s.fade = min(s.fade+s.fadeStride, 1)
		}
		s.steps[i] = soundStep{s.now.mix, s.was.mix, s.fade}
	}
}

func (w *soundWave) follow(to *Mix, glide float64) {
	for side := range w.mix {
		for a := range w.mix[side] {
			w.mid[side][a] += (to[side][a] - w.mid[side][a]) * glide
			w.mix[side][a] += (w.mid[side][a] - w.mix[side][a]) * glide
		}
	}
}

// Reader is a note's place in the outline.
type Reader struct {
	now, was waveReach
}

// Aim has the reader read for a note at hz until it is next aimed, which a
// stretch begins with.
func (s *Sound) Aim(r *Reader, hz float64) {
	*r = Reader{}
	if s.now.wave != nil {
		r.now = s.now.wave.reach(hz, s.rate)
	}
	if s.was.wave != nil {
		r.was = s.was.wave.reach(hz, s.rate)
	}
}

// Read is the left and the right at sample i of the stretch, turns being how
// often the note's own pitch has gone round.
func (s *Sound) Read(r *Reader, i int, turns float64) (left, right float64) {
	at := &s.steps[i]
	if s.now.wave != nil {
		x := turns / s.now.wave.note
		left, right = r.now.read(&at.now, x-math.Floor(x))
	}
	if at.fade < 1 {
		l, r2 := 0.0, 0.0
		if s.was.wave != nil {
			x := turns / s.was.wave.note
			l, r2 = r.was.read(&at.was, x-math.Floor(x))
		}
		left, right = l+(left-l)*at.fade, r2+(right-r2)*at.fade
	}
	return left, right
}
