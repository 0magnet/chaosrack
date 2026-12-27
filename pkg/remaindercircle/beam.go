package remaindercircle

import (
	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/harmony"
)

// Extent is half the side of the picture.
const Extent = 3.0

// Circle is the chords at a panel's knobs.
type Circle struct {
	Listener *harmony.Listener
	Mod      int
	Seq      Sequence
	Mul      int     // what a sequence is multiplied by
	Times    float64 // and each point, with SequenceTimes
	Lift     float64 // how high the chords climb, 0 to 1

	made   circleMade
	chords []Chord
	period int
	zeros  int
	cycle  beampath.Cycle
	heard  float64
}

type circleMade struct {
	mod, mul int
	seq      Sequence
	times    float64
}

// NewCircle is a Circle that has heard nothing.
func NewCircle() *Circle {
	return &Circle{Listener: harmony.NewListener(), Mod: 25, Mul: 1, Times: 2}
}

// Hear takes the next samples of the signal, rate a second.
func (c *Circle) Hear(x []float32, rate int) { c.Listener.Hear(x, rate) }

// Press tells it which of the rack's keys are down (harmony.Listener).
func (c *Circle) Press(held, struck []int) { c.Listener.Press(held, struck) }

// Reach is how far the figure goes from its middle.
func (c *Circle) Reach() float64 { return Extent }

// Advance moves the notes' light on dt seconds.
func (c *Circle) Advance(dt float64) {
	c.join()
	if dt <= 0 {
		return
	}
	c.Listener.Advance(min(dt, 0.25))
	c.heard = 0
	for _, l := range c.Listener.Level {
		c.heard = max(c.heard, l)
	}
}

// join works the chords out, if a knob has moved.
func (c *Circle) join() {
	now := circleMade{
		min(max(c.Mod, ModMin), ModMax), max(c.Mul, 1),
		min(max(c.Seq, 0), SequenceTimes), min(max(c.Times, 1), TimesMax),
	}
	if now == c.made {
		return
	}
	c.made = now
	if now.seq == SequenceTimes {
		c.chords, c.period, c.zeros = ChordsTimes(now.mod, now.times), 0, 0
		c.cycle = cycleTimes(now.times)
		return
	}
	p := Remainders(now.seq, now.mod, now.mul)
	c.chords, c.period, c.zeros = ChordsInOrder(p), 0, 0
	if p.Bounded {
		c.period, c.zeros = p.Len(), p.Zeros()
	}
	c.cycle = cycleInOrder(p.Terms, now.mod)
}

// Counts are how many remainders there are until they repeat and how many of
// them are 0, both 0 where they never repeat or there is no sequence.
func (c *Circle) Counts() (period, zeros int) {
	c.join()
	return c.period, c.zeros
}

const (
	radius = Extent * 0.87
	// climb is half the height of the tower at a Lift of 1.
	climb = Extent * 0.7
	// rimSteps is how many pieces the circle is drawn in, and dotsMost how many
	// points it can have and still tell them apart.
	rimSteps = 180
	dotsMost = 64
)

// at is where a place on the circle is, part of the way up the tower.
func (c *Circle) at(place, part float64) beampath.Point {
	x, y := Place(place, c.made.mod)
	return beampath.Point{radius * x, radius * y, climb * min(max(c.Lift, 0), 1) * (2*part - 1)}
}

// The light: a chord's at rest when there are few, under a note, and what a note
// adds.
const (
	restLight = 1.25
	underNote = 0.3
	noteLight = 1.9
	rimLight  = 0.6
	hueFrom   = 0.04
	hueWide   = 0.86
)

// lights is how lit the chords from each point are by the notes. The circle is
// the octave: C lights the twelfth of it that starts at the top, and each
// semitone the next. With fewer than twelve points each note has the point
// before its place.
func (c *Circle) lights() []float64 {
	out := make([]float64, c.made.mod)
	for note, l := range c.Listener.Level {
		first := (note*c.made.mod + harmony.Classes - 1) / harmony.Classes
		if c.made.mod < harmony.Classes {
			first = note * c.made.mod / harmony.Classes
		}
		for n := first; n < len(out) && (n == first || n*harmony.Classes < (note+1)*c.made.mod); n++ {
			out[n] = max(out[n], l)
		}
	}
	return out
}

// Beam puts the chords now in path.
func (c *Circle) Beam(path *beampath.Path) {
	c.join()
	path.Reset()
	for i := range rimSteps + 1 {
		part := float64(i) / rimSteps
		at := c.at(part*float64(c.made.mod), 0)
		if i == 0 {
			path.Begin(at, hueFrom, rimLight)
			continue
		}
		path.To(at, hueFrom+hueWide*part, rimLight)
	}
	if m := c.made.mod; m <= dotsMost {
		for n := range m {
			path.Rest(c.at(float64(n), 0), Extent*0.011, hueFrom+hueWide*float64(n)/float64(m), 1.7*(1-0.4*c.heard))
		}
	}
	lit := c.lights()
	// Many lines over each other are bright by themselves.
	rest := restLight / (1 + float64(len(c.chords))/500)
	rest += (underNote*rest - rest) * c.heard
	for i, chord := range c.chords {
		part, next := float64(i)/float64(len(c.chords)), float64(i+1)/float64(len(c.chords))
		if c.made.seq == SequenceTimes {
			next = part
		}
		light := rest + noteLight*lit[int(chord.From)]
		path.Begin(c.at(chord.From, part), hueFrom+hueWide*part, light)
		path.To(c.at(chord.To, next), hueFrom+hueWide*part, light)
	}
}

const (
	// cycleSteps is how many remainders a second the sound goes through at SPD 0.
	cycleSteps = 48000
	// cycleHz is how often a second it goes round with SequenceTimes.
	cycleHz = 440
	// cyclePlaces is how many places that round is taken at.
	cyclePlaces = 2048
)

// Cycle is the sound: the remainders' places one after another, across on X and
// up on Y, and with SequenceTimes the curve the chords touch.
func (c *Circle) Cycle() beampath.Cycle {
	c.join()
	return c.cycle
}

func cycleInOrder(terms []int, m int) beampath.Cycle {
	out := beampath.Cycle{Hz: cycleSteps / float64(len(terms))}
	for _, t := range terms {
		x, y := Place(float64(t), m)
		out.Places = append(out.Places, beampath.Point{x, y})
	}
	return out.Fitted()
}

func cycleTimes(k float64) beampath.Cycle {
	out := beampath.Cycle{Hz: cycleHz, Places: make([]beampath.Point, cyclePlaces)}
	for i := range out.Places {
		x, y := Touch(float64(i)/cyclePlaces, k)
		out.Places[i] = beampath.Point{x, y}
	}
	return out.Fitted()
}
