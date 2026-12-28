// Package drawnsound plays a picture as the ANS of Evgeny Murzin plays its glass plate:
// left to right is time, low to high is pitch and bright is loud. Each row of the
// picture is a pure tone of its own, and a spectrogram of the sound is the picture again.
package drawnsound

import "math"

// Score is a picture as it is played: how bright each point is, 0 to 255, column by
// column and in each from the bottom up.
type Score struct {
	Wide, High int
	Levels     []byte
}

// ScoreOf is the score of RGBA pixels on black, row 0 the top.
func ScoreOf(pix []byte, wide, high int) *Score {
	s := &Score{Wide: wide, High: high, Levels: make([]byte, wide*high)}
	for y := range high {
		row, up := pix[4*y*wide:4*(y+1)*wide], high-1-y
		for x := range wide {
			p := row[4*x : 4*x+4]
			s.Levels[x*high+up] = byte((299*int(p[0]) + 587*int(p[1]) + 114*int(p[2])) / 1000) //nolint:gosec // at most 255
		}
	}
	return s
}

const (
	// loudRange is how far under a white point the darkest that is heard is, in dB:
	// about what a spectrogram shows between its darkest color and its brightest.
	loudRange = 40
	// loudLeast is the mean power of a column that is played as loud as any. The
	// loudest column of a darker picture stays under it.
	loudLeast = 1e-5
)

// Ink is what of a picture is heard.
type Ink struct {
	Dark  bool    // the dark points, as of a drawing on paper
	Floor float64 // 0 to 1: what is no brighter is silent
}

// Heard is the score as it is heard, each level as loud as ink has it, and so that the loudest column of the
// picture has a mean power of 1.
func (s *Score) Heard(ink Ink) *Heard {
	loud := make([]float32, 256)
	var power [256]float64
	for level := range loud {
		v := float64(level) / 255
		if ink.Dark {
			v = 1 - v
		}
		if v <= ink.Floor || ink.Floor >= 1 {
			continue
		}
		v = (v - ink.Floor) / (1 - ink.Floor)
		a := math.Pow(10, -loudRange*(1-v)/20)
		loud[level], power[level] = float32(a), a*a
	}
	most := loudLeast
	for x := range s.Wide {
		sum := 0.0
		for _, level := range s.Levels[x*s.High : (x+1)*s.High] {
			sum += power[level]
		}
		most = max(most, sum/float64(s.High))
	}
	gain := float32(1 / math.Sqrt(most))
	for level := range loud {
		loud[level] *= gain
	}
	return &Heard{Wide: s.Wide, High: s.High, Levels: s.Levels, Loud: loud}
}
