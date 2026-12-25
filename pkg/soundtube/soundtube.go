// Package soundtube draws the path a sound makes against its own past, the
// Takens and the Quad embeddings' (pkg/quad), as a coil that one beam winds
// round it (coil.go), or as a solid tube: wide where and
// when the sound is loud, thin as it dies away.
package soundtube

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/quad"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

const (
	points     = 720  // along the path, as a solid
	pointsBeam = 2880 // and for the beam
	sides      = 12   // round it
	perTurn    = 1    // curve steps to a sample

	quietDB = -54.0 // the loudness a tube is thinnest at
	loudDB  = -14.0 // and thickest
	thinned = 0.12  // of the thickness, at the quiet end
	riseTau = 0.02  // seconds the thickness takes to grow
	fallTau = 0.15  // and to shrink
	tip     = 0.02  // of the path that each end is rounded over
	gone    = 0.1   // of a full figure, the size under which it thins to nothing
)

// Tube is the figure and what it remembers.
type Tube struct {
	Path  *quad.Embedding
	Thick float64 // the radius at the loudest, for a figure of quad.Size
	Loud  float64 // how much of the thickness is the loudness's, 0 to 1

	Beamed bool // whether Beam is what draws it, which takes a finer path

	drawn    int // points of path
	ribs     []rib
	loudness float64 // 0 to 1
	power    float64 // of the samples since the last frame
	heard    int
	path     []float32
	verts    []float32
	faces    []uint16
}

// New is a Tube that has heard nothing.
func New() *Tube {
	t := &Tube{Path: quad.New(), Thick: 0.9, Loud: 0.8, path: make([]float32, 4*pointsBeam)}
	t.Path.Turns, t.Path.Smooth = 4, perTurn
	return t
}

// Hear takes the next samples of the four signals, as pkg/quad does.
func (t *Tube) Hear(signals [quad.Channels][]float32, rate int) {
	t.Path.SampleRate = rate
	t.Path.Push(signals)
	most, long := 0.0, 0
	for _, x := range signals {
		sum := 0.0
		for _, v := range x {
			if v == v {
				sum += float64(v) * float64(v)
			}
		}
		most, long = max(most, sum), max(long, len(x))
	}
	t.power += most
	t.heard += long
}

func (t *Tube) thick() float64 { return min(max(t.Thick, 0.01), 3) }

// Reach is how far the tube goes from its middle.
func (t *Tube) Reach() float64 { return quad.Reach(t.Path.View) + t.thick() }

// Next is the tube dt seconds after the last.
func (t *Tube) Next(dt float64) *rasterview.Surface {
	t.Advance(dt)
	t.sweep(min(t.drawn, points))
	return &rasterview.Surface{Verts: t.verts, Faces: t.faces}
}

// measure follows how loud the sound is.
func (t *Tube) measure(dt float64) {
	to := 0.0
	if t.heard > 0 {
		db := 10 * math.Log10(t.power/float64(t.heard)+1e-12)
		to = min(max((db-quietDB)/(loudDB-quietDB), 0), 1)
	}
	t.power, t.heard = 0, 0
	tau := fallTau
	if to > t.loudness {
		tau = riseTau
	}
	t.loudness += (to - t.loudness) * (1 - math.Exp(-dt/tau))
}

type vec [3]float64

func (a vec) dot(b vec) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

func (a vec) plus(b vec, by float64) vec {
	return vec{a[0] + by*b[0], a[1] + by*b[1], a[2] + by*b[2]}
}

func (a vec) cross(b vec) vec {
	return vec{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

// unit is a at length 1, or false when it has none to speak of.
func (a vec) unit() (vec, bool) {
	long := math.Sqrt(a.dot(a))
	if !(long > 1e-9) {
		return vec{}, false
	}
	return vec{a[0] / long, a[1] / long, a[2] / long}, true
}

// lamp is where the light is, up and to the left in front.
var lamp = vec{-0.43, 0.58, 0.69}

// tintWay is the way the colors go through the figure. No sound's ring lies
// square to it: its first two axes are a quarter turn of a tone apart.
var tintWay, _ = vec{1, 0.6, 0.35}.unit()

// tint is where along the gradient the place p is, 0 to 1. The colors belong
// to the place and not to the path, so that turns that run into one another,
// at whatever point of the sound, meet in one color.
func tint(p vec) float64 {
	return 0.5 + 0.5*math.Sin(math.Pi/2*min(max(p.dot(tintWay)/quad.Size, -1), 1))
}

// rib is the tube across at one point of its path.
type rib struct {
	at, side, up vec
	thick        float64
}

// ribbed is the path's first n points as the middle of a tube.
func (t *Tube) ribbed(n int) []rib {
	t.ribs = t.ribs[:0]
	if n < 2 {
		return nil
	}
	// A strike goes past a full figure's reach for a moment.
	most := quad.Reach(t.Path.View)
	at := func(i int) vec {
		q := t.path[4*min(max(i, 0), n-1):]
		p := vec{float64(q[0]), float64(q[1]), float64(q[2])}
		if long := math.Sqrt(p.dot(p)); long > most {
			return vec{}.plus(p, most/long)
		}
		return p
	}
	// How the thickness goes with the loudness now, and along the path with
	// how far out it is, which is the sound's strength there.
	loud := min(max(t.Loud, 0), 1)
	now := 1 - loud + loud*(thinned+(1-thinned)*t.loudness)
	// It goes with its path, which in silence is all in the middle.
	far := 0.0
	for i := range n {
		p := at(i)
		far = max(far, p.dot(p))
	}
	now *= min(math.Sqrt(far)/(gone*quad.Size), 1)
	along, side := vec{0, 0, 1}, vec{1, 0, 0}
	for i := range n {
		p := at(i)
		if to, ok := at(i+1).plus(at(i-1), -1).unit(); ok {
			along = to
		}
		// The frame carried along without twisting.
		if to, ok := side.plus(along, -side.dot(along)).unit(); ok {
			side = to
		} else {
			side, _ = along.cross(vec{along[1], along[2], along[0] + 1}).unit()
		}
		out := min(math.Sqrt(p.dot(p))/quad.Size, 1)
		t.ribs = append(t.ribs, rib{at: p, side: side, up: along.cross(side), thick: t.thick() * now * (1 - loud*0.6*(1-out))})
	}
	return t.ribs
}

// sweep makes the tube of the path's first n points. Its texture runs across
// the figure (tint), and up with the light.
func (t *Tube) sweep(n int) {
	t.verts, t.faces = t.verts[:0], t.faces[:0]
	for i, b := range t.ribbed(n) {
		u := float64(i) / float64(n-1)
		end := min(min(u, 1-u)/tip, 1)
		r := b.thick * math.Sqrt(end*(2-end)) * (0.88 + 0.12*u) // the newest turn over the ones under it
		for k := range sides + 1 {
			s, c := math.Sincos(2 * math.Pi * float64(k) / sides)
			out := vec{}.plus(b.side, c).plus(b.up, s)
			q := b.at.plus(out, r)
			lit := 0.3 + 0.7*math.Pow(0.5+0.5*out.dot(lamp), 1.3)
			t.verts = append(t.verts, float32(q[0]), float32(q[1]), float32(q[2]), float32(tint(q)), float32(lit))
			if i > 0 && k > 0 {
				b := uint16(len(t.verts)/5 - 1) //nolint:gosec // points*(sides+1) fits
				a := b - (sides + 1)
				t.faces = append(t.faces, a-1, a, b-1, a, b, b-1)
			}
		}
	}
}
