package oscilloscope

import (
	"math"
	"slices"

	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/scope"
	"github.com/0magnet/chaosrack/pkg/videochain"
)

// Tube is the picture tube and what is set on it.
type Tube struct {
	Phosphor linedraw.Phosphor
	// Intensity is how bright the beam is, 1 as the signal has it.
	Intensity float64
	// Focus is where that knob stands, 0 to 1 (scope.Defocus).
	Focus float64
	// Graticule is how bright its lines are lit, 0 to 1.
	Graticule float64
	// Magnet is the one held to it.
	Magnet videochain.Bend
	// Apart is how far apart the lines of a picture are, in heights of the scene, and 0
	// for what is no picture. The spot is at least so tall that they fill most of it.
	Apart float64
}

// glassOver is how far past the graticule the phosphor goes.
const glassOver = 0.06

// farthest is how far off the beam is still told where to go.
const farthest = 100

// Beam is a signal as it lands on the tube.
type Beam struct {
	bend      videochain.BendPlaces
	landed    Signal
	magnet    videochain.Bend // that landed is by, and how bright
	intensity float64
}

// Keep is Land for the signal that landed last.
func (b *Beam) Keep(t *Tube, s Signal) Signal {
	if len(b.landed) == len(s) && b.magnet == t.Magnet && b.intensity == t.Intensity {
		return b.landed
	}
	return b.Land(t, s)
}

// Land has s land on t: thrown by the magnet, as bright as INTENSITY has it, and dark off
// the phosphor. What it returned before is overwritten.
func (b *Beam) Land(t *Tube, s Signal) Signal {
	b.bend.Take(t.Magnet)
	b.magnet, b.intensity = t.Magnet, t.Intensity
	b.landed = slices.Grow(b.landed[:0], len(s))[:len(s)]
	bright := float32(max(t.Intensity, 0))
	bent := t.Magnet.Up()
	const wide, high = float32(HalfWide + glassOver), float32(1 + glassOver)
	for i, p := range s {
		if !(math.Abs(float64(p.X)) < farthest && math.Abs(float64(p.Y)) < farthest) {
			b.landed[i] = Place{}
			continue
		}
		if bent {
			u, v := b.bend.Lands((p.X/float32(HalfWide)+1)/2, (1-p.Y)/2)
			p.X, p.Y = (2*u-1)*float32(HalfWide), 1-2*v
		}
		p.Light = min(p.Light*bright, 1)
		if !(p.X > -wide && p.X < wide && p.Y > -high && p.Y < high) {
			p.Light = 0
		}
		b.landed[i] = p
	}
	return b.landed
}

// spotWidest is how far the beam spreads fully out of focus, in heights of the scene.
const spotWidest = 0.006

// spread is how far the beam spreads round its line in a scene high pixels high, and how
// bright it still is.
func (t *Tube) spread(high int) (pixels, light float64) {
	pixels = scope.Defocus(t.Focus) * spotWidest * float64(high)
	return pixels, 1 / math.Sqrt(1+pixels)
}

// Spot is the beam as a line so many pixels wide, and how bright that is.
func (t *Tube) Spot(high int) (wide int, light float64) {
	pixels, light := t.spread(high)
	return max(1+int(math.Round(2*pixels)), int(math.Round(spotFills*t.Apart*float64(high)))), light
}

// spotFills is how much of the way from line to line of a picture the spot fills.
const spotFills = 0.75

// rows are the beam as thin lines one above the other, which fill the way between the
// lines of a picture and leave it as sharp across.
func (t *Tube) rows(high int) []linedraw.Pass {
	half := t.Apart * float64(high) / 2
	far := int(half)
	out := make([]linedraw.Pass, 0, 2*far+1)
	for y := far; y > 0; y-- {
		off := float64(y) / half
		alpha := float32(1 - 0.7*off*off)
		out = append(out, linedraw.Pass{Y: float32(y), Alpha: alpha}, linedraw.Pass{Y: -float32(y), Alpha: alpha})
	}
	return append(out, linedraw.Pass{Alpha: 1})
}

// ringsMost keeps a picture out of focus, of some 50,000 pieces of line, quick to draw.
const ringsMost = 3

// Passes are the beam as thin lines beside each other. In focus they are the XY Scope's.
func (t *Tube) Passes(high int) []linedraw.Pass {
	pixels, light := t.spread(high)
	if pixels < max(0.5, t.Apart*float64(high)/3) {
		if t.Apart > 0 {
			return t.rows(high)
		}
		return linedraw.HaloPasses
	}
	rings := min(int(math.Ceil(pixels)), ringsMost)
	out := make([]linedraw.Pass, 0, 8*rings+1)
	for ring := rings; ring > 0; ring-- {
		far := pixels * float64(ring) / float64(rings)
		for way := range 8 {
			up, right := math.Sincos(float64(way) * math.Pi / 4)
			out = append(out, linedraw.Pass{X: float32(far * right), Y: float32(far * up), Alpha: float32(light * (1 - far/(2*pixels)))})
		}
	}
	return append(out, linedraw.Pass{Alpha: float32(light)})
}

// graticuleLights are how bright the lines of each weight are beside the brightest.
var graticuleLights = map[scope.Weight]float32{scope.WeightDiv: 0.55, scope.WeightAxis: 1, scope.WeightTick: 0.55}

// graticuleBrightest is the brightest beside a full beam.
const graticuleBrightest = 0.4

// Lines are the graticule's, each a pair of places.
func (t *Tube) Lines() []Place {
	lit := float32(min(max(t.Graticule, 0), 1)) * graticuleBrightest
	if lit == 0 {
		return nil
	}
	out := make([]Place, 0, 2*len(scope.Graticule()))
	for _, l := range scope.Graticule() {
		light := lit * graticuleLights[l.W]
		out = append(out, Place{l.X0 / scope.HalfH, l.Y0 / scope.HalfH, light}, Place{l.X1 / scope.HalfH, l.Y1 / scope.HalfH, light})
	}
	return out
}
