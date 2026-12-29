package differentialmotion

import (
	"math"
	"slices"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// Scale is which notes the dots have, from the slowest dot up.
type Scale int

// The scales. With ScaleOff no dot plays.
const (
	ScaleOff Scale = iota
	ScaleChromatic
	ScaleMajor
	ScaleMinor
	ScalePentatonic
)

// ScaleNames are the scales by name.
var ScaleNames = []string{"off", "chromatic", "major", "minor", "pentatonic"}

var scaleSteps = [][]int{
	{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11},
	{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11},
	{0, 2, 4, 5, 7, 9, 11},
	{0, 2, 3, 5, 7, 8, 10},
	{0, 2, 4, 7, 9},
}

// Note is the MIDI key of the dot of that speed, when dot 1 has the key
// lowest. One past the top of the keyboard is taken octaves down onto it.
func (s Scale) Note(speed, lowest int) int {
	steps := scaleSteps[min(max(int(s), 0), len(scaleSteps)-1)]
	n := max(speed-1, 0)
	key := lowest + 12*(n/len(steps)) + steps[n%len(steps)]
	for key > keysynth.RangeHigh {
		key -= 12
	}
	return key
}

// Strike is a note a dot plays: Wait seconds from now, at Level of a key's.
type Strike struct {
	Key         int
	Wait, Level float64
}

const (
	// StrikeSeconds is how long a dot holds its key.
	StrikeSeconds = 0.12
	// strikesMost is how many notes one frame plays: at half a round every
	// other dot crosses at once.
	strikesMost = 16
	// moveMost is the furthest dot 1 goes in a frame for it to be a move, and
	// not another place gone to, and pauseMost the longest such frame.
	moveMost  = 0.02
	pauseMost = 0.5
)

// strikes are the notes of the dots that crossed in a frame of dt seconds.
func (s Scale) strikes(crossed []Crossing, lowest int, dt float64) []Strike {
	if s <= ScaleOff || len(crossed) == 0 {
		return nil
	}
	var out []Strike
	level := 0.7 / math.Sqrt(math.Sqrt(float64(min(len(crossed), strikesMost))))
	for i := range min(len(crossed), strikesMost) {
		c := crossed[i*len(crossed)/min(len(crossed), strikesMost)]
		key := s.Note(c.Speed, lowest)
		if slices.ContainsFunc(out, func(o Strike) bool { return o.Key == key }) {
			continue
		}
		out = append(out, Strike{key, c.Part * dt, level})
	}
	return out
}
