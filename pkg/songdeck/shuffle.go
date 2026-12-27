package songdeck

import (
	"math/rand/v2"
	"slices"
)

// Shuffle is a random order of the songs on the dial, played round by round
// without end: each song once in a round. What was played is kept to go back
// through, songs picked by hand with it. The zero value has no songs.
type Shuffle struct {
	// Pick is a random number from 0 up to n, rand.IntN if nil.
	Pick   func(n int) int
	count  int
	ahead  []int // of this round, the next one last
	played []int // since the songs came
	at     int   // where in played the song on air is
	back   bool  // Prev was the last way gone
	// dead are the songs that did not play, one after another, up to now.
	dead map[int]bool
}

// Fresh takes count songs in place of those before, song on of them on air, or
// none with -1.
func (s *Shuffle) Fresh(count, on int) {
	s.count, s.played, s.at, s.back, s.dead = count, nil, 0, false, nil
	s.On(on)
	s.Round()
}

// Round begins a new round, the song on air being the first of it.
func (s *Shuffle) Round() {
	s.round()
	if now, ok := s.now(); ok {
		s.ahead = slices.DeleteFunc(s.ahead, func(a int) bool { return a == now })
	}
}

// round puts all the songs ahead.
func (s *Shuffle) round() {
	s.played = s.played[:min(s.at+1, len(s.played))] // Prev leaves nothing to go on to
	s.ahead = s.ahead[:0]
	for i := range s.count {
		if !s.dead[i] {
			s.ahead = append(s.ahead, i)
		}
	}
	for i := len(s.ahead) - 1; i > 0; i-- {
		s.swap(i, s.random(i+1))
	}
}

func (s *Shuffle) swap(i, j int) { s.ahead[i], s.ahead[j] = s.ahead[j], s.ahead[i] }

func (s *Shuffle) random(n int) int {
	if s.Pick != nil {
		return s.Pick(n)
	}
	return rand.IntN(n) //nolint:gosec // an order of songs
}

// now is the song on air, or taken off it last.
func (s *Shuffle) now() (i int, ok bool) {
	if len(s.played) == 0 {
		return 0, false
	}
	return s.played[s.at], true
}

// Begun reports whether any of the songs has been played.
func (s *Shuffle) Begun() bool { return len(s.played) > 0 }

// On is song i put on air. One picked by hand is played for this round, and the
// songs gone back past are left behind.
func (s *Shuffle) On(i int) {
	if now, ok := s.now(); i < 0 || i >= s.count || ok && i == now {
		return
	}
	s.play(i)
}

// play has song i on air after what was played up to now.
func (s *Shuffle) play(i int) {
	if len(s.played) > 0 {
		s.played = s.played[:s.at+1]
	}
	if len(s.played) == SongsMost {
		s.played = slices.Delete(s.played, 0, 1)
	}
	s.played = append(s.played, i)
	s.at, s.back = len(s.played)-1, false
	s.ahead = slices.DeleteFunc(s.ahead, func(a int) bool { return a == i })
}

// Next is the song to put on after the one on air, not ok with no songs.
func (s *Shuffle) Next() (i int, ok bool) {
	s.back = false
	if s.at+1 < len(s.played) { // Prev went back past it
		s.at++
		return s.played[s.at], true
	}
	if len(s.ahead) == 0 {
		s.round()
	}
	if len(s.ahead) == 0 {
		return 0, false
	}
	last := len(s.ahead) - 1
	if now, begun := s.now(); begun && last > 0 && s.ahead[last] == now {
		s.swap(last, s.random(last)) // the one just played, as a round turns
	}
	i = s.ahead[last]
	s.play(i)
	return i, true
}

// Prev is the song played before the one on air, or that one again if it was the
// first.
func (s *Shuffle) Prev() (i int, ok bool) {
	if !s.Begun() {
		return s.Next()
	}
	s.at, s.back = max(s.at-1, 0), true
	return s.played[s.at], true
}

// Dead is the song on air not playing: it was never played, and i is the one to
// put on in its place, the way the hand was going. It is not ok when none plays.
func (s *Shuffle) Dead() (i int, ok bool) {
	dead, ok := s.now()
	if !ok {
		return 0, false
	}
	if s.dead == nil {
		s.dead = map[int]bool{}
	}
	s.dead[dead] = true
	gone := func(a int) bool { return s.dead[a] }
	before := slices.DeleteFunc(slices.Clone(s.played[:s.at]), gone)
	s.played = slices.Concat(before, slices.DeleteFunc(slices.Clone(s.played[s.at+1:]), gone))
	s.ahead = slices.DeleteFunc(s.ahead, gone)
	if len(s.dead) >= s.count {
		s.dead, s.at = nil, 0 // the next hand on the Radio tries them all again
		return 0, false
	}
	if s.back && len(before) > 0 {
		s.at = len(before) - 1
		return s.played[s.at], true
	}
	s.at = len(before) - 1
	return s.Next()
}

// Heard is the song on air playing.
func (s *Shuffle) Heard() { s.dead = nil }
