package dla

import (
	"math"
	"time"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/harmony"
	"github.com/0magnet/chaosrack/pkg/piecework"
)

// Extent is half the side of the picture.
const Extent = 3.0

// reach is how far a cluster grows in it.
const reach = 0.95 * Extent

// The Colors of a Growth.
const (
	ColorTime = iota // when each speck came
	ColorArm         // which of those on the seed it goes back to
	ColorFlow        // how many are on it in all, as a river has more water downstream
)

// Growth is a cluster at a panel's knobs.
type Growth struct {
	Listener *harmony.Listener
	Of       Settings
	Grow     int     // how many of its specks are there, of CountMax
	Feed     float64 // how much of the rest comes with a loud signal
	Color    int
	View     beampath.View

	bench piecework.Bench[Settings, *tree]
	heard float64
	sound beampath.Cycle
}

// NewGrowth is a Growth that has heard nothing.
func NewGrowth() *Growth {
	return &Growth{Listener: harmony.NewListener(), Of: Settings{Stick: 1}, Grow: CountMax, bench: piecework.Bench[Settings, *tree]{
		Budget: 7 * time.Millisecond, Make: func() *tree { return &tree{} },
	}}
}

// Hear takes the next samples of the signal, rate a second.
func (s *Growth) Hear(x []float32, rate int) { s.Listener.Hear(x, rate) }

// Press tells it which of the rack's keys are down (harmony.Listener).
func (s *Growth) Press(held, struck []int) { s.Listener.Press(held, struck) }

// Reach is how far the figure goes from its middle.
func (s *Growth) Reach() float64 { return Extent }

// Settle has every cluster grown at once.
func (s *Growth) Settle() { s.bench.Budget = math.MaxInt64 }

// Advance moves the notes' light on dt seconds.
func (s *Growth) Advance(dt float64) {
	if dt <= 0 {
		return
	}
	s.bench.Frame()
	s.Listener.Advance(min(dt, 0.25))
	s.heard = 0
	for _, l := range s.Listener.Level {
		s.heard = max(s.heard, l)
	}
}

// want is how many specks the knob asks for, and fed how many there are to be with
// what the signal brings.
func (s *Growth) want() int { return min(max(s.Grow, 1), CountMax) }

func (s *Growth) fed() int {
	n := s.want()
	return n + int(float64(CountMax-n)*min(max(s.Feed*s.heard, 0), 1))
}

// Count is how many specks are there now.
func (s *Growth) Count() int { return min(s.fed(), len(s.bench.Kept(s.Of).specks)) }

// Dimension is the cluster's, or 0 where it has too few specks to say or grew from
// more than a point.
func (s *Growth) Dimension() float64 {
	if s.Of.Seed != SeedPoint {
		return 0
	}
	return s.bench.Kept(s.Of).Dimension(s.fed())
}

// The light: a cluster's at rest, that of its thinnest twigs, under a note, and what
// a note adds.
const (
	restLight = 1.35
	twigLight = 0.6
	underNote = 0.35
	noteLight = 1.7
	seedLight = 0.12
	// crowd is how many specks halve the light, for a close cluster not to glare.
	crowd = 30000
	// repaintPart is the part of itself a cluster grows by from picture to picture.
	repaintPart = 40
	// backLight is the light on the far side of one in space.
	backLight = 0.35
	// spaceLight is how much more light one in space has, as most of it is not in front.
	spaceLight = 1.35
	hueFrom    = 0.03
	hueWide    = 0.9
	// timeBend has the colors go with the cluster's radius rather than its count.
	timeBend   = 0.6
	goldenPart = 0.6180339887
)

// Beam puts the cluster now in path.
func (s *Growth) Beam(path *beampath.Path) {
	t := s.bench.Kept(s.Of)
	t.Want = max(s.want(), s.fed())
	t = s.bench.Shown(s.Of)
	n := min(s.fed(), len(t.specks))
	if grown := n - t.shown; n < s.fed() && !t.round && t.shown > 0 && grown >= 0 && grown < n/repaintPart {
		n = t.shown // the time is better spent on growing
	}
	t.paint(n, s.Color)
	path.Put(t.vertices, t.lights)
	if s.Of.Space {
		path.DimFar(s.View, reach, backLight)
	}
	if s.heard == 0 {
		return
	}
	// Each note has a twelfth of the specks, the lowest the first that came.
	under := 1 + (underNote-1)*s.heard
	for i, at := range t.places {
		if at >= 0 {
			path.Lights[i] *= float32(under + noteLight*s.Listener.Level[int(at)*harmony.Classes/n])
		}
	}
}

// Cycle is the sound: out along every branch and back, across on X, up on Y and in
// space its depth on Z. It is that of the first specks of the knob's count, whatever
// the signal brings. While those of new settings grow the last sound goes on.
func (s *Growth) Cycle() beampath.Cycle {
	t := s.bench.Kept(s.Of)
	c, there := t.listen(s.want())
	if !there && (len(s.sound.Places) == 0 || len(t.specks) == 0) {
		budget := s.bench.Budget // perhaps nothing draws it, and so nobody else does
		if len(s.sound.Places) == 0 {
			budget = math.MaxInt64
		}
		t.Want = min(s.want(), soundSpecks)
		t.Work(budget)
		c, there = t.listen(s.want())
	}
	if there {
		s.sound = c
	}
	return s.sound
}
