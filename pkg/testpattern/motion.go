package testpattern

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/videoin"
)

// Size is the size p is drawn at where nothing asks for another: as a television has it,
// or smaller for one that is drawn anew for each frame.
func (p Pattern) Size() (w, h int) {
	switch p {
	case BarsHD:
		return 640, 360
	case Orbit:
		return 320, 240
	}
	return 640, 480
}

// RateMost is the most that a pattern slides, in pictures a second.
const RateMost = 1

// Motion is where a pattern is: how far it has slid to the right, as a part of its
// width, or for one that moves by itself the seconds that Draw takes.
type Motion struct{ Slide, Seconds float64 }

// Advance goes on for seconds at rate, pictures a second to the right. A pattern that
// stands is where it was drawn, and Orbit's disk goes round so many times more.
func (m *Motion) Advance(p Pattern, rate, seconds float64) {
	switch {
	case p.Moves():
		m.Slide = 0
		m.Seconds += seconds * (1 + rate*orbitSeconds)
	case rate == 0:
		m.Slide = 0
	default:
		m.Slide += rate * seconds
		m.Slide -= math.Floor(m.Slide)
	}
}

// Shown is f slid to the right by slide of its width, round to the left again, at a level
// of 0 to 1, in dst if that is the size, else in a new frame.
func Shown(f *videoin.Frame, slide, level float64, dst *videoin.Frame) *videoin.Frame {
	if dst == nil || dst.W != f.W || dst.H != f.H {
		dst = &videoin.Frame{W: f.W, H: f.H, Pix: make([]byte, len(f.Pix))}
	}
	dst.Seq++
	dst.Still = f.Still && slide == 0
	stride := 4 * f.W
	by := 4 * int((slide-math.Floor(slide))*float64(f.W)) % max(stride, 1)
	for from := 0; from < len(f.Pix); from += stride {
		row, out := f.Pix[from:from+stride], dst.Pix[from:from+stride]
		copy(out[by:], row)
		copy(out, row[stride-by:])
	}
	if level >= 1 {
		return dst
	}
	var levels [256]byte
	for i := range levels {
		levels[i] = byte(math.Round(float64(i) * max(level, 0)))
	}
	for i := 0; i+4 <= len(dst.Pix); i += 4 {
		p := dst.Pix[i : i+4]
		p[0], p[1], p[2] = levels[p[0]], levels[p[1]], levels[p[2]]
	}
	return dst
}
