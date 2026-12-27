package videoscope

import _ "embed" // the script

// Script is both scopes on a graphics card, as the body of a JavaScript function of a
// canvas: PaintWaveform's picture at its left and PaintVector's beside it.
//
// It answers null where the card cannot add up counts, else a function of a picture, its
// size and a Step, which answers false for a picture that may not be read.
//
//go:embed scopes.js
var Script string

// StepCount is how many numbers a Step has.
const StepCount = 16

// Step is what Script is told besides the picture.
type Step [StepCount]float32

// Step is s and look for Script. s.Line is to be no more than the picture has.
func (s *Settings) Step(look Look) (out Step) {
	m := s.Matrix()
	for i, x := range [...]float64{
		float64(s.Show), float64(s.Line), s.gain() * VectorSize / 2 / vectorReach, max(look.Beam, 0),
		m.red, m.green, m.blue, m.u,
		m.v, float64(look.Color[0]) / 255, float64(look.Color[1]) / 255, float64(look.Color[2]) / 255,
	} {
		out[i] = float32(x)
	}
	if look.Tinted {
		out[12] = 1
	}
	return out
}
