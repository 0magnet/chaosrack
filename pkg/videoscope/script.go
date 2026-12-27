package videoscope

import (
	_ "embed" // the script
	"math"
)

// Script is both scopes on a graphics card, as the body of a JavaScript function of a
// canvas: PaintWaveform's picture at its left and PaintVector's beside it.
//
// It answers null where the card cannot add up counts, else a function of a picture, its
// size and a Step, which answers false for a picture that may not be read.
//
//go:embed scopes.js
var Script string

// StepCount is how many numbers a Step has.
const StepCount = 20

// Step is what Script is told besides the picture.
type Step [StepCount]float32

// Step is s for Script, with the looks that the waveform and the vectorscope are painted
// with. s.Line is to be no more than the picture has.
func (s *Settings) Step(waveform, vector Look) (out Step) {
	m := s.Matrix()
	tinted := 0.
	if vector.Tinted {
		tinted = 1
	}
	turn, up := math.Sincos(s.Turn * math.Pi / 180)
	for i, x := range [...]float64{
		float64(s.Show), float64(s.Line), s.gain() * VectorSize / 2 / vectorReach, max(waveform.Beam, 0),
		m.red, m.green, m.blue, m.u,
		m.v, float64(waveform.Color[0]) / 255, float64(waveform.Color[1]) / 255, float64(waveform.Color[2]) / 255,
		tinted, s.waveGain(), 255 * s.wavePosition(), max(vector.Beam, 0),
		up, turn,
	} {
		out[i] = float32(x)
	}
	return out
}
