package fractalfigure

import (
	"cmp"
	"math"
	"math/cmplx"
	"slices"

	"github.com/0magnet/chaosrack/pkg/harmony"
)

// PackingKinds are the packings, in the order of the TYPE knob, and PackingRing
// what the dial says.
var (
	PackingKinds = []string{"Apollonian gasket", "Pappus chain"}
	PackingRing  = []string{"gask", "chain"}
)

// The ends of the COUNT knob.
const (
	CirclesMin = 4
	CirclesMax = 400
)

// Packing is circles in a circle, each touching those round it, at a panel's
// knobs.
type Packing struct {
	Drawing
	Kind, Count int
	Size        float64 // the first circle's radius against the outer one's

	made packingMade
}

type packingMade struct {
	kind, count int
	size        float64
}

// NewPacking is a Packing that has heard nothing.
func NewPacking() *Packing {
	p := &Packing{Drawing: newDrawing(), Count: 200, Size: 0.5}
	p.remake = p.draw
	return p
}

// circle has its curvature, one over its radius and below 0 for one the others
// are in, and its middle times that.
type circle struct {
	curve float64
	place complex128
}

func (c circle) middle() complex128 { return c.place / complex(c.curve, 0) }
func (c circle) radius() float64    { return math.Abs(1 / c.curve) }

// other is the second circle to touch all three, was being the first: both
// solve Descartes's rule, and so their sum is twice that of the three.
func other(was, a, b, c circle) circle {
	return circle{2*(a.curve+b.curve+c.curve) - was.curve, 2*(a.place+b.place+c.place) - was.place}
}

func (p *Packing) draw() {
	now := packingMade{min(max(p.Kind, 0), len(PackingKinds)-1), min(max(p.Count, CirclesMin), CirclesMax), min(max(p.Size, 0.1), 0.9)}
	if now == p.made && p.ends != nil {
		return
	}
	p.made = now
	p.ends = p.ends[:0]
	for _, c := range circles(now.kind, now.count, now.size) {
		p.ring(c)
	}
	p.sound()
}

// pitchNote is the note a circle is: an octave up for each half its size, and
// C for the outer one.
func pitchNote(radius float64) int {
	return int(math.Round(-math.Log2(radius)*harmony.Classes)) % harmony.Classes
}

// ring draws a circle, with fewer sides the smaller it is.
func (p *Packing) ring(c circle) {
	r := c.radius()
	sides := int(min(max(240*math.Sqrt(r), 10), 180))
	along := min(-math.Log2(r)/6, 1)
	for i := range sides + 1 {
		at := c.middle() + cmplx.Rect(r, 2*math.Pi*float64(i%sides)/float64(sides))
		p.add(at*Extent*0.9, i == 0, pitchNote(r), along)
	}
}

// circles are count circles in one of radius 1, the largest first.
func circles(kind, count int, size float64) []circle {
	outer := circle{-1, 0}
	left := circle{1 / size, complex((size-1)/size, 0)}
	right := circle{1 / (1 - size), complex(size/(1-size), 0)}
	// Two touch these three, whose middles are in a line: by Descartes's rule
	// for places they are each other's mirror image.
	places := outer.place + left.place + right.place
	aside := 2 * cmplx.Sqrt(outer.place*left.place+left.place*right.place+right.place*outer.place)
	top := circle{outer.curve + left.curve + right.curve, places + aside}
	bottom := circle{top.curve, places - aside}
	out := []circle{outer, left, right, top, bottom}
	if kind == 1 {
		for _, now := range []circle{top, bottom} {
			was := right
			for range count / 2 {
				was, now = now, other(was, outer, left, now)
				out = append(out, now)
			}
		}
		return circlesLargest(out, count)
	}
	// How many are larger than r goes as r to the power of -1.3057, the gasket's dimension.
	least := 0.35 * math.Pow(float64(count), -1/1.3057)
	var fill func(a, b, c, in circle)
	fill = func(a, b, c, in circle) {
		next := other(in, a, b, c)
		if next.radius() < least {
			return
		}
		out = append(out, next)
		fill(a, b, next, c)
		fill(a, c, next, b)
		fill(b, c, next, a)
	}
	for _, t := range []circle{top, bottom} {
		fill(outer, left, t, right)
		fill(outer, right, t, left)
		fill(left, right, t, outer)
	}
	return circlesLargest(out, count)
}

func circlesLargest(c []circle, count int) []circle {
	slices.SortStableFunc(c, func(a, b circle) int { return cmp.Compare(math.Abs(a.curve), math.Abs(b.curve)) })
	return c[:min(count, len(c))]
}
