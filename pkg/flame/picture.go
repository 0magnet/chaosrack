package flame

import (
	"image"
	"math"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

// HalfWide and HalfHigh are how far the picture goes from its middle. A form is
// made to stand within 1 of it, with its thin outer reaches past that.
const (
	HalfWide = 1.8
	HalfHigh = 1.2
)

// The picture in cells, whole and for one of several, and how much is played.
const (
	pictureWide, pictureHigh = 960, 640
	// playedFirst is how many steps a new picture is first shown after: few enough to
	// follow a knob, and shown in the wider cells.
	playedFirst = 120_000
	// playedWhole is where the picture is shown whole, and playedEnough where it is
	// done, in steps a cell.
	playedWhole  = 2.5
	playedEnough = 60
	// playedMore is how many times as many steps a picture has been given when it is
	// painted again. A smaller share would not be seen.
	playedMore = 1.2
	// playedAtOnce and rowsAtOnce are what is done between two looks at the clock.
	playedAtOnce = 8192
	rowsAtOnce   = 16
)

// Picture is one flame being made into a picture, a part at a time.
type Picture struct {
	shape  Shape
	light  Light
	game   game
	walker walker
	counts histogram

	painter painter
	row     int // the next to be painted, or -1 between two paintings
	at      float64
	back    *image.RGBA
	front   *image.RGBA
	change  int
}

// NewPicture is a picture of so many cells, 0 for the size of one on its own.
func NewPicture(wide, high int) *Picture {
	if wide <= 0 || high <= 0 {
		wide, high = pictureWide, pictureHigh
	}
	p := &Picture{row: -1}
	p.counts.half = [2]float64{HalfWide, HalfHigh}
	p.counts.fine.sized(wide&^3, high&^3)
	return p
}

// Set has the picture be of s in light, and begins it anew where that is another
// than it was. The numbers begin again too, so the picture moves as its knobs do.
func (p *Picture) Set(s Shape, light *Light) {
	if p.game.steps != nil && s == p.shape && *light == p.light {
		return
	}
	p.shape, p.light, p.game = s, *light, gameOf(s)
	p.walker, p.row, p.at = newWalker(), -1, 0
	p.counts.fine.sized(p.counts.fine.w, p.counts.fine.h)
	p.counts.hits = 0
}

// enough is how many steps the picture is done after.
func (p *Picture) enough() float64 {
	return playedEnough * float64(p.counts.fine.w*p.counts.fine.h)
}

// Done reports whether there is nothing more to be made of it.
func (p *Picture) Done() bool { return p.row < 0 && p.at >= p.enough() }

// Work does the next small part of it, some steps or some rows, and reports whether
// that finished a painting.
func (p *Picture) Work() (painted bool) {
	if p.row >= 0 {
		high := p.back.Rect.Dy()
		to := min(p.row+rowsAtOnce, high)
		p.painter.rows(p.back, p.row, to)
		if p.row = to; to < high {
			return false
		}
		p.front, p.back = p.back, p.front
		p.row = -1
		p.change++
		return true
	}
	if p.Done() {
		return false
	}
	if next := min(max(p.at*playedMore, playedFirst), p.enough()); p.counts.hits < next {
		p.counts.play(&p.walker, &p.game, &p.light.Palette, playedAtOnce)
		return false
	}
	p.at = p.counts.hits
	whole := p.counts.hits >= playedWhole*float64(p.counts.fine.w*p.counts.fine.h)
	w, h := p.painter.begin(&p.counts, &p.light, whole)
	if p.back == nil || p.back.Rect.Dx() != w || p.back.Rect.Dy() != h {
		p.back = image.NewRGBA(image.Rect(0, 0, w, h))
	}
	p.row = 0
	return false
}

// Play has the picture taken so many steps on, and painted if there is none of it.
func (p *Picture) Play(steps int) {
	to := min(p.counts.hits+float64(steps), p.enough())
	for !p.Done() && (p.counts.hits < to || p.at == 0 || p.row >= 0) {
		p.Work()
	}
}

// Image is the picture as last painted, nil before the first, and another number
// whenever it is another. The painting after the next is on this image again.
func (p *Picture) Image() (pic *image.RGBA, change int) { return p.front, p.change }

const (
	// cyclePlaces is how many of the point's places a round of its waveform goes
	// through. More are a hiss with no pitch, and half of what these make is within the
	// harmonics an outline is let have.
	cyclePlaces = 64
	// cycleHz is how often a second it goes round at Model Out's SPD 0, as every map's
	// drawn points do.
	cycleHz = 440
)

// CycleOf is s as a signal: the first places the point comes to, in their order,
// about their middle and as large as goes. The numbers are always the same, so it is
// a steady tone that is bent as the knobs are.
func CycleOf(s Shape) beampath.Cycle {
	g, w := gameOf(s), newWalker()
	c := beampath.Cycle{Hz: cycleHz}
	var mid beampath.Point
	for len(c.Places) < cyclePlaces {
		w.next(&g)
		if w.dropped > 0 {
			w.dropped--
			continue
		}
		// One that is thrown far out would leave the rest too small to hear.
		x := min(max((w.x-g.x)*g.scale/HalfWide, -1), 1)
		y := min(max((w.y-g.y)*g.scale/HalfWide, -1), 1)
		c.Places = append(c.Places, beampath.Point{x, y})
		mid[0] += x / cyclePlaces
		mid[1] += y / cyclePlaces
	}
	reach := 1e-3 // so that a flame drawn together to a dot is silent
	for i := range c.Places {
		p := &c.Places[i]
		p[0], p[1] = p[0]-mid[0], p[1]-mid[1]
		reach = max(reach, math.Abs(p[0]), math.Abs(p[1]))
	}
	for i := range c.Places {
		c.Places[i][0] /= reach
		c.Places[i][1] /= reach
	}
	return c
}
