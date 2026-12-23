package keysynth

import "math"

// LevelGlideSeconds is how fast a level follows its knob: most of the way in
// this long. A level that jumps is heard as a click, and a knob being turned
// as a rasp.
const LevelGlideSeconds = 0.01

// LevelGlide is a level on its way to where its knob is, a sample at a time.
// Its first value is there at once.
type LevelGlide struct {
	at      float64
	started bool
}

// LevelGlideShare is how much of the way left a sample covers, at sr samples
// a second, for a glide of the given seconds.
func LevelGlideShare(sr, seconds float64) float64 { return 1 - math.Exp(-1/(seconds*sr)) }

// Next is the level a sample on, toward to by share of the way left.
func (g *LevelGlide) Next(to, share float64) float64 {
	switch d := to - g.at; {
	case !g.started:
		g.at, g.started = to, true
	case d == 0:
	case math.Abs(d) < 1e-6:
		g.at = to
	default:
		g.at += d * share
	}
	return g.at
}

// Rest has the next value be there at once, as the first is: for a level
// nothing sounds at.
func (g *LevelGlide) Rest() { *g = LevelGlide{} }

// Rise has it start from silence.
func (g *LevelGlide) Rise() { *g = LevelGlide{started: true} }

// At is the level now.
func (g *LevelGlide) At() float64 { return g.at }
