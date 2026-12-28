package vibration

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/acoustics"
	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/bodymode"
	"github.com/0magnet/chaosrack/pkg/geom"
	"github.com/0magnet/chaosrack/pkg/harmony"
	"github.com/0magnet/chaosrack/pkg/sheet"
)

// Extent is half the side of the picture.
const Extent = 3.0

// Show is what is drawn, the SHOW knob's values.
type Show int

// What is drawn.
const (
	ShowNet  Show = iota // the body bent, as a net of lines on it
	ShowSand             // the lines that stay still, where sand gathers
	ShowBoth
)

// ShowNames name them.
var ShowNames = []string{"net", "sand", "both"}

// Shape is a body as it rings, at a panel's knobs.
type Shape struct {
	Listener *harmony.Listener
	Body     Body
	Mode     Mode
	// Twin is how much there is of the mode's twin, which has the same pitch: on
	// a square plate the one with its two numbers changed about, on the others
	// the one turned by half the way from a still line to the next. From -1 to 1.
	Twin float64
	// Phase is where in its swing it is, in degrees: farthest at 0, flat at 90.
	Phase float64
	// Depth is how far it bends, 1 the most.
	Depth float64
	Show  Show
	Lines int // of the net, each way
	// Follow has the loudest note choose the mode, and be how far it bends.
	Follow bool

	loud  float64
	told  Mode // the mode that the last note chose
	heard bool // whether one has
}

// NewShape is a Shape that has heard nothing.
func NewShape() *Shape {
	return &Shape{Listener: harmony.NewListener(), Mode: Mode{4, 2}, Twin: 1, Depth: 0.5, Lines: 24}
}

// Hear takes the next samples of the signal, rate a second.
func (s *Shape) Hear(x []float32, rate int) { s.Listener.Hear(x, rate) }

// Press tells it which of the rack's keys are down (harmony.Listener).
func (s *Shape) Press(held, struck []int) { s.Listener.Press(held, struck) }

// Reach is how far the figure goes from its middle.
func (s *Shape) Reach() float64 { return Extent }

// LowestKey is the MIDI key of every body's lowest mode while it follows the
// notes, the C three below the middle one: high enough for most to differ.
const LowestKey = 24

// noteOn is how much a note sounds before it chooses a mode.
const noteOn = 0.3

// Advance follows the notes for dt seconds.
func (s *Shape) Advance(dt float64) {
	if dt <= 0 {
		return
	}
	s.Listener.Advance(min(dt, 0.25))
	most := 0
	for k, l := range s.Listener.Keys {
		if l > s.Listener.Keys[most] {
			most = k
		}
	}
	s.loud = min(s.Listener.Keys[most], 1)
	if s.loud > noteOn {
		s.told, s.heard = s.body().ModeNear(float64(acoustics.NoteLow+most-LowestKey)), true
	}
}

func (s *Shape) body() Body { return min(max(s.Body, 0), NumBodies-1) }

// ModeNow is the mode it rings in.
func (s *Shape) ModeNow() Mode {
	if s.Follow && s.heard {
		return s.body().allowed(s.told)
	}
	return s.body().allowed(s.Mode)
}

// swing is how far it is bent now, of 1.
func (s *Shape) swing() float64 {
	bent := min(max(s.Depth, 0), 1) * math.Cos(s.Phase*math.Pi/180)
	if s.Follow {
		bent *= s.loud
	}
	return bent
}

const (
	plateSide  = Extent * 0.68 // half the square's side
	plateRound = Extent * 0.9
	ballRound  = Extent * 0.6
	bendMost   = Extent * 0.32 // how far a body bends at DEPTH 1
)

// face is the body, over u and v from 0 to 1: where it is at rest and which way
// it bends there, and the mode, -1 to 1, as a sum of waves.
type face struct {
	at     func(u, v float64) (rest, out beampath.Point)
	waves  []wave
	closed bool // u = 1 is where 0 is
}

// wave is a part of a mode: one function of u times one of v.
type wave struct{ along, across func(at float64) float64 }

// bend is how much of the mode there is at u and v.
func (f *face) bend(u, v float64) (w float64) {
	for _, part := range f.waves {
		w += part.along(u) * part.across(v)
	}
	return w
}

// sampled are the waves' two functions at so many even steps, and sum puts them
// together again.
func (f *face) sampled(steps int) (along, across [][]float64) {
	for _, part := range f.waves {
		a, b := make([]float64, steps+1), make([]float64, steps+1)
		for i := range a {
			a[i], b[i] = part.along(float64(i)/float64(steps)), part.across(float64(i)/float64(steps))
		}
		along, across = append(along, a), append(across, b)
	}
	return along, across
}

func (f *face) sum(along, across [][]float64, i, j int) (w float64) {
	for k := range f.waves {
		w += along[k][i] * across[k][j]
	}
	return w
}

func (s *Shape) face() face {
	m := s.ModeNow()
	twin := min(max(s.Twin, -1), 1)
	round := func(u float64) float64 { return around(m.Lines, u, twin) }
	switch s.body() {
	case RoundPlate:
		return face{
			at: func(u, v float64) (rest, out beampath.Point) {
				sin, cos := math.Sincos(2 * math.Pi * u)
				return beampath.Point{plateRound * v * cos, 0, plateRound * v * sin}, beampath.Point{0, 1, 0}
			},
			waves:  []wave{{round, func(v float64) float64 { return bodymode.PlateBentAt(bodymode.Mode(m), v) }}},
			closed: true,
		}
	case Ball:
		most := 0.0
		for i := range 201 {
			most = max(most, math.Abs(bodymode.Legendre(m.Lines, m.Circles, float64(i)/200)))
		}
		return face{
			at: func(u, v float64) (rest, out beampath.Point) {
				sin, cos := math.Sincos(2 * math.Pi * u)
				high, wide := math.Cos(math.Pi*v), math.Sin(math.Pi*v)
				out = beampath.Point{wide * cos, high, wide * sin}
				return beampath.Point{ballRound * out[0], ballRound * out[1], ballRound * out[2]}, out
			},
			waves: []wave{{round, func(v float64) float64 {
				return bodymode.Legendre(m.Lines, m.Circles, math.Cos(math.Pi*v)) / most
			}}},
			closed: true,
		}
	}
	cosine := func(half int, size float64) func(float64) float64 {
		return func(at float64) float64 { return size * math.Cos(float64(half)*math.Pi*at) }
	}
	whole := 1 / (1 + math.Abs(twin))
	return face{
		at: func(u, v float64) (rest, out beampath.Point) {
			return beampath.Point{plateSide * (2*u - 1), 0, plateSide * (2*v - 1)}, beampath.Point{0, 1, 0}
		},
		// The usual near enough form for a plate held at its middle, exact for the
		// air in a square room (P. Bourke, Chladni plate interference surfaces).
		waves: []wave{
			{cosine(m.Lines, whole), cosine(m.Circles, 1)},
			{cosine(m.Circles, whole*twin), cosine(m.Lines, 1)},
		},
	}
}

// around is how a mode of so many still lines goes round the middle, with so much
// of its twin.
func around(lines int, u, twin float64) float64 {
	sin, cos := math.Sincos(2 * math.Pi * u * float64(lines))
	if lines == 0 {
		return 1
	}
	return (cos + twin*sin) / math.Hypot(1, twin)
}

// The colors and the lights.
const (
	netLight  = 1.0
	sandLight = 1.7
	stillHue  = 0.5 // of what does not move, between the two sides
)

// Beam puts the body now in path.
func (s *Shape) Beam(path *beampath.Path) {
	path.Reset()
	f := s.face()
	bent := s.swing() * bendMost
	if s.Show != ShowSand {
		s.net(path, &f, bent)
	}
	if s.Show != ShowNet {
		f.still(path)
	}
}

// netSteps is how many pieces a line of the net is drawn in.
const netSteps = 72

func (s *Shape) net(path *beampath.Path, f *face, bent float64) {
	lines := min(max(s.Lines, 4), LinesNetMax)
	across := lines
	if f.closed {
		across = lines / 2
	}
	alongFine, acrossFine := f.sampled(netSteps)
	along, _ := f.sampled(lines)
	_, over := f.sampled(across)
	put := func(first bool, u, v, w float64) {
		rest, out := f.at(u, v)
		for k := range rest {
			rest[k] += bent * w * out[k]
		}
		hue := stillHue + 0.45*w
		if first {
			path.Begin(rest, hue, netLight)
			return
		}
		path.To(rest, hue, netLight)
	}
	for i := range lines + 1 {
		if f.closed && i == lines {
			break
		}
		for j := range netSteps + 1 {
			put(j == 0, float64(i)/float64(lines), float64(j)/netSteps, f.sum(along, acrossFine, i, j))
		}
	}
	for i := range across + 1 {
		if f.closed && i == 0 {
			continue // the middle of a plate, or a pole
		}
		for j := range netSteps + 1 {
			put(j == 0, float64(j)/netSteps, float64(i)/float64(across), f.sum(alongFine, over, j, i))
		}
	}
}

// LinesNetMax is the most of a Shape's Lines.
const LinesNetMax = 48

// skinSteps is how fine a skin is, each way: enough for the highest mode.
const skinSteps = 96

// Skin is the body as it is bent now with a picture on it, whole on a plate and
// once round on the ball.
func (s *Shape) Skin() (out geom.Skin) {
	f, bent := s.face(), s.swing()*bendMost
	along, across := f.sampled(skinSteps)
	body := sheet.Sheet{Along: skinSteps, Across: skinSteps}
	mesh := body.Mesh()
	points := make([]beampath.Point, len(mesh))
	for n, at := range mesh {
		rest, to := f.at(at[0], at[1])
		w := f.sum(along, across, n/(skinSteps+1), n%(skinSteps+1))
		for k := range rest {
			points[n][k] = rest[k] + bent*w*to[k]
		}
	}
	place := func(u, v float64) (float64, float64) { return u, 1 - v }
	switch s.body() {
	case Ball: // unmirrored from outside, its middle to the front
		place = func(u, v float64) (float64, float64) { return 1.75 - u, 1 - v }
	case RoundPlate:
		place = func(u, v float64) (float64, float64) {
			sin, cos := math.Sincos(2 * math.Pi * u)
			return (1 + v*cos) / 2, (1 - v*sin) / 2
		}
	}
	body.Skin(&out, points, place)
	return out
}
