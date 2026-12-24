package attractor

import "github.com/0magnet/chaosrack/pkg/harmony"

// Seen is a point of a figure on the screen: across, down and how near.
type Seen func(p [3]float64) (x, y, near float64)

// PlayedFigure is a figure a hand plays where it touches it, while a knob of
// its own says so. Off the figure, or with the knob off, the hand turns it.
type PlayedFigure interface {
	SoundFigure
	// Touch is the hand at x, y: kind is "down", "move" or "up". It reports
	// whether the figure has the hand.
	Touch(see Seen, x, y float64, kind string) bool
}

// ChordFigure is a PlayedFigure whose touch is notes on the Keys.
type ChordFigure interface {
	PlayedFigure
	// ChordTouched is the chord under the hand, none when it is off.
	ChordTouched() []int
	// ChordHelper is what a key of the Keys plays while the figure is on show.
	ChordHelper() harmony.Helper
}

// ChordTouchKey stands for the hand on the figure among the keys held down.
const ChordTouchKey = -1

// ChordHelper is the torus's.
func (t harmonyTorus) ChordHelper() harmony.Helper { return t.Helper }

// ChordTouched is the chord of the triangle under the hand.
func (t harmonyTorus) ChordTouched() []int { return t.hand.notes }

// Touch plays the triangle under the hand, and goes on to the next as it is
// drawn over the torus. Past the edge the last one is held.
func (t harmonyTorus) Touch(see Seen, x, y float64, kind string) bool {
	h := t.hand
	if kind == "up" || !t.Helper.Walk {
		was := h.on
		*h = torusHand{}
		return was
	}
	if kind == "move" && !h.on {
		return false
	}
	at, ok := t.TriadAt(see, x, y)
	if !ok || h.on && at == h.at {
		return h.on
	}
	h.on, h.at = true, at
	h.notes = at.Voiced(t.Helper.Scale, max(t.Helper.Notes, 3))
	return true
}

// torusHand is the hand on the torus.
type torusHand struct {
	on    bool
	at    harmony.Triad
	notes []int
}
