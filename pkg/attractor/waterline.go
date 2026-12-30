package attractor

import (
	"image"

	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/ripple"
)

// WaterReflectance is how much of the model's light the surface sends back.
//
// Water looked at straight down reflects about 2% (Fresnel, n = 1.33), and 2%
// of a trace is a few levels of gray that nobody would see. This is that
// reflection made visible, not that reflection's strength: about seven times
// it, so the glow over the water reads while the model above it still
// plainly outshines its image.
const WaterReflectance = 0.15

// WaterMirrorScale is how much smaller the mirror image is drawn than what it
// mirrors. The surface is distance from the eye; what stands out of it reaches
// toward the eye by up to over, and its image lies as far behind the surface as
// it stands in front. Taking the half of the model above the water at its middle
// height h, the image is at D+h where the thing is at D-h, and perspective draws
// it smaller by (D-h)/(D+h).
func WaterMirrorScale(distance, over float32) float32 {
	h := over / 2
	if distance <= 0 || h <= 0 || h >= distance {
		return 1
	}
	return (distance - h) / (distance + h)
}

// WaterlineDepth is how far either side of the surface a POINT counts as at
// it, as a fraction of the model's extent. A line or a face crosses the
// surface somewhere exact; a map's dots never land on it, and are in the
// water's skin when they are this close.
const WaterlineDepth = 0.03

// waterlinePush is how hard the model moves the water where it crosses into
// or out of a cell: far under a dragged finger's wake, since a waterline is
// many cells long where a finger is one, and a moving attractor's changes
// every frame. At 0.15 a Lorenz figure half in the water churned all of it
// into marbling.
const waterlinePush = 0.04

// waterlineMaxDrops bounds the cells pushed a frame. A splash of thousands
// of cells is no more legible than one of a few hundred spread across it,
// and each push touches a dozen cells of the field.
const waterlineMaxDrops = 400

// WaterFoamMax is the most bubbles on the surface at once. A surface carrying
// this many is a sheet; more would not read as more foam.
const WaterFoamMax = 1500

// waterFoamRate is the chance a cell the waterline moves through brings up a
// bubble, with the knob at 100.
const waterFoamRate = 0.1

// Waterline is the tank's cells the model crosses the surface in, this frame
// and the last.
type Waterline struct {
	w, h     int
	lit, was []bool
	// lined says this frame traced one. A frame that did not (the model all
	// on one side of the surface) empties was, so the model next crossing
	// comes into the water with a splash rather than being compared with
	// where it crossed some time ago.
	lined   bool
	in, out []int
}

// Begin starts a frame's waterline on a tank w by h cells.
func (l *Waterline) Begin(w, h int) {
	if l.w != w || l.h != h {
		*l = Waterline{w: w, h: h, lit: make([]bool, w*h), was: make([]bool, w*h)}
	}
	clear(l.lit)
	l.lined = true
}

// Mark has the model cross the surface at x, y, 0 to 1 over the tank from its
// first row.
func (l *Waterline) Mark(x, y float32) {
	if x >= 0 && y >= 0 && x < 1 && y < 1 {
		l.lit[int(y*float32(l.h))*l.w+int(x*float32(l.w))] = true
	}
}

// Churn moves the water of s where the waterline moved, and brings bubbles up on fm
// there, foam per cent of them. radius is a push's, in cells.
func (l *Waterline) Churn(s ripple.Surface, fm *ripple.Foam, foam, radius float32) {
	l.in, l.out = l.in[:0], l.out[:0]
	for i, lit := range l.lit {
		switch {
		case lit && !l.was[i]:
			l.in = append(l.in, i)
		case !lit && l.was[i]:
			l.out = append(l.out, i)
		}
	}
	l.lit, l.was = l.was, l.lit
	// Bubbles come up where the model churns air into the water. A model
	// standing still brings up none, as it makes no waves.
	if p := foam / 100 * waterFoamRate; p > 0 {
		for _, cells := range [2][]int{l.in, l.out} {
			for _, i := range cells {
				if fm.Chance(p) {
					fm.Spawn(float32(i%l.w)+0.5, float32(i/l.w)+0.5)
				}
			}
		}
	}
	l.push(s, l.in, radius, -waterlinePush)
	l.push(s, l.out, radius, waterlinePush)
}

// push moves the water at the cells given. Each is a small smooth bump rather than one
// cell, for the reason ripple.Drop gives: a single cell holds the wavelengths the grid
// cannot carry, and they shimmer in place.
func (l *Waterline) push(s ripple.Surface, cells []int, radius, amp float32) {
	stride := max((len(cells)+waterlineMaxDrops-1)/waterlineMaxDrops, 1)
	for k := 0; k < len(cells); k += stride {
		i := cells[k]
		s.Drop(float32(i%l.w), float32(i/l.w), radius, amp)
	}
}

// FrameEnd forgets the waterline after a frame that had none.
func (l *Waterline) FrameEnd() {
	if !l.lined {
		clear(l.was)
	}
	l.lined = false
}

// FoamBubbles are fm's bubbles on a tank w by h cells, for linedraw.Foam to draw.
func FoamBubbles(dst []linedraw.FoamBubble, fm *ripple.Foam, w, h int) []linedraw.FoamBubble {
	for _, b := range fm.Bubbles {
		dst = append(dst, linedraw.FoamBubble{
			X: b.X / float32(w), Y: b.Y / float32(h), Radius: b.R / float32(h), Risen: b.Risen(),
		})
	}
	return dst
}

// FigureCrossings hands mark each place, 0 to 1 over the frame from its top left, where
// f drawn as o says crosses the plane z of rasterview.Cut. reach is the model's extent.
func FigureCrossings(f Figure, o DrawOptions, z, reach float64, mark func(x, y float32)) {
	n := len(f.Points)
	if n == 0 {
		return
	}
	o = o.withDefaults()
	v, view := o.place(f.Points)
	idx := f.Edges
	switch f.Kind {
	case FigurePoints:
		idx, view.Points = nil, [2]int{0, n}
	case FigurePath:
		idx = SpanIndices(n, 0, n)
	}
	view.Crossings(image.Pt(o.Width, o.Height), v, idx, z, reach*WaterlineDepth, mark)
}
