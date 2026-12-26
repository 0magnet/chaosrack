package effectchain

import (
	"math"
	"slices"
)

// chordAtRest is the chord before a key has been held: C major, from the C
// below middle C.
var chordAtRest = []int{48, 52, 55}

// chordHighest is the highest note a chord is filled up to, or taken with.
const chordHighest = 96

// NewSettings are the settings with every knob at 0 and the chord at rest.
func NewSettings() *Settings {
	s := &Settings{}
	s.ChordSet(chordAtRest)
	return s
}

// ChordSet takes the MIDI notes held, reporting whether that is another chord.
// Fewer than ChordSize are filled up with their octaves, and none leaves the
// last chord there.
func (s *Settings) ChordSet(notes []int) bool {
	if len(notes) == 0 {
		return false
	}
	held := slices.Clone(notes)
	slices.Sort(held)
	held = slices.Compact(held)
	was := s.Chord
	for i := range s.Chord {
		note := held[i%len(held)] + 12*(i/len(held))
		if note > chordHighest {
			s.Chord[i] = 0
			continue
		}
		s.Chord[i] = 440 * math.Pow(2, float64(note-69)/12)
	}
	return s.Chord != was
}
