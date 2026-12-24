// Package playedstring is a string a hand plays: plucked, bowed or struck
// where it is touched. It moves as the sum of its modes, and the sound is made
// from the same ones.
package playedstring

import (
	"math"
	"slices"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

// How is the way the string is played.
type How int

// The ways, in the order of the PLAY knob.
const (
	Off How = iota
	Pluck
	Bow
	Strike
)

// Names are the ways'.
var Names = []string{"off", "pluck", "bow", "strike"}

const (
	modesMost = 32

	// Half is half the string's length in the model's units, and heightMost
	// how far it can be pulled.
	Half       = 3.0
	heightMost = 1.0

	fallen = 6.9 // time constants to a thousandth
	keyAt  = 0.12
)

// mode is one way of the string's to swing: amp times the sine of its phase,
// at hz, falling with time constant tau.
type mode struct {
	n       int
	amp     float64
	hz, tau float64
	quarter bool // it starts at its height, as a string let go does
}

// String is one, at a panel's knobs.
type String struct {
	How   How
	Note  float64 // its MIDI note
	Ring  float64 // seconds it sounds for
	Stiff float64 // 0 to 1, how far from harmonic it is
	Slow  float64 // how many times slower it is seen to move than it does
	View  beampath.View

	modes  []mode
	since  float64 // seconds since it was let go
	freed  float64 // since when it has been falling
	steady bool    // a bow keeps it going
	pull   [2]float64
	pulled bool // held at pull: how far along, and how high

	keys   []int // those down at the last look
	hand   hand
	stroke Stroke
}

// hand is a touch going on.
type hand struct {
	on     bool
	how    How // as PLAY was when it began
	at     float64
	height float64
}

// NewString is a string at rest.
func NewString() *String { return &String{Note: 48, Ring: 4, Stiff: 0.1, Slow: 200} }

// Hz is the pitch.
func (s *String) Hz() float64 { return 440 * math.Exp2((s.Note-69)/12) }

// modesOf are the modes a touch starts, of a string at hz: at is how far along
// it was, 0 to 1. Their heights are the string's own, 1 at the most.
func (s *String) modesOf(how How, hz, at float64) []mode {
	at = min(max(at, 0.02), 0.98)
	stiff := 4e-4 * s.Stiff * s.Stiff * 10
	var out []mode
	for n := 1; n <= modesMost; n++ {
		f := float64(n)
		m := mode{n: n, hz: hz * f * math.Sqrt((1+stiff*f*f)/(1+stiff)), tau: s.Ring / fallen / (1 + 0.25*(f-1))}
		if m.hz > 18000 {
			break
		}
		there := math.Sin(f * math.Pi * at) // none where the mode stands still
		switch how {
		case Strike:
			soft := f / 14
			m.amp = 0.9 * there / f * math.Exp(-soft*soft)
		case Bow: // Helmholtz's motion: a corner that runs round
			m.hz = hz * f
			m.amp = 0.7 / (f * f) * min(3*math.Abs(there), 1)
		default: // the corner it is pulled to
			m.amp = 2 * there / (math.Pi * math.Pi * f * f * at * (1 - at))
			m.quarter = true
		}
		out = append(out, m)
	}
	return out
}

// height is how far the string is from its rest a share x of the way along,
// t seconds after it was let go. Its swinging is slowed, as a strobe lamp
// shows it, and its falling away is not.
func (s *String) height(x, t float64) float64 {
	if s.pulled {
		at, h := s.pull[0], s.pull[1]
		if x < at {
			return h * x / at
		}
		return h * (1 - x) / (1 - at)
	}
	sum := 0.0
	for _, m := range s.modes {
		left := 1.0
		if !s.steady {
			left = math.Exp((s.freed - t) / m.tau)
		}
		if left < 1e-3 {
			continue
		}
		phase := 2 * math.Pi * m.hz * t / max(s.Slow, 1)
		if m.quarter {
			phase += math.Pi / 2
		}
		sum += m.amp * left * math.Sin(phase) * math.Sin(float64(m.n)*math.Pi*x)
	}
	return sum * s.pull[1]
}

// Advance moves the string on dt seconds.
func (s *String) Advance(dt float64) {
	if !s.pulled {
		s.since += dt
	}
}

// Press has the string show the key of the Keys struck last, or the highest new
// one of those down, which a player or the Matrix may hold: struck at the
// hammer's usual place. The Keys sound it themselves.
func (s *String) Press(held, struck []int) {
	key := -1
	for _, k := range held {
		if !slices.Contains(s.keys, k) {
			key = max(key, k)
		}
	}
	s.keys = append(s.keys[:0], held...)
	if len(struck) > 0 {
		key = struck[len(struck)-1]
	}
	if key >= 0 && !s.hand.on {
		s.begin(s.modesOf(Strike, 440*math.Exp2(float64(key-69)/12), keyAt), 0.8)
	}
}

func (s *String) begin(modes []mode, height float64) {
	s.modes, s.since, s.freed, s.steady, s.pulled = modes, 0, 0, false, false
	s.pull[1] = height
}

// Hear does nothing: the string makes a sound, and takes none.
func (s *String) Hear([4][]float32, int) {}

// Reach is how far it goes from its middle.
func (s *String) Reach() float64 { return Half * 1.005 }

const placesAlong = 256

// Beam puts the string in path: one line, from a stop at one end to the other's.
func (s *String) Beam(path *beampath.Path) {
	path.Reset()
	const stop = 0.18
	path.Begin([3]float64{-Half, -stop, 0}, 0, 0.7)
	path.To([3]float64{-Half, stop, 0}, 0, 0.7)
	path.To([3]float64{-Half, 0, 0}, 0, 1)
	for i := range placesAlong + 1 {
		x := float64(i) / placesAlong
		h := s.height(x, s.since)
		path.To([3]float64{Half * (2*x - 1), h, 0}, x, 1.2)
	}
	path.To([3]float64{Half, stop, 0}, 1, 0.7)
	path.To([3]float64{Half, -stop, 0}, 1, 0.7)
}
