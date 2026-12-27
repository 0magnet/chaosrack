// Package testpattern is a television studio's test patterns, made by
// calculation at any size, as a picture for the Video bay. Each shows something
// on a waveform monitor or a vectorscope (pkg/videoscope), or in the picture's
// effects, that a film does not.
//
// A frame is RGB with black at 0 and white at 255, so nothing in one is darker
// than black: a standard's blacker than black is black here.
package testpattern

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/videoin"
)

// Pattern is one of the patterns.
type Pattern int

// The patterns, in the order that a selector has them.
const (
	BarsSMPTE Pattern = iota
	BarsHD
	Bars75
	Bars100
	Ramp
	Steps
	Pluge
	Flat
	Hues
	Crosshatch
	Checker
	Multiburst
	ZonePlate
	Orbit
	Count
)

// description is a pattern's name, short enough for a display of the panel, and
// what it is for, in a few words for a line of the panel and in full.
type description struct{ name, brief, purpose string }

var descriptions = [Count]description{
	BarsSMPTE:  {"smpte", "every target of the vectorscope, and PLUGE", "SMPTE color bars at 75%, with the chroma set bars, -I, white, +Q and PLUGE below: every target of the vectorscope and both of its axes"},
	BarsHD:     {"hd bars", "high definition: bars, sides, ramp and PLUGE", "the wide color bars of high definition: 75% bars, 100% colors at the sides, a ramp, -I, +Q and PLUGE"},
	Bars75:     {"75 bars", "a staircase, and a dot in each target", "the EBU's color bars, white at 100% and the colors at 75%: a clean staircase, and one dot in each small target"},
	Bars100:    {"100 bars", "the farthest that colors go", "color bars all at 100%: the farthest that a picture's colors go"},
	Ramp:       {"ramp", "black to white: what bends the tones", "black to white in a straight slope: a bent diagonal shows what an effect does to the tones"},
	Steps:      {"steps", "eleven grays, 10% apart", "eleven grays, 10% apart: each a level on the waveform's lines"},
	Pluge:      {"pluge", "sets a screen's brightness and contrast", "stripes just above black, and four grays: sets a screen's brightness and contrast"},
	Flat:       {"flat", "an even gray: one line and one dot", "an even gray at 50%: one line and one dot, and whatever an effect adds to them"},
	Hues:       {"hues", "every hue, from white to black", "every hue, from white through its full color to black: fills the vectorscope, and in 3-D is the whole surface of the color solid"},
	Crosshatch: {"hatch", "shows what bends, turns or folds", "white lines in squares on black: shows what bends, turns or folds a picture"},
	Checker:    {"checker", "hard edges and even areas together", "black and white squares: hard edges and even areas together"},
	Multiburst: {"burst", "ever finer stripes: shows lost detail", "stripes ever finer, to one pixel each: a scan or a scaler that loses detail narrows a band on the waveform"},
	ZonePlate:  {"zone", "ever finer rings: shows detail folded back", "rings ever finer toward the edges: where detail folds back, rings show that are not there"},
	Orbit:      {"orbit", "a disk going round, for trails and feedback", "a disk going round on black, its hue turning: leaves tails in the trails and the feedback, and draws a ring on the vectorscope"},
}

func (p Pattern) known() bool { return p >= 0 && p < Count }

// Name is what a display calls p.
func (p Pattern) Name() string {
	if !p.known() {
		return ""
	}
	return descriptions[p].name
}

// Brief says what p is for in a few words.
func (p Pattern) Brief() string {
	if !p.known() {
		return ""
	}
	return descriptions[p].brief
}

// Purpose says what p is for.
func (p Pattern) Purpose() string {
	if !p.known() {
		return ""
	}
	return descriptions[p].purpose
}

// Moves reports whether p is another picture at another time.
func (p Pattern) Moves() bool { return p == Orbit }

type rgb [3]float64

// painter is the color of each pixel of one pattern at one size, 0 to 1.
type painter func(x, y int) rgb

// Draw is p at seconds, w by h, in dst if that is the size, else in a new frame.
// A pattern that does not move need only be drawn once.
func Draw(p Pattern, seconds float64, w, h int, dst *videoin.Frame) *videoin.Frame {
	w, h = max(w, 0), max(h, 0)
	if dst == nil || dst.W != w || dst.H != h || len(dst.Pix) != 4*w*h {
		dst = &videoin.Frame{W: w, H: h, Pix: make([]byte, 4*w*h)}
	}
	dst.Seq++
	dst.Still, dst.Holes = !p.Moves(), false
	if p == Orbit {
		orbit(seconds, dst)
		return dst
	}
	at := painterOf(p, w, h)
	for y := range h {
		row := dst.Pix[4*w*y : 4*w*(y+1)]
		for x := range w {
			c := at(x, y)
			for i, v := range c {
				row[4*x+i] = level(v)
			}
			row[4*x+3] = 255
		}
	}
	return dst
}

func level(v float64) byte { return byte(math.Round(min(max(v, 0), 1) * 255)) }

func gray(v float64) rgb { return rgb{v, v, v} }

func painterOf(p Pattern, w, h int) painter {
	fw, fh := float64(w), float64(h)
	switch p {
	case BarsSMPTE:
		return bands(h, barsSMPTE(w))
	case BarsHD:
		return bands(h, barsHD(w))
	case Bars75:
		return bands(h, []band{{high: 1, at: strips(w, evenBars(1, 0.75))}})
	case Bars100:
		return bands(h, []band{{high: 1, at: strips(w, evenBars(1, 1))}})
	case Ramp:
		return func(x, _ int) rgb { return gray(float64(x) / max(fw-1, 1)) }
	case Steps:
		return func(x, _ int) rgb { return gray(float64(x*11/w) / 10) }
	case Pluge:
		return pluge(w, h)
	case Flat:
		return func(int, int) rgb { return gray(0.5) }
	case Hues:
		return func(x, y int) rgb {
			c := hue(float64(x) / fw)
			down := 2 * float64(y) / max(fh-1, 1)
			for i := range c {
				if down < 1 {
					c[i] = 1 - down*(1-c[i])
				} else {
					c[i] *= 2 - down
				}
			}
			return c
		}
	case Crosshatch, Checker:
		return squares(p, w, h)
	case Multiburst:
		return multiburst(w)
	case ZonePlate:
		// The rings are as fine as pixels can show them, two to a ring, at the
		// middle of the longer sides' distance.
		k := math.Pi / max(fw, fh)
		return func(x, y int) rgb {
			dx, dy := float64(x)-(fw-1)/2, float64(y)-(fh-1)/2
			return gray(0.5 + 0.5*math.Cos(k*(dx*dx+dy*dy)))
		}
	default:
		return func(int, int) rgb { return rgb{} }
	}
}

// hue is the full color of a hue, 0 to 1 for red round to red.
func hue(turn float64) rgb {
	part := func(at float64) float64 {
		return min(max(math.Abs(math.Mod(at+6*turn, 6)-3)-1, 0), 1)
	}
	return rgb{part(0), part(4), part(2)}
}

// squares are of a sixteenth of the longer side, and lie the same from the middle
// to each side.
func squares(p Pattern, w, h int) painter {
	size := max((max(w, h)+8)/16, 2)
	line := max(size/20, 1)
	if p == Checker {
		return func(x, y int) rgb {
			i, j := floorDiv(2*x-w, 2*size), floorDiv(2*y-h, 2*size)
			return gray(float64((i + j) & 1))
		}
	}
	on := func(x, wide int) bool {
		d := x - wide/2 + line/2
		return d-size*floorDiv(d, size) < line
	}
	return func(x, y int) rgb {
		if on(x, w) || on(y, h) {
			return gray(1)
		}
		return rgb{}
	}
}

func floorDiv(a, b int) int {
	if a < 0 {
		return -((b - 1 - a) / b)
	}
	return a / b
}

// burstPeriods are how many pixels a stripe and the gap beside it take, a burst
// each.
var burstPeriods = [...]float64{16, 8, 6, 4, 3, 2}

// multiburst is a block of white and one of black, for what the bursts should
// reach, and the bursts from 10% to 90%.
func multiburst(w int) painter {
	parts := len(burstPeriods) + 1
	return func(x, _ int) rgb {
		part := x * parts / w
		if part == 0 {
			return gray(float64(1 - 2*x*parts/w))
		}
		from := (part*w + parts - 1) / parts
		return gray(0.5 + 0.4*math.Cos(2*math.Pi*float64(x-from)/burstPeriods[part-1]))
	}
}

// pluge has the levels of ITU-R BT.814-3 Annex 1, Table 1, for operational
// monitoring. Its stripe at -1.8% is black here. The places are our own.
func pluge(w, h int) painter {
	const stripe, over = 1. / 24, 0.018
	stripes := strips(w, []strip{{4 * stripe, rgb{}}, {stripe, rgb{}}, {stripe, rgb{}}, {stripe, rgb{}}, {stripe, rgb{}}, {stripe, gray(over)}, {15 * stripe, rgb{}}})
	bar := bands(h, []band{
		{1. / 6, solid(0)}, {1. / 6, solid(1)}, {1. / 6, solid(0.63)}, {1. / 6, solid(0.352)}, {1. / 6, solid(0.151)}, {1. / 6, solid(0)},
	})
	return func(x, y int) rgb {
		switch {
		case y < h/6 || y >= h-h/6:
			return rgb{}
		case x >= w*7/12 && x < w*10/12:
			return bar(x, y)
		}
		return stripes(x, y)
	}
}

func solid(v float64) painter { return func(int, int) rgb { return gray(v) } }

// orbitSeconds is how long orbit's disk takes to go round.
const orbitSeconds = 6

// orbit's disk is a seventh of the height wide, and has every hue in 10 seconds.
func orbit(seconds float64, f *videoin.Frame) {
	for i := range f.Pix {
		f.Pix[i] = 0
	}
	for i := 3; i < len(f.Pix); i += 4 {
		f.Pix[i] = 255
	}
	w, h := float64(f.W), float64(f.H)
	sin, cos := math.Sincos(2 * math.Pi * math.Mod(seconds, orbitSeconds) / orbitSeconds)
	cx, cy, rad := w/2+0.3*min(w, h)*cos, h/2+0.3*min(w, h)*sin, max(min(w, h)/14, 1)
	c := hue(math.Mod(math.Mod(seconds, 10)/10+1, 1))
	for y := max(int(cy-rad), 0); y <= min(int(cy+rad), f.H-1); y++ {
		for x := max(int(cx-rad), 0); x <= min(int(cx+rad), f.W-1); x++ {
			// One pixel of soft edge, so that it glides.
			much := min(rad-math.Hypot(float64(x)+0.5-cx, float64(y)+0.5-cy)+0.5, 1)
			if much <= 0 {
				continue
			}
			o := 4 * (y*f.W + x)
			for i, v := range c {
				f.Pix[o+i] = level(v * much)
			}
		}
	}
}
