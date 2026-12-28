// Package videomusic is the Atari Video Music, C-240, of 1977: a box between a
// stereo and a television that draws the left and the right channel as colored
// diamonds. It follows the patent, US 4,081,829, stage by stage, the values of
// the parts are those of Atari's schematic CA010270, and a few things that
// neither says are measured in a recording of a real unit. The manual's entry
// on the model says which is which.
package videomusic

import "math"

// The raster (patent, FIG. 7: 228 clocks of the color clock to a line).
const (
	ColorClock = 3579545.0 // Hz
	LineClocks = 228
	FieldLines = 262
	FieldRate  = ColorClock / (LineClocks * FieldLines)
)

// Shape is a SHAPE button (patent, FIG. 7).
type Shape int

// The shapes. ShapeOff is ours: none of the buttons, a dark screen.
const (
	ShapeOff Shape = iota
	ShapeSolid
	ShapeHole
	ShapeRing
	ShapeAuto
)

// AutoAll is the AutoScan that has AUTO choose the shape too.
const AutoAll = ShapeAuto

// Arrays are how many pictures each button puts across and down.
var (
	ArraysAcross = [4]int{1, 2, 3, 5}
	ArraysDown   = [4]int{1, 2, 4, 8}
)

// Unit is the box, its panel and what is in its registers and capacitors.
type Unit struct {
	Gain     [2]float64 // left and right, 0 to 1
	Contour  [2]float64 // left and right, 0 to 1
	Shape    Shape
	Across   int // place in ArraysAcross
	Down     int // place in ArraysDown
	AutoRate int // place in AutoSeconds
	AutoScan Shape
	Depth    float64 // ours: how far the sound stands out of the screen

	channels [2]channel
	line     int     // that the beam is on
	toLine   float64 // samples until the next
	field    int     // counts the fields, for odd and even
	energies [2][FieldLines]float64
	counter  int
	auto     autoScan
	shown    Field
	fed      bool    // samples came since the last Advance
	owed     float64 // seconds of frames without any
}

// New is a Unit that has heard nothing, its panel as the rack opens it.
func New() *Unit {
	return &Unit{Gain: [2]float64{0.7, 0.45}, Contour: [2]float64{0.5, 0.5}, Shape: ShapeSolid, AutoScan: AutoAll, auto: autoScan{shape: ShapeSolid}}
}

// Hear plays the next samples of left and right, 1 as full scale, rate a second.
func (u *Unit) Hear(left, right []float32, rate int) {
	if rate <= 0 {
		return
	}
	n := max(len(left), len(right))
	u.play(n, float64(rate), func(i int) [2]float64 { return [2]float64{sampleAt(left, i), sampleAt(right, i)} })
	if n > 0 {
		u.fed, u.owed = true, 0
	}
}

func sampleAt(x []float32, i int) float64 {
	if i >= len(x) || x[i] != x[i] {
		return 0
	}
	return float64(x[i])
}

// silenceAfter is how many seconds of frames without a sample are a sound
// switched off and not one that is late.
const silenceAfter = 0.2

// Advance moves on dt seconds. A frame that brought samples owes nothing, however
// long it took, or a slow machine would only see the silence after them.
func (u *Unit) Advance(dt float64) {
	if u.fed {
		u.fed = false
		return
	}
	u.owed += min(max(dt, 0), 1)
	if u.owed > silenceAfter {
		const rate = 48000
		u.play(int(u.owed*rate), rate, func(int) [2]float64 { return [2]float64{} })
		u.owed = 0
	}
}

func (u *Unit) play(n int, rate float64, sample func(i int) [2]float64) {
	perLine := rate * LineClocks / ColorClock
	for c := range u.channels {
		u.channels[c].tuned(rate)
	}
	for i := range n {
		x := sample(i)
		for c := range u.channels {
			// Patent, FIG. 8: the counter hears one channel in odd fields, the other in even.
			if u.channels[c].hear(x[c], u.Gain[c], u.Contour[c]) && c == u.field&1 {
				u.counter = (u.counter + 1) & counterMask
			}
		}
		for u.toLine--; u.toLine <= 0; u.toLine += perLine {
			u.lineNext()
		}
	}
}

// lineNext has the beam at the start of the next line.
func (u *Unit) lineNext() {
	for c := range u.channels {
		u.energies[c][u.line] = u.channels[c].energy()
	}
	u.line++
	if u.line == FieldLines/2 && u.field%autoFields == 0 {
		u.auto.look(u)
	}
	if u.line < FieldLines {
		return
	}
	u.line = 0
	u.channels[u.field&1].count = u.counter
	u.counter = 0
	u.field++
	u.shown.scan(u)
}

// Shown is the last whole field, good until the next.
func (u *Unit) Shown() *Field { return &u.shown }

// Counts are the zero crossings kept of left and right.
func (u *Unit) Counts() [2]int { return [2]int{u.channels[0].count, u.channels[1].count} }

// counterMask is the counter's six bits (patent, Table I).
const counterMask = 63

// ColorTap is the delay line's tap, 1 to 16, that a count selects: narrow steps
// low down and wider ones higher up (patent, Table I).
func ColorTap(count int) int {
	switch count &= counterMask; {
	case count < 16:
		return 16 - count/2
	case count < 32:
		return 8 - (count-16)/4
	default:
		return 4 - (count-32)/8
	}
}

// ramp is a V-shaped ramp of 16 steps, 15 down to 0 and back up, each step long
// clocks or lines (patent, FIG. 6, VA to VD and HA to HD).
func ramp(at, long int) int {
	step := at / long
	if step>>4&1 == 0 {
		return 15 - step&15
	}
	return step & 15
}

// rampAcross is the ramp along a line for place i of ArraysAcross. The buttons
// take other taps of one divider, so that 3 and 5 are as many as the screen has
// room for. Which are turned over, and that 5 lies four clocks to the left, is
// measured in the recording.
func rampAcross(clock, i int) int {
	switch i {
	case 0:
		return ramp(clock, 8)
	case 1:
		return ramp(clock, 4)
	case 2:
		return 15 - ramp(clock, 2)
	default:
		return 15 - ramp(clock+4, 1)
	}
}

// rampDown is the ramp down the field for place i of ArraysDown.
func rampDown(line, i int) int { return ramp(line, 8>>min(max(i, 0), 3)) }

// decayPer is how much of a charge is left after a sample.
func decayPer(seconds, rate float64) float64 { return math.Exp(-1 / (seconds * rate)) }
