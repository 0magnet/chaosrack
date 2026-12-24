package wander

// Flow is a system of three equations that never quite repeats, and what is
// needed to use it as a source of slow voltages.
type Flow struct {
	// Key is its value in FLOW and in a link.
	Key string
	// Label is what is printed for it.
	Label string

	field func(x, y, z float64) (dx, dy, dz float64)
	// turn is the usual time it takes to go round once, in the equations' own
	// time.
	turn float64
	// start is the place RST puts it, on the attractor.
	start [3]float64
	// up is the axis the readout draws upward, with x across.
	up int
	// middle and reach are the center and half the width of what it covers on
	// each axis, which brings each output to -1..1.
	middle, reach [3]float64
	loops         [Loops]loopStart
}

// loopStart is a place on one of the flow's hidden loops, how many times round
// that loop goes, and how long it takes.
type loopStart struct {
	turns  int
	period float64
	at     [3]float64
}

// Every product below is rounded by its conversion. A processor that joins a
// product to the sum after it rounds once where the others round twice, and a
// chaotic flow turns that difference into another path (Go specification,
// "Floating-point operators").

func lorenz(x, y, z float64) (float64, float64, float64) {
	return float64(10 * (y - x)), float64(x*(28-z)) - y, float64(x*y) - float64(8.0/3*z)
}

func rossler(x, y, z float64) (float64, float64, float64) {
	return -y - z, x + float64(0.2*y), 0.2 + float64(z*(x-5.7))
}

func halvorsen(x, y, z float64) (float64, float64, float64) {
	return -float64(1.4*x) - float64(4*y) - float64(4*z) - float64(y*y),
		-float64(1.4*y) - float64(4*z) - float64(4*x) - float64(z*z),
		-float64(1.4*z) - float64(4*x) - float64(4*y) - float64(x*x)
}

func chua(x, y, z float64) (float64, float64, float64) {
	diode := -float64(0.714 * x)
	switch {
	case x > 1:
		diode -= 0.429
	case x < -1:
		diode += 0.429
	default:
		diode -= float64(0.429 * x)
	}
	return float64(15.6 * (y - x - diode)), x - y + z, -float64(28 * y)
}

func arneodo(x, y, z float64) (float64, float64, float64) {
	return y, z, float64(5.5*x) - float64(3.5*y) - z - float64(x*float64(x*x))
}

// step is p one step of h on (Runge and Kutta's fourth order method).
func (f *Flow) step(p [3]float64, h float64) [3]float64 {
	half := h / 2
	ax, ay, az := f.field(p[0], p[1], p[2])
	bx, by, bz := f.field(p[0]+float64(half*ax), p[1]+float64(half*ay), p[2]+float64(half*az))
	cx, cy, cz := f.field(p[0]+float64(half*bx), p[1]+float64(half*by), p[2]+float64(half*bz))
	dx, dy, dz := f.field(p[0]+float64(h*cx), p[1]+float64(h*cy), p[2]+float64(h*cz))
	sixth := h / 6
	return [3]float64{
		p[0] + float64(sixth*(ax+float64(2*bx)+float64(2*cx)+dx)),
		p[1] + float64(sixth*(ay+float64(2*by)+float64(2*cy)+dy)),
		p[2] + float64(sixth*(az+float64(2*bz)+float64(2*cz)+dz)),
	}
}

// Field is how fast the equations carry p on, in the equations' own time.
func (f *Flow) Field(p [3]float64) [3]float64 {
	x, y, z := f.field(p[0], p[1], p[2])
	return [3]float64{x, y, z}
}

// Turn is the usual time it takes to go round once, in the equations' own time.
func (f *Flow) Turn() float64 { return f.turn }

// Start is a place on the attractor.
func (f *Flow) Start() [3]float64 { return f.start }

// Up is the axis that is drawn upward, with x across.
func (f *Flow) Up() int { return f.up }

// Covers is the center and half the width of what it covers on each axis.
func (f *Flow) Covers() (middle, reach [3]float64) { return f.middle, f.reach }
