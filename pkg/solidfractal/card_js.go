//go:build js && wasm && !canvasonly

package solidfractal

import (
	"math"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/cardwork"
)

// Card finds the pixels of pictures on the graphics card, some in every frame.
type Card struct {
	*cardwork.Card
	at map[*Picture]int // how many runs of each it is at
}

// cardAhead is how many runs of a picture it may be given before the first is back.
const cardAhead = 2

// cardSketch is how much of a frame's share a picture has that is made while
// something moves, and the rack is drawn anew too.
const cardSketch = 0.5

// cardSideLeast is how many pixels across a picture is at the least.
const cardSideLeast = 96

// program is the one for a kind of solid, with several lines of sight a pixel or
// one, or nil while there is none.
func (d *Card) program(kind Kind, fine bool) *cardwork.Program {
	name := "solid " + strconv.Itoa(int(kind))
	if fine {
		name += " fine"
	}
	return d.Program(name, func() string { return cardProgram(kind, fine) })
}

// Side is how many pixels across a picture of s may have that is made within a
// frame's share.
func (d *Card) Side(s Shape) int {
	side := cardSideLeast
	if p := d.program(s.Kind, false); p != nil {
		side = max(int(math.Sqrt(cardSketch*float64(p.Points())))/16*16, side)
	}
	return side
}

// Sight is a Solid's: it takes back what the card has done, and gives it more of p.
func (d *Card) Sight(p *Picture) bool {
	if !d.Ready() || !d.Frame() {
		return false
	}
	if p.done || p.left == 0 || d.at[p] >= cardAhead {
		return true
	}
	program := d.program(p.law.Kind, p.fine)
	if program == nil {
		return false
	}
	if !d.Spare() {
		return true
	}
	want := max(program.Points()/p.Side, 1) * p.Side
	if !p.begun {
		want = p.left // a whole picture, however coarse, at once
	}
	d.give(program, p, p.Next(min(want, cardwork.Most)))
	return true
}

// give has the card find s of p.
func (d *Card) give(program *cardwork.Program, p *Picture, s Span) {
	l, v := &p.law, p.Of.View
	d.Use(program)
	set := func(name, kind string, x ...float64) { d.Set(program, name, kind, x...) }
	set("across", "uniform3fv", v.Across[:]...)
	set("up", "uniform3fv", v.Up[:]...)
	set("toward", "uniform3fv", v.Toward[:]...)
	set("eye", "uniform2fv", v.Eye, v.Half())
	set("ball", "uniform1fv", l.Ball)
	set("cut", "uniform1fv", l.Cut)
	d.GL.Call("uniform1i", d.At(program, "detail"), l.Detail)
	switch l.Kind {
	case Mandelbulb:
		set("k", "uniform4fv", math.Abs(l.Power), math.Copysign(1, l.Power), 0, 0)
	case Mandelbox:
		set("k", "uniform4fv", l.Scale, l.Inner*l.Inner, l.Fold, 0)
	default:
		set("k", "uniform4fv", l.C[:]...)
		set("slice", "uniform1fv", l.Slice)
	}
	if d.at == nil {
		d.at = map[*Picture]int{}
	}
	d.at[p]++
	back := func() {
		d.at[p]--
		if d.at[p] <= 0 {
			delete(d.at, p)
		}
	}
	d.Run(program, s.Side, s.From, s.Count, func(got []byte) {
		back()
		found := make([]Texel, s.Count)
		for i := range found {
			found[i] = Texel(got[4*i:])
		}
		p.Put(s, found)
	}, func() {
		back()
		p.Again(s)
	})
}
