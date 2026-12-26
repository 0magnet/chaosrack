package ellipticcurve

import (
	"math"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/harmony"
)

const (
	// Extent is half the side of the picture.
	Extent = 3.0
	// StepsMax is the most of an Adder's Steps.
	StepsMax = 48
)

// Adder is a point of the curve added to itself again and again, at a panel's
// knobs.
type Adder struct {
	Listener *harmony.Listener
	A, B     float64 // to the nearest whole number over a prime
	Spot     float64 // which point is added, 0 to 1
	Steps    int     // how many times it is counted, 1 to StepsMax
	Dotted   bool    // over the prime rather than the real numbers
	Prime    int     // which of Primes, from 0
	Names    bool
	View     beampath.View // the side it is seen from, for its names

	beampath.Fitting[smoothFrame]

	made   adderMade
	smooth *Smooth
	prime  *Prime
	round  []Remainders // the point's multiples over the prime, the last at infinity
	cycle  beampath.Cycle
	heard  float64
	labels beampath.Labels
}

type adderMade struct {
	a, b, spot float64
	dotted     bool
	prime      int
}

// NewAdder is an Adder that has heard nothing.
func NewAdder() *Adder {
	return &Adder{Listener: harmony.NewListener(), A: -3, B: 1, Spot: 0.35, Steps: 5, Prime: 4}
}

// Hear takes the next samples of the signal, rate a second.
func (d *Adder) Hear(x []float32, rate int) { d.Listener.Hear(x, rate) }

// Press tells it which of the rack's keys are down (harmony.Listener).
func (d *Adder) Press(held, struck []int) { d.Listener.Press(held, struck) }

// Reach is how far the figure goes from its middle.
func (d *Adder) Reach() float64 { return Extent }

// Advance moves the notes' light on dt seconds.
func (d *Adder) Advance(dt float64) {
	d.make()
	if dt <= 0 {
		return
	}
	d.Listener.Advance(min(dt, 0.25))
	d.heard = 0
	for _, l := range d.Listener.Level {
		d.heard = max(d.heard, l)
	}
}

// make works the curve out, if a knob has moved.
func (d *Adder) make() {
	now := adderMade{d.A, d.B, min(max(d.Spot, 0), 1), d.Dotted, min(max(d.Prime, 0), len(Primes)-1)}
	if now == d.made && (d.smooth != nil || d.prime != nil) {
		return
	}
	d.made, d.smooth, d.prime, d.round, d.cycle = now, nil, nil, nil, beampath.Cycle{}
	if !now.dotted {
		d.smooth = SmoothOf(now.a, now.b)
		d.cycleSmooth()
		return
	}
	d.prime = PrimeOf(Primes[now.prime], int(math.Round(now.a)), int(math.Round(now.b)))
	if n := len(d.prime.Spots); n > 0 && !d.prime.Singular {
		d.round = d.prime.Round(d.prime.Spots[min(int(now.spot*float64(n)), n-1)])
	}
	d.cycleDotted()
}

// spot is the point added, on the closed loop if there is one.
func (d *Adder) spot() Spot { return Spot{d.made.spot, d.smooth.Pieces() == 2} }

// Counts are what the readouts say: how many points there are, how many steps
// bring the point back to infinity and how far one step turns, in degrees. A
// count is 0 where there is no end to it, and the angle where there is none.
func (d *Adder) Counts() (points, order int, turn float64, singular bool) {
	d.make()
	if d.prime != nil {
		return len(d.prime.Spots) + 1, len(d.round), 0, d.prime.Singular
	}
	return 0, 0, 360 * d.made.spot, d.smooth.Singular
}

// Dots reports whether it is over a prime now.
func (d *Adder) Dots() bool { return d.Dotted }

// smoothFrame is the part of the plane in the picture.
type smoothFrame struct{ left, right, high float64 }

// frameOf is a frame that has all of c that is worth seeing: a loop, and the
// open branch as far as both its ends leave at the right.
func frameOf(c *Smooth) smoothFrame {
	size := max(math.Sqrt(math.Abs(c.A)), math.Cbrt(math.Abs(c.B)), 0.7)
	f := smoothFrame{left: c.Roots[0] - 0.25*size, right: c.Roots[0] + 2.75*size}
	f.right = max(f.right, c.Roots[len(c.Roots)-1]+0.8*size)
	f.high = c.Height(f.right)
	return f
}

// framed is the part of the plane that the picture was fitted to.
func (d *Adder) framed() smoothFrame {
	return d.Held(nil, func() smoothFrame { return frameOf(d.smooth) })
}

const frameSide = Extent * 0.88

// end is how far right c's open branch is followed: to where it leaves the
// picture.
func (f smoothFrame) end(c *Smooth) float64 {
	low, high := c.Roots[len(c.Roots)-1], f.right
	if low >= high || c.Height(high) <= f.high {
		return high
	}
	for range 40 {
		if mid := (low + high) / 2; c.Height(mid) > f.high {
			high = mid
		} else {
			low = mid
		}
	}
	return low
}

func (f smoothFrame) place(x, y float64) beampath.Point {
	return beampath.Point{frameSide * (2*(x-f.left)/(f.right-f.left) - 1), frameSide * y / f.high}
}

// cut is the part of the line through two places that is in the picture, from
// the end nearer the first, kept to between them when kept is true.
func cut(p, q beampath.Point, kept bool) (from, to beampath.Point, seen bool) {
	low, high := math.Inf(-1), math.Inf(1)
	if kept {
		low, high = 0, 1
	}
	for k := range 2 {
		run := q[k] - p[k]
		if math.Abs(run) < 1e-12 {
			if math.Abs(p[k]) > frameSide+1e-9 {
				return p, q, false
			}
			continue
		}
		s, t := (-frameSide-p[k])/run, (frameSide-p[k])/run
		low, high = max(low, min(s, t)), min(high, max(s, t))
	}
	if low >= high || math.IsInf(low, 0) {
		return p, q, false
	}
	for k := range 2 {
		from[k], to[k] = p[k]+low*(q[k]-p[k]), p[k]+high*(q[k]-p[k])
	}
	return from, to, true
}

// The colors and the lights: what a line has at rest and under a note.
const (
	mirrorHue = 0.6
	curveHue  = 0.3
	chordHue  = 0.5
	dropHue   = 0.75
	dotHue    = 0.92

	restLight = 1.2
	underNote = 0.4
	noteLight = 1.9
)

// Beam puts the curve now in path.
func (d *Adder) Beam(path *beampath.Path) {
	d.make()
	path.Reset()
	rest := restLight + (underNote-restLight)*d.heard
	path.Line(beampath.Point{-frameSide}, beampath.Point{frameSide}, mirrorHue, 0.8)
	if d.prime != nil {
		d.beamDotted(path, rest)
		return
	}
	d.beamSmooth(path, rest)
}

// stepsLit is how lit each multiple is by the notes, from the first, C's.
func (d *Adder) stepsLit() []float64 { return d.Listener.Level[:] }

func (d *Adder) steps() int { return min(max(d.Steps, 1), StepsMax) }

// curveSteps is how many pieces each part of the curve is drawn in.
const curveSteps = 160

func (d *Adder) beamSmooth(path *beampath.Path, rest float64) {
	c, f := d.smooth, d.framed()
	last := c.Roots[len(c.Roots)-1]
	end := max(f.end(c), last)
	if c.Pieces() == 2 {
		low, high := c.Roots[0], c.Roots[1]
		if high-low < 1e-3 {
			path.Rest(f.place(low, 0), Extent*0.012, curveHue, rest)
		} else {
			for i := range curveSteps + 1 {
				sin, cos := math.Sincos(2 * math.Pi * float64(i) / curveSteps)
				x := (low+high)/2 - (high-low)/2*cos
				at := f.place(x, math.Copysign(c.Height(x), sin))
				if i == 0 {
					path.Begin(at, curveHue, rest)
				}
				path.To(at, curveHue, rest)
			}
		}
	}
	for i := range curveSteps + 1 {
		// Even steps of the square root, for the turn at the mirror to be round.
		s := 2*float64(i)/curveSteps - 1
		x := last + (end-last)*s*s
		at := f.place(x, math.Copysign(c.Height(x), s))
		if i == 0 {
			path.Begin(at, curveHue, rest)
		}
		path.To(at, curveHue, rest)
	}
	if c.Singular {
		return
	}
	steps, lit := d.steps(), d.stepsLit()
	for n := 2; n <= steps; n++ {
		light := 0.6
		if n == steps {
			light = 1.35
		}
		light *= 1 - 0.65*d.heard
		if n <= len(lit) {
			light += noteLight * lit[n-1]
		}
		d.chord(path, n, light)
	}
	for i, l := range lit {
		if n := i + 1; n > max(steps, 1) && l > 0.02 {
			d.chord(path, n, noteLight*l)
		}
	}
	var labels []beampath.Label
	for n := 1; n <= max(steps, len(lit)); n++ {
		l := 0.0
		if n <= len(lit) {
			l = lit[n-1]
		}
		if n > steps && l <= 0.02 {
			continue
		}
		p := c.At(d.spot().Times(n))
		at := f.place(p.X, p.Y)
		if p.Infinite || math.Abs(at[0]) > frameSide || math.Abs(at[1]) > frameSide {
			continue
		}
		light := (2 - 0.7*d.heard) + l
		if n > steps {
			light = 2.5 * l
		}
		path.Rest(at, Extent*0.018*(1+0.5*l), dotHue, light)
		labels = append(labels, d.label(n, at, Extent*0.03, 1.9-0.9*d.heard+l, n == 1 || n == steps || l > 0.3))
	}
	if d.Names {
		d.labels.Write(path, d.View, labels, Extent)
	}
}

// chord draws the n-th step: the line through the point and what it has come to,
// or the tangent, on to the third place it meets the curve, and from there
// straight across the mirror.
func (d *Adder) chord(path *beampath.Path, n int, light float64) {
	c, f := d.smooth, d.framed()
	first, before, now := c.At(d.spot()), c.At(d.spot().Times(n-1)), c.At(d.spot().Times(n))
	if before.Infinite { // and adding to it leaves the point as it was
		return
	}
	p, q := f.place(first.X, first.Y), f.place(before.X, before.Y)
	if now.Infinite {
		if from, to, seen := cut(p, beampath.Point{p[0], p[1] + 1}, false); seen {
			path.Line(from, to, chordHue, light)
		}
		return
	}
	third, to := f.place(now.X, -now.Y), f.place(now.X, now.Y)
	// The line between the two of the three that are farthest apart.
	from, on := p, q
	for _, w := range [2][2]beampath.Point{{p, third}, {q, third}} {
		if gap(w[0], w[1]) > gap(from, on) {
			from, on = w[0], w[1]
		}
	}
	if on != third && gap(on, third) > gap(from, third) {
		from, on = on, from // for the beam to end at the third
	}
	if a, b, seen := cut(from, on, true); seen {
		path.Line(a, b, chordHue, light)
	}
	if a, b, seen := cut(third, to, true); seen {
		path.Line(a, b, dropHue, light)
	}
}

func gap(a, b beampath.Point) float64 { return math.Hypot(a[0]-b[0], a[1]-b[1]) }

// label is the n-th multiple's name.
func (d *Adder) label(n int, at beampath.Point, room, light float64, must bool) beampath.Label {
	text := "P"
	if n > 1 {
		text = strconv.Itoa(n) + "P"
	}
	return beampath.Label{Text: text, At: at, Room: room, High: Extent * 0.075, Hue: dotHue, Light: light, Must: must}
}

// placeDotted is where a point over the prime is: x across from 0, and y up
// from the mirror, a remainder over half the prime standing for a negative one.
func (d *Adder) placeDotted(s Remainders) beampath.Point {
	p, y := d.prime.P, s.Y
	if 2*y > p {
		y -= p
	}
	k := 2 * frameSide / float64(p)
	return beampath.Point{k * (float64(s.X) - float64(p-1)/2), k * float64(y)}
}

func (d *Adder) beamDotted(path *beampath.Path, rest float64) {
	near := 2 * frameSide / float64(d.prime.P)
	spot := min(max(near*0.4, Extent*0.008), Extent*0.014)
	steps, lit := min(d.steps(), len(d.round)), d.stepsLit()
	visited := map[Remainders]int{}
	for i, s := range d.round[:steps] {
		visited[s] = i + 1
	}
	up := true
	for i := 0; i < len(d.prime.Spots); up = !up {
		// Up one column and down the next.
		n := i
		for n < len(d.prime.Spots) && d.prime.Spots[n].X == d.prime.Spots[i].X {
			n++
		}
		column := d.prime.Spots[i:n]
		for k := range column {
			s := column[k]
			if !up {
				s = column[len(column)-1-k]
			}
			if visited[s] == 0 {
				path.Rest(d.placeDotted(s), spot, curveHue, 1.3*rest)
			}
		}
		i = n
	}
	var labels []beampath.Label
	drawing := false
	for i, s := range d.round[:steps] {
		if s.Infinite {
			drawing = false
			continue
		}
		at := d.placeDotted(s)
		light := 0.75 * (1 - 0.6*d.heard)
		if i < len(lit) {
			light += 1.2 * lit[i]
		}
		if drawing {
			path.To(at, chordHue, light)
		}
		path.Begin(at, chordHue, light)
		drawing = true
	}
	for i := range max(steps, min(len(lit), len(d.round))) {
		l := 0.0
		if i < len(lit) {
			l = lit[i]
		}
		if s := d.round[i]; !s.Infinite && (i < steps || l > 0.02) {
			at := d.placeDotted(s)
			path.Rest(at, max(spot*1.4, Extent*0.014)*(1+0.7*l), dotHue, 2.1-0.9*d.heard+1.2*l)
			labels = append(labels, d.label(i+1, at, max(spot*1.4, Extent*0.014)*1.6, 1.9-0.9*d.heard+l, i == 0 || i == steps-1 || l > 0.3))
		}
	}
	if d.Names {
		d.labels.Write(path, d.View, labels, Extent)
	}
}

// Cycle is the point's round as a sound. On a closed loop X and Y are the two
// functions of the hidden angle, once round. On a curve in one piece they run
// off to infinity once a round, and are held at the picture's edge there. Over
// a prime they are the point's multiples one after another.
func (d *Adder) Cycle() beampath.Cycle {
	d.make()
	return d.cycle
}

const (
	// cycleHz is the closed loop's pitch at SPD 0.
	cycleHz = 440
	// cycleSteps is how many multiples a second it goes through at SPD 0.
	cycleSteps = 12000
	// cyclePlaces is how many places the loop is taken at.
	cyclePlaces = 512
)

func (d *Adder) cycleSmooth() {
	if d.smooth.Singular {
		return
	}
	f := frameOf(d.smooth)
	c := beampath.Cycle{Hz: cycleHz, Places: make([]beampath.Point, cyclePlaces)}
	for i := range c.Places {
		p := d.smooth.At(Spot{(float64(i) + 0.5) / cyclePlaces, d.smooth.Pieces() == 2})
		c.Places[i] = beampath.Point{min(p.X, f.right), min(max(p.Y, -f.high), f.high)}
	}
	d.cycle = c.Fitted()
}

func (d *Adder) cycleDotted() {
	if len(d.round) < 2 {
		return
	}
	c := beampath.Cycle{Hz: cycleSteps / float64(len(d.round))}
	for _, s := range d.round {
		at := beampath.Point{}
		if !s.Infinite {
			at = d.placeDotted(s)
		}
		c.Places = append(c.Places, at)
	}
	d.cycle = c.Fitted()
}
