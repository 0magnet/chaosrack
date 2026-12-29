package kleinian

import (
	"math"
	"time"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/harmony"
	"github.com/0magnet/chaosrack/pkg/piecework"
)

// Extent is half the side of the picture.
const Extent = 3.0

// reach is how far the sets go in it, and the sphere's radius.
const reach = 0.92 * Extent

// The Colors of a LimitSet.
const (
	ColorWord   = iota // where its word is among all words, by its letters in turn
	ColorLetter        // which of the four letters its word begins with
	ColorDepth         // how many letters it took to find it
)

// LimitSet is the limit set of a group at a panel's knobs.
type LimitSet struct {
	Listener *harmony.Listener
	Group    int    // of Groups
	Off      Traces // how far the traces are from the group's
	Fine     int    // 1 to FineMax
	Sphere   bool   // on Riemann's sphere, and not in the plane
	Color    int
	View     beampath.View

	bench piecework.Bench[Settings, *drawing]
	heard float64
	sound beampath.Cycle
}

// NewLimitSet is a LimitSet that has heard nothing.
func NewLimitSet() *LimitSet {
	return &LimitSet{Listener: harmony.NewListener(), Fine: FineMax, bench: piecework.Bench[Settings, *drawing]{
		Budget: 7 * time.Millisecond, Make: func() *drawing { return &drawing{} },
	}}
}

// Hear takes the next samples of the signal, rate a second.
func (s *LimitSet) Hear(x []float32, rate int) { s.Listener.Hear(x, rate) }

// Press tells it which of the rack's keys are down (harmony.Listener).
func (s *LimitSet) Press(held, struck []int) { s.Listener.Press(held, struck) }

// Reach is how far the figure goes from its middle.
func (s *LimitSet) Reach() float64 { return Extent }

// Settle has every line made as fine as it gets at once.
func (s *LimitSet) Settle() { s.bench.Budget = math.MaxInt64 }

// Advance moves the notes' light on dt seconds.
func (s *LimitSet) Advance(dt float64) {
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

// settings are what the knobs ask for.
func (s *LimitSet) settings() Settings {
	of := Settings{Group: min(max(s.Group, 0), len(Groups)-1), Fine: min(max(s.Fine, 1), FineMax), Sphere: s.Sphere}
	home := &Groups[of.Group]
	t := Traces{A: home.Traces.A + s.Off.A, B: home.Traces.B + s.Off.B}
	// The trace of both is as far from the one that closes the line as the group's.
	t.AB = Parabolic(t.A, t.B) + home.Traces.AB - Parabolic(home.Traces.A, home.Traces.B) + s.Off.AB
	of.Traces = t
	return of
}

// Traces are those of the group now.
func (s *LimitSet) Traces() Traces { return s.settings().Traces }

// Deep is how many letters the longest word of the line has.
func (s *LimitSet) Deep() int { return s.bench.Kept(s.settings()).shown.deep }

// Dimension is the line's, as far as it is known, or 0.
func (s *LimitSet) Dimension() float64 { return s.bench.Kept(s.settings()).Dimension() }

// The light: the line's at rest, under a note, and what a note adds.
const (
	restLight = 1.05
	underNote = 0.35
	noteLight = 1.7
	// crowd is how many places halve the light, for a close line not to glare.
	crowd = 90000
	// backLight is the light on the sphere's far side.
	backLight = 0.3
	// sphereLight is how much more light it has there, as most of it is not in front.
	sphereLight = 1.2
	hueFrom     = 0.03
	hueWide     = 0.9
)

// Beam puts the line now in path.
func (s *LimitSet) Beam(path *beampath.Path) {
	d := s.bench.Shown(s.settings())
	d.paint(s.Color)
	path.Put(d.vertices, d.lights)

	if s.Sphere {
		path.DimFar(s.View, reach, backLight)
	}
	if s.heard == 0 {
		return
	}
	under := 1 + (underNote-1)*s.heard
	var notes [harmony.Classes]float32
	for i, l := range s.Listener.Level {
		notes[i] = float32(under + noteLight*l)
	}
	for i := range path.Lights {
		path.Lights[i] *= notes[d.notes[i]]
	}
}

// Cycle is the sound: once along the line and round, across on X, up on Y and on
// the sphere its height on Z.
// While that of new settings is being made the last one goes on.
func (s *LimitSet) Cycle() beampath.Cycle {
	d := s.bench.Kept(s.settings())
	if len(s.sound.Places) == 0 {
		for !d.heard {
			d.Work(math.MaxInt64)
		}
	} else if d.changes == 0 {
		d.Work(s.bench.Budget) // perhaps nothing draws it, and so nobody else does
	}
	if d.heard {
		s.sound = d.cycle
	}
	return s.sound
}

// drawing is a line as a beam draws it.
type drawing struct {
	Line
	vertices, lights []float32
	notes            []uint8 // which note lights each
	color, painted   int     // the color and the change they are of
	cycle            beampath.Cycle
	heard            bool // cycle is this line's
}

func (d *drawing) Begin(of Settings) {
	d.Line.Begin(of)
	d.painted, d.changes, d.heard = -1, 0, false
}

// Work takes the sound from an early pass, which has more places than are heard, so
// that it is there soon and the same however fine the picture is.
func (d *drawing) Work(budget time.Duration) bool {
	began := time.Now()
	if !d.heard {
		done := d.workTo(soundFine, budget)
		if d.heard = done || len(d.counts) >= soundFine; d.heard {
			d.cycle = d.shown.sound()
		}
		if budget -= time.Since(began); done || budget <= 0 {
			return done
		}
	}
	return d.Line.Work(budget)
}

// paint makes the path of the line, if that is not the one there is.
func (d *drawing) paint(color int) {
	if d.painted == d.changes && d.color == color {
		return
	}
	d.painted, d.color = d.changes, color
	d.vertices, d.lights, d.notes = d.vertices[:0], d.lights[:0], d.notes[:0]
	p := &d.shown
	rest := float32(restLight / (1 + float64(len(p.places))/crowd))
	if d.of.Sphere {
		rest *= sphereLight
	}
	deepest := math.Log(float64(max(p.deep, 2)))
	add := func(at [3]float32, hue, light float32, note uint8) {
		d.vertices = append(d.vertices, at[0], at[1], at[2], hue)
		d.lights, d.notes = append(d.lights, light), append(d.notes, note)
	}
	for i, at := range p.places {
		share := min(float64(p.shares[i]), 1)
		note := uint8(min(int(share*harmony.Classes), harmony.Classes-1)) //nolint:gosec // a note
		hue := share
		switch color {
		case ColorLetter:
			hue = math.Floor(min(share*4, 3)) / 3
		case ColorDepth:
			hue = math.Log(float64(max(p.deeps[i], 1))) / deepest
		}
		h := float32(hueFrom + hueWide*hue)
		if i > 0 && !p.joined[i] {
			n := len(d.vertices)
			add([3]float32{d.vertices[n-4], d.vertices[n-3], d.vertices[n-2]}, d.vertices[n-1], 0, note)
			add(at, h, 0, note)
		}
		add(at, h, rest, note)
	}
}

const (
	// soundFine is how many passes the line that is heard has.
	soundFine = 2
	// soundPlaces is how many places a round of the sound has, and soundHz how often
	// a second it goes round at SPD 0.
	soundPlaces = 2048
	soundHz     = 55
	// soundJump is how much faster the beam crosses a gap.
	soundJump = 8
)

// sound is the way along the line and round at one speed.
func (p *pass) sound() beampath.Cycle {
	n := len(p.places)
	if n < 2 {
		return beampath.Cycle{}
	}
	at := func(i int) beampath.Point {
		q := p.places[i%n]
		return beampath.Point{float64(q[0]), float64(q[1]), float64(q[2])}
	}
	ends, long := make([]float64, n), 0.0
	for i := range ends {
		far := math.Sqrt(apart(at(i), at(i+1)))
		if !p.joined[(i+1)%n] {
			far /= soundJump
		}
		long += far
		ends[i] = long
	}
	if !(long > 0) {
		return beampath.Cycle{}
	}
	out := beampath.Cycle{Hz: soundHz, Places: make([]beampath.Point, soundPlaces)}
	i := 0
	for k := range out.Places {
		to := long * float64(k) / soundPlaces
		for ends[i] <= to && i < n-1 {
			i++
		}
		from := 0.0
		if i > 0 {
			from = ends[i-1]
		}
		a, b := at(i), at(i+1)
		part := (to - from) / max(ends[i]-from, 1e-12)
		for j := range a {
			out.Places[k][j] = a[j] + part*(b[j]-a[j])
		}
	}
	return out.Fitted()
}
