package playedstring

import "math"

// Stroke is what the hand's last touch sounds. A rack plays it when Count goes
// up: the sound before it stops, and Sound, if there is one, begins.
type Stroke struct {
	Count int
	Sound []float32 // at Rate, its peak at 1
	Loop  bool      // it goes round for as long as Held
	Held  bool
	Fall  float64 // the time constant it falls with after, in seconds
}

// Rate is the samples a second of a Stroke.
const Rate = 48000

// Stroke is the last one.
func (s *String) Stroke() Stroke { return s.stroke }

// Touch is the hand at x, y on the screen, where see puts a point of the
// figure: kind is "down", "move" or "up". It reports whether the string has it.
func (s *String) Touch(see func(p [3]float64) (x, y, near float64), x, y float64, kind string) bool {
	if kind == "up" {
		was := s.hand.on
		s.hand.on = false
		if was {
			s.letGo()
		}
		return was
	}
	if kind == "down" && s.How == Off || kind == "move" && !s.hand.on {
		return false
	}
	at, height, off := s.under(see, x, y)
	if kind == "down" {
		if off > 0.35 {
			return false
		}
		s.hand = hand{on: true, how: s.How}
	}
	was := s.hand.at
	s.hand.at, s.hand.height = at, height
	switch s.hand.how {
	case Pluck:
		if kind == "down" {
			s.silence() // a finger on it stops it
			s.pull[0] = at
		}
		if math.Abs(height) < 0.12 {
			height = math.Copysign(0.12, height)
		}
		s.pull[1], s.pulled = height, true
	case Strike:
		if kind == "down" {
			s.begin(s.modesOf(Strike, s.Hz(), at), 0.8)
			s.sound(s.modes, false)
		}
	case Bow:
		if kind == "down" || math.Abs(at-was) > 0.02 {
			since := s.since
			s.begin(s.modesOf(Bow, s.Hz(), at), 0.8)
			s.steady = true
			if kind != "down" {
				s.since = since // the corner runs on
			}
			s.sound(s.modes, true)
		} else {
			s.hand.at = was
		}
	}
	return true
}

// letGo is the hand gone: the string swings free.
func (s *String) letGo() {
	switch s.hand.how {
	case Pluck:
		s.begin(s.modesOf(Pluck, s.Hz(), s.pull[0]), s.pull[1])
		s.sound(s.modes, false)
	case Bow:
		// It swings on from where the bow left it, falling away.
		s.steady, s.freed = false, s.since
		s.stroke.Held = false
	}
}

// silence stops what sounds.
func (s *String) silence() {
	s.modes = nil
	s.stroke = Stroke{Count: s.stroke.Count + 1}
}

// under is where along the string the hand is, how high, and how far from it,
// in the string's units.
func (s *String) under(see func(p [3]float64) (x, y, near float64), x, y float64) (at, height, off float64) {
	ax, ay, _ := see([3]float64{-Half, 0, 0})
	bx, by, _ := see([3]float64{Half, 0, 0})
	dx, dy := bx-ax, by-ay
	long := math.Hypot(dx, dy)
	if long < 1 {
		return 0.5, 0, math.Inf(1)
	}
	along := ((x-ax)*dx + (y-ay)*dy) / (long * long)
	at = min(max(along, 0.02), 0.98)
	mx, my, _ := see([3]float64{Half * (2*at - 1), 0, 0})
	ux, uy, _ := see([3]float64{Half * (2*at - 1), 1, 0})
	ux, uy = ux-mx, uy-my
	if up := ux*ux + uy*uy; up > 1 {
		height = min(max(((x-mx)*ux+(y-my)*uy)/up, -heightMost), heightMost)
	}
	// How far, by the string's own length on the screen.
	off = math.Hypot(x-mx, y-my) / long * 2 * Half
	if along < -0.03 || along > 1.03 {
		off = math.Inf(1)
	}
	return at, height, off
}

// sound makes the touch's sound of its modes, as the bridge hears them: a
// swing pushes on it by its height times its number.
func (s *String) sound(modes []mode, loop bool) {
	n, rounds := 0, 1.0
	if loop {
		// Whole swings, so that it joins itself.
		rounds = math.Max(math.Round(modes[0].hz/4), 1)
		n = int(math.Round(rounds * Rate / modes[0].hz))
	} else {
		n = int(min(s.Ring*1.05, 12) * Rate)
	}
	out := make([]float32, n)
	for _, m := range modes {
		step := 2 * math.Pi * m.hz / Rate
		last, fall := n, math.Exp(-1/(m.tau*Rate))
		if loop {
			step, fall = 2*math.Pi*rounds*float64(m.n)/float64(n), 1
		} else {
			last = min(n, int(fallen*1.3*m.tau*Rate))
		}
		// A turning point, a step a sample, is the sine.
		sin, cos := math.Sincos(step)
		x, y := m.amp*float64(m.n), 0.0
		cos, sin = cos*fall, sin*fall
		for i := range last {
			out[i] += float32(y)
			x, y = x*cos-y*sin, x*sin+y*cos
		}
	}
	peak := float32(0)
	for _, v := range out {
		peak = max(peak, v, -v)
	}
	loud := float32(min(0.3+0.7*math.Abs(s.pull[1]), 1))
	end := n / 50 // no step where it stops
	for i := range out {
		if peak > 0 {
			out[i] *= loud / peak
		}
		if left := n - i; !loop && left < end {
			out[i] *= float32(left) / float32(end)
		}
	}
	s.stroke = Stroke{Count: s.stroke.Count + 1, Sound: out, Loop: loop, Held: loop, Fall: s.Ring / fallen}
}
