// Package fractalfigure draws fractals of lines as the path of one beam, lit
// by the notes: curves, sums of waves, trees and packed circles.
package fractalfigure

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/harmony"
)

// Extent is half the side of the picture.
const Extent = 3.0

// linesMost is how many lines a figure has at most: more are finer than a
// screen shows.
const linesMost = 12000

// Drawing is a figure's lines, and what lights them.
type Drawing struct {
	Listener *harmony.Listener

	remake func() // draws the figure anew if a knob has moved
	ends   []end
	cycle  beampath.Cycle
	heard  float64
}

// end is where a line goes to from the last end, or with lift where the beam
// goes dark.
type end struct {
	at    beampath.Point
	lift  bool
	note  int     // which of the twelve lights it
	along float64 // its place along the colors
}

func newDrawing() Drawing { return Drawing{Listener: harmony.NewListener()} }

// Hear takes the next samples of the signal, rate a second.
func (d *Drawing) Hear(x []float32, rate int) { d.Listener.Hear(x, rate) }

// Press tells it which of the rack's keys are down (harmony.Listener).
func (d *Drawing) Press(held, struck []int) { d.Listener.Press(held, struck) }

// Reach is how far the figure goes from its middle.
func (d *Drawing) Reach() float64 { return Extent }

// Advance moves the notes' light on dt seconds.
func (d *Drawing) Advance(dt float64) {
	d.remake()
	if dt <= 0 {
		return
	}
	d.Listener.Advance(min(dt, 0.25))
	d.heard = 0
	for _, l := range d.Listener.Level {
		d.heard = max(d.heard, l)
	}
}

// The light: a line's at rest, under a note, and what a note adds.
const (
	restLight = 1.1
	underNote = 0.3
	noteLight = 1.8
	hueFrom   = 0.04
	hueWide   = 0.86
)

// Beam puts the figure now in path.
func (d *Drawing) Beam(path *beampath.Path) {
	d.remake()
	path.Reset()
	rest := restLight / (1 + float64(len(d.ends))/10000)
	rest += (underNote*rest - rest) * d.heard
	for i, e := range d.ends {
		hue, light := hueFrom+hueWide*e.along, rest+noteLight*d.Listener.Level[e.note]
		if e.lift || i == 0 {
			path.Begin(e.at, hue, light)
			continue
		}
		path.To(e.at, hue, light)
	}
}

// Cycle is the sound: the way of the beam, across on X and up on Y.
func (d *Drawing) Cycle() beampath.Cycle {
	d.remake()
	return d.cycle
}

func (d *Drawing) add(at complex128, lift bool, note int, along float64) {
	d.ends = append(d.ends, end{beampath.Point{real(at), imag(at)}, lift, note, along})
}

// lined is d with only the places of line, joined, each twelfth a note's.
func (d *Drawing) lined(line []complex128) {
	d.ends = d.ends[:0]
	for i, at := range line {
		along := float64(i) / float64(max(len(line)-1, 1))
		d.add(at, false, min(int(along*harmony.Classes), harmony.Classes-1), along)
	}
}

// fit moves the figure to the middle and scales it to fill the picture.
func (d *Drawing) fit() {
	lo, hi := d.ends[0].at, d.ends[0].at
	for _, e := range d.ends {
		for a := range 2 {
			lo[a], hi[a] = min(lo[a], e.at[a]), max(hi[a], e.at[a])
		}
	}
	x, y, far := (lo[0]+hi[0])/2, (lo[1]+hi[1])/2, 1e-9
	for _, e := range d.ends {
		far = max(far, math.Hypot(e.at[0]-x, e.at[1]-y))
	}
	k := Extent * 0.9 / far
	for i := range d.ends {
		at := &d.ends[i].at
		at[0], at[1] = k*(at[0]-x), k*(at[1]-y)
	}
}

// The sound: how many places one round of it has at most, and how many times a
// second it goes round at SPD 0.
const (
	soundPlaces = 1024
	soundHz     = 55
)

// sound makes the cycle of the figure, there and back unless it closes.
func (d *Drawing) sound() {
	first, last := d.ends[0].at, d.ends[len(d.ends)-1].at
	closed := math.Hypot(first[0]-last[0], first[1]-last[1]) < 1e-6
	most := soundPlaces
	if !closed {
		most /= 2
	}
	var places []beampath.Point
	n := min(len(d.ends), most)
	for i := range n {
		places = append(places, d.ends[i*(len(d.ends)-1)/max(n-1, 1)].at)
	}
	if !closed {
		for i := n - 2; i > 0; i-- {
			places = append(places, places[i])
		}
	}
	d.cycle = beampath.Cycle{Places: places, Hz: soundHz}.Fitted()
}
