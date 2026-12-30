// Package basin maps basins of attraction: which of a system's final patterns
// each start ends in, and how soon. The patterns are found by running it.
package basin

import (
	"math"
	"slices"
)

// State is where a system is: as many coordinates as it has, and 0 after.
type State [4]float64

// Law is a system at its constants.
type Law interface {
	// Tick moves v on by one tick, the time between two looks at it.
	Tick(v *State)
	// Trace is Tick that shows every place on the way.
	Trace(v *State, visit func(State))
}

// Constant is one of a system's own, turned by a knob from -1 to 1 with the
// published value in the middle.
type Constant struct {
	Name           string
	Low, Mid, High float64
	Whole          bool // it goes in whole numbers
}

// At is the constant with its knob at v.
func (c Constant) At(v float64) float64 {
	v = min(max(v, -1), 1)
	at := c.Mid + v*(c.High-c.Mid)
	if v < 0 {
		at = c.Mid + v*(c.Mid-c.Low)
	}
	if c.Whole {
		at = math.Round(at)
	}
	return at
}

// System is one of Systems.
type System struct {
	Name string
	A, B Constant
	// Slice is what the map is a slice of, or without a name when the map is
	// the whole of it.
	Slice Constant
	// The map as it opens.
	MidX, MidY, Half float64
	// Size is about how far each coordinate goes, and has a 0 for each the
	// system does not have.
	Size State
	// TickTime is how long a tick is, 1 for a map's step.
	TickTime float64
	// Ticks is how long a point is given to settle.
	Ticks int
	// Far is how many Sizes away a point has gone for good.
	Far float64
	// Shown is how many ticks of a way are drawn, and After how many of them
	// after it has settled.
	Shown, After int
	// Pace is how many ticks a second are heard at Model Out's SPD 0.
	Pace float64
	// Round is that the ends are told apart by their direction from the
	// middle, and not from left to right.
	Round bool
	// Escapes is that nothing is looked for that its points settle in, and From
	// the z its Mandelbrot set starts at (escape.go).
	Escapes bool
	From    float64
	// Exponent is that it is a word of the Lyapunov Map (exponent.go).
	Exponent bool
	// Density is what is added up of it, for the Buddhabrot (density.go).
	Density DensityKind
	// Plane is what it is a Knob Map of (plane.go).
	Plane *Plane
	// Seen is where a state is drawn, from -1 to 1 each way, where that is not its
	// place on the map.
	Seen func(v State) (x, y float64)
	// Steps is that it goes in jumps, and is no motion in between.
	Steps bool

	Law   func(a, b, slice float64) Law
	Start func(x, y, slice float64) State
}

// Systems are the ones to choose from. The manual has the sources.
var Systems = append([]System{
	{
		// Motter, Gruiz, Károlyi and Tél, Phys. Rev. Lett. 111, 194101 (2013),
		// equations 2 and 3. The slice is a push around the middle.
		Name: "magnets",
		A:    Constant{Name: "height", Low: 0.1, Mid: 0.3, High: 0.6}, B: Constant{Name: "drag", Low: 0.08, Mid: 0.2, High: 0.6},
		Slice: Constant{Name: "push", Low: -2, High: 2},
		Half:  2, Size: State{1, 1, 6, 6}, TickTime: 0.1, Ticks: 1500, Shown: 900, After: 200, Pace: 6000, Far: 1e3, Round: true,
		Law:   func(a, b, _ float64) Law { return &magnets{high: a * a, drag: b} },
		Start: func(x, y, push float64) State { return State{x, y, -push * y, push * x} },
	},
	{
		// Cayley, Am. J. Math. 2, 97 (1879): z -> z - B (z^A - 1) / (A z^(A-1)).
		Name: "newton",
		A:    Constant{Name: "power", Low: 2, Mid: 3, High: 8, Whole: true}, B: Constant{Name: "step", Low: 0.3, Mid: 1, High: 1.9},
		Half: 2, Size: State{1, 1}, TickTime: 1, Ticks: 400, Shown: 60, After: 3, Pace: 2640, Far: 1e30, Round: true, Steps: true,
		Law:   func(a, b, _ float64) Law { return newton{int(a), b, nil} },
		Start: func(x, y, _ float64) State { return State{x, y} },
	},
	{
		// Wagemakers, arXiv:2504.01580, equation 14 and figure 13. The
		// slice is where in its round the drive is at the start.
		Name: "duffing",
		A:    Constant{Name: "drive", Low: 0, Mid: 0.098, High: 0.4}, B: Constant{Name: "drag", Low: 0.03, Mid: 0.05, High: 0.4},
		Slice: Constant{Name: "phase", Low: -math.Pi, High: math.Pi},
		Half:  2, Size: State{1, 1}, TickTime: 2 * math.Pi / duffingTurn, Ticks: 700, Shown: 60, After: 6, Pace: 440, Far: 1e3,
		Law:   func(a, b, phase float64) Law { return newDuffing(a, b, phase) },
		Start: func(x, y, _ float64) State { return State{x, y} },
	},
	{
		// Hénon, Commun. Math. Phys. 50, 69 (1976), at the constants of
		// arXiv:2504.01580, equation 15 and figure 14.
		Name: "henon",
		A:    Constant{Name: "bend", Low: 0.2, Mid: 1.08, High: 1.5}, B: Constant{Name: "keep", Low: 0.3, Mid: 0.9, High: 0.98},
		Half: 2, Size: State{1, 1}, TickTime: 1, Ticks: 3000, Shown: 150, After: 18, Pace: 2640, Far: 100, Steps: true,
		Law:   func(a, b, _ float64) Law { return henon{a, b} },
		Start: func(x, y, _ float64) State { return State{x, y} },
	},
	{
		// Leipnik and Newton, Phys. Lett. A 86, 63 (1981).
		Name: "leipnik",
		A:    Constant{Name: "a", Low: 0.3, Mid: 0.4, High: 0.8}, B: Constant{Name: "b", Low: 0.1, Mid: 0.175, High: 0.2},
		Slice: Constant{Name: "z", Low: -1, High: 1},
		Half:  1.5, Size: State{1, 0.5, 0.5}, TickTime: 0.1, Ticks: 3000, Shown: 1500, After: 400, Pace: 16000, Far: 100,
		Law:   func(a, b, _ float64) Law { return leipnik{a, b} },
		Start: func(x, y, z float64) State { return State{x, y, z} },
	},
	{
		// Lorenz, J. Atmos. Sci. 20, 130 (1963). For 24.06 < r < 24.74 it has chaos
		// beside two rests: Kaplan and Yorke, Commun. Math. Phys. 67, 93 (1979).
		Name: "lorenz",
		A:    Constant{Name: "r", Low: 14, Mid: 24.2, High: 28}, B: Constant{Name: "b", Low: 1.6, Mid: 8.0 / 3, High: 3.4},
		Slice: Constant{Name: "z", Low: -20, Mid: 23.2, High: 66},
		Half:  40, Size: State{20, 25, 25}, TickTime: 0.05, Ticks: 6000, Shown: 900, After: 250, Pace: 5600, Far: 100,
		Law:   func(a, b, _ float64) Law { return lorenz{a, b} },
		Start: func(x, y, z float64) State { return State{x, y, z} },
	},
	rootsBy("halley", func(l complex128) complex128 { return 1 / (1 - l/2) }),
	rootsBy("chebyshev", func(l complex128) complex128 { return 1 + l/2 }),
}, slices.Concat(escapeSystems(), exponentSystems(), densitySystems())...)

// systemFirst is the number of the first of Systems that is so.
func systemFirst(so func(s *System) bool) int {
	for i := range Systems {
		if so(&Systems[i]) {
			return i
		}
	}
	return len(Systems)
}

// open is whether nothing is looked for that the points settle in.
func (s *System) open() bool { return s.Escapes || s.Exponent || s.Density != 0 || s.Plane != nil }

// magnets is a pendulum over three magnets, one apart from another: x, y and
// their speeds.
type magnets struct{ high, drag float64 }

const (
	magnetsStep  = 0.05
	magnetsSwing = 0.25 // the pendulum's own pull to the middle, 0.5 squared
)

// magnetPlaces are the magnets'.
var magnetPlaces = [3][2]float64{
	{0.5773502691896257, 0}, {-0.28867513459481287, -0.5}, {-0.28867513459481287, 0.5},
}

func (m *magnets) pull(x, y, vx, vy float64) (ax, ay float64) {
	ax, ay = -magnetsSwing*x-m.drag*vx, -magnetsSwing*y-m.drag*vy
	for i := range magnetPlaces {
		dx, dy := magnetPlaces[i][0]-x, magnetPlaces[i][1]-y
		far := dx*dx + dy*dy + m.high
		near := 1 / (far * math.Sqrt(far))
		ax += dx * near
		ay += dy * near
	}
	return ax, ay
}

func (m *magnets) step(v *State, h float64) {
	x, y, vx, vy := v[0], v[1], v[2], v[3]
	ax1, ay1 := m.pull(x, y, vx, vy)
	vx2, vy2 := vx+h/2*ax1, vy+h/2*ay1
	ax2, ay2 := m.pull(x+h/2*vx, y+h/2*vy, vx2, vy2)
	vx3, vy3 := vx+h/2*ax2, vy+h/2*ay2
	ax3, ay3 := m.pull(x+h/2*vx2, y+h/2*vy2, vx3, vy3)
	vx4, vy4 := vx+h*ax3, vy+h*ay3
	ax4, ay4 := m.pull(x+h*vx3, y+h*vy3, vx4, vy4)
	v[0] = x + h/6*(vx+2*vx2+2*vx3+vx4)
	v[1] = y + h/6*(vy+2*vy2+2*vy3+vy4)
	v[2] = vx + h/6*(ax1+2*ax2+2*ax3+ax4)
	v[3] = vy + h/6*(ay1+2*ay2+2*ay3+ay4)
}

func (m *magnets) Tick(v *State) {
	m.step(v, magnetsStep)
	m.step(v, magnetsStep)
}

func (m *magnets) Trace(v *State, visit func(State)) {
	for range 2 {
		m.step(v, magnetsStep)
		visit(*v)
	}
}

// newton looks for the roots of z^power = 1, step times as far at a time as
// Newton has it, or with bend by Halley's method or Chebyshev's, which make use
// of the second derivative too.
type newton struct {
	power int
	step  float64
	bend  rootBend
}

func (n newton) Tick(v *State) {
	z := complex(v[0], v[1])
	below := complex(1, 0)
	for range n.power - 1 {
		below *= z
	}
	k := float64(n.power)
	r, i := real(below), imag(below)
	size := r*r + i*i
	if size < 1e-200 {
		v[0], v[1] = math.Inf(1), 0
		return
	}
	// z - step (z - 1/z^(power-1)) / power.
	back := complex(r/size, -i/size)
	by := (z - back) / complex(k, 0)
	if n.bend != nil {
		by *= n.bend(complex((k-1)/k, 0) * (1 - back/z))
	}
	z -= complex(n.step, 0) * by
	v[0], v[1] = real(z), imag(z)
}

func (n newton) Trace(v *State, visit func(State)) {
	n.Tick(v)
	visit(*v)
}

// duffing is a driven weight between two wells, x and its speed, seen once a
// round of the drive.
type duffing struct {
	drag float64
	push [2*duffingSteps + 1]float64 // the drive at every half step of a round
}

const (
	duffingTurn  = 1.15
	duffingSteps = 48
	duffingStep  = 2 * math.Pi / duffingTurn / duffingSteps
)

func newDuffing(drive, drag, phase float64) *duffing {
	d := &duffing{drag: drag}
	for i := range d.push {
		d.push[i] = drive * math.Cos(phase+math.Pi*float64(i)/duffingSteps)
	}
	return d
}

func (d *duffing) step(v *State, i int) {
	const h = duffingStep
	x, s := v[0], v[1]
	p1, p2, p3 := d.push[2*i], d.push[2*i+1], d.push[2*i+2]
	a1 := x - x*x*x - d.drag*s + p1
	x2, s2 := x+h/2*s, s+h/2*a1
	a2 := x2 - x2*x2*x2 - d.drag*s2 + p2
	x3, s3 := x+h/2*s2, s+h/2*a2
	a3 := x3 - x3*x3*x3 - d.drag*s3 + p2
	x4, s4 := x+h*s3, s+h*a3
	a4 := x4 - x4*x4*x4 - d.drag*s4 + p3
	v[0] = x + h/6*(s+2*s2+2*s3+s4)
	v[1] = s + h/6*(a1+2*a2+2*a3+a4)
}

func (d *duffing) Tick(v *State) {
	for i := range duffingSteps {
		d.step(v, i)
	}
}

func (d *duffing) Trace(v *State, visit func(State)) {
	for i := range duffingSteps {
		d.step(v, i)
		visit(*v)
	}
}

// henon is x, y -> 1 - bend x² + y, -keep x.
type henon struct{ bend, keep float64 }

func (h henon) Tick(v *State) { v[0], v[1] = 1-h.bend*v[0]*v[0]+v[1], -h.keep*v[0] }

func (h henon) Trace(v *State, visit func(State)) {
	h.Tick(v)
	visit(*v)
}

// leipnik is the Newton-Leipnik system.
type leipnik struct{ a, b float64 }

const leipnikStep = 0.05

func (l leipnik) field(x, y, z float64) (dx, dy, dz float64) {
	return -l.a*x + y + 10*y*z, -x - 0.4*y + 5*x*z, l.b*z - 5*x*y
}

func (l leipnik) step(v *State) {
	const h = leipnikStep
	x, y, z := v[0], v[1], v[2]
	ax, ay, az := l.field(x, y, z)
	bx, by, bz := l.field(x+h/2*ax, y+h/2*ay, z+h/2*az)
	cx, cy, cz := l.field(x+h/2*bx, y+h/2*by, z+h/2*bz)
	ex, ey, ez := l.field(x+h*cx, y+h*cy, z+h*cz)
	v[0] = x + h/6*(ax+2*bx+2*cx+ex)
	v[1] = y + h/6*(ay+2*by+2*cy+ey)
	v[2] = z + h/6*(az+2*bz+2*cz+ez)
}

func (l leipnik) Tick(v *State) {
	l.step(v)
	l.step(v)
}

func (l leipnik) Trace(v *State, visit func(State)) {
	for range 2 {
		l.step(v)
		visit(*v)
	}
}

// lorenz is the Lorenz system at its usual sigma, 10.
type lorenz struct{ r, b float64 }

const lorenzStep = 0.01

func (l lorenz) field(x, y, z float64) (dx, dy, dz float64) {
	return 10 * (y - x), x*(l.r-z) - y, x*y - l.b*z
}

func (l lorenz) step(v *State) {
	const h = lorenzStep
	x, y, z := v[0], v[1], v[2]
	ax, ay, az := l.field(x, y, z)
	bx, by, bz := l.field(x+h/2*ax, y+h/2*ay, z+h/2*az)
	cx, cy, cz := l.field(x+h/2*bx, y+h/2*by, z+h/2*bz)
	ex, ey, ez := l.field(x+h*cx, y+h*cy, z+h*cz)
	v[0] = x + h/6*(ax+2*bx+2*cx+ex)
	v[1] = y + h/6*(ay+2*by+2*cy+ey)
	v[2] = z + h/6*(az+2*bz+2*cz+ez)
}

func (l lorenz) Tick(v *State) {
	for range 5 {
		l.step(v)
	}
}

func (l lorenz) Trace(v *State, visit func(State)) {
	for range 5 {
		l.step(v)
		visit(*v)
	}
}

// rootBend is what a method makes of Newton's step for p(z) = 0, given
// p p" / p'².
type rootBend func(l complex128) complex128

// rootsBy is the system of Newton's method with its step bent.
func rootsBy(name string, bend rootBend) System {
	return System{
		Name: name,
		A:    Constant{Name: "power", Low: 2, Mid: 3, High: 8, Whole: true}, B: Constant{Name: "step", Low: 0.3, Mid: 1, High: 1.6},
		Half: 2, Size: State{1, 1}, TickTime: 1, Ticks: 400, Shown: 60, After: 3, Pace: 2640, Far: 1e30, Round: true, Steps: true,
		Law:   func(a, b, _ float64) Law { return newton{int(a), b, bend} },
		Start: func(x, y, _ float64) State { return State{x, y} },
	}
}
