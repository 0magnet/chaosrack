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
	morph      []float64
}

// soundWave is a wave and its mix, which goes after where it should be through
// mid, in two steps, so that the turn's pace changes without a corner.
type soundWave struct {
	wave     *Wave
	mid, mix Mix
	// seen is PairLoudness.Seen for a wave that is two, followed as mix is, and
	// way how much there is of each.
	midSeen, seen [3]float64
	way           [2]float64
}

// soundStep is one sample of the stretch.
type soundStep struct {
	now, was       Mix
	nowWay, wasWay [2]float64
	fade           float64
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
	w.mix, w.seen = w.aim(turn)
	w.mid, w.midSeen = w.mix, w.seen
}

// aim is where turn has the mix, and what is seen of a wave that is two.
func (w *soundWave) aim(turn *[3][3]float64) (m Mix, seen [3]float64) {
	switch {
	case w.wave == nil:
	case w.wave.to != nil:
		return w.wave.pair.Turned(*turn), w.wave.pair.Seen(*turn)
	default:
		m = w.wave.loud.Mix(*turn)
	}
	return m, seen
}

// Paired reports whether MorphSet is heard.
func (s *Sound) Paired() bool {
	return s.now.wave.paired() || s.fade < 1 && s.was.wave.paired() || s.waiting && s.next.paired()
}

// MorphSet is where between a wave's two outlines the next stretch is at each
// of its samples, 0 to 1. The slice is only read.
func (s *Sound) MorphSet(at []float64) { s.morph = at }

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
	now, nowSeen := s.now.aim(&s.turn)
	was, wasSeen := s.was.aim(&s.turn)
	if cap(s.steps) < n {
		s.steps = make([]soundStep, n)
	}
	s.steps = s.steps[:n]
	for i := range s.steps {
		morph := 0.0
		if i < len(s.morph) {
			morph = s.morph[i]
		}
		s.now.follow(&now, s.turnGlide)
		s.now.morph(&nowSeen, s.turnGlide, morph)
		if s.fade < 1 {
			s.was.follow(&was, s.turnGlide)
			s.was.morph(&wasSeen, s.turnGlide, morph)
			s.fade = min(s.fade+s.fadeStride, 1)
		}
		s.steps[i] = soundStep{s.now.mix, s.was.mix, s.now.way, s.was.way, s.fade}
	}
}

// morph follows what is seen of a wave that is two, and has it at morph.
func (w *soundWave) morph(to *[3]float64, glide, morph float64) {
	if !w.wave.paired() {
		return
	}
	for i := range w.seen {
		w.midSeen[i] += (to[i] - w.midSeen[i]) * glide
		w.seen[i] += (w.midSeen[i] - w.seen[i]) * glide
	}
	w.way = pairWay(&w.seen, morph)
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
	now, was     waveReach
	nowTo, wasTo waveReach // the second outline of a wave that is two
}

// Aim has the reader read for a note at hz until it is next aimed, which a
// stretch begins with.
func (s *Sound) Aim(r *Reader, hz float64) {
	*r = Reader{}
	if s.now.wave != nil {
		r.now, r.nowTo = s.now.wave.reaches(hz, s.rate)
	}
	if s.was.wave != nil {
		r.was, r.wasTo = s.was.wave.reaches(hz, s.rate)
	}
}

// Read is the left and the right at sample i of the stretch, turns being how
// often the note's own pitch has gone round.
func (s *Sound) Read(r *Reader, i int, turns float64) (left, right float64) {
	at := &s.steps[i]
	if s.now.wave != nil {
		left, right = s.now.wave.read(&r.now, &r.nowTo, &at.now, &at.nowWay, turns)
	}
	if at.fade < 1 {
		l, r2 := 0.0, 0.0
		if s.was.wave != nil {
			l, r2 = s.was.wave.read(&r.was, &r.wasTo, &at.was, &at.wasWay, turns)
		}
		left, right = l+(left-l)*at.fade, r2+(right-r2)*at.fade
	}
	return left, right
}
