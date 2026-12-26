package zetapath

import (
	"math"
	"math/cmplx"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/harmony"
)

const (
	// Extent is half the side of the picture.
	Extent = 3.0
	// LongMin is the least of a Trace's Long.
	LongMin = 2
	// LongMax is the most of it.
	LongMax = 60
	// FromMax is the most of a Trace's From.
	FromMax = 1000
)

// Trace is the function's value along a stretch of an upright line, at a
// panel's knobs.
type Trace struct {
	Listener *harmony.Listener
	From     float64 // the height the stretch starts at
	Long     float64
	Sigma    float64 // the line's real part
	Solid    bool    // the height drawn too, upward
	Names    bool
	View     beampath.View // the side it is seen from, for its names

	beampath.Fitting[float64] // how far from the middle the picture goes

	made    traceMade
	heights []float64
	values  []complex128
	dots    []int   // the places in heights that are zeros of the line at one half
	wide    float64 // the farthest from the middle a value goes
	near    float64 // and the nearest
	scratch []complex128
	cycle   beampath.Cycle
	heard   float64
	labels  beampath.Labels
}

type traceMade struct{ from, long, sigma float64 }

// NewTrace is a Trace that has heard nothing.
func NewTrace() *Trace {
	return &Trace{Listener: harmony.NewListener(), Long: 54, Sigma: 0.5}
}

// Hear takes the next samples of the signal, rate a second.
func (z *Trace) Hear(x []float32, rate int) { z.Listener.Hear(x, rate) }

// Press tells it which of the rack's keys are down (harmony.Listener).
func (z *Trace) Press(held, struck []int) { z.Listener.Press(held, struck) }

// Reach is how far the figure goes from its middle.
func (z *Trace) Reach() float64 { return Extent }

// Advance moves the notes' light on dt seconds.
func (z *Trace) Advance(dt float64) {
	z.trace()
	if dt <= 0 {
		return
	}
	z.Listener.Advance(min(dt, 0.25))
	z.heard = 0
	for _, l := range z.Listener.Level {
		z.heard = max(z.heard, l)
	}
}

// traceStep is how far apart two heights are at most in a stretch that ends at
// top. Low down the path makes its widest turns and few terms are added up, and
// higher the quickest term turns by 0.4 in a step.
func traceStep(top float64) float64 { return 0.02 + 0.04*min(top/FromMax, 1) }

// poleRoom is how near the function's one pole, at 1, a value is left out.
const poleRoom = 0.15

// trace works the values out, if a knob has moved.
func (z *Trace) trace() {
	now := traceMade{
		min(max(z.From, 0), FromMax), min(max(z.Long, LongMin), LongMax), min(max(z.Sigma, 0), 1.5),
	}
	if now == z.made && z.values != nil {
		return
	}
	z.made = now
	count := int(math.Ceil(now.long/traceStep(now.from+now.long))) + 1
	step := now.long / float64(count-1)
	within := ZerosWithin(now.from, now.from+now.long)
	all := zetaAlong(z.scratch, now.sigma, now.from, step, count, within)
	z.scratch = all[:count]
	there := all[count:]
	z.heights, z.values, z.dots = z.heights[:0], z.values[:0], z.dots[:0]
	for i, v := range z.scratch {
		at := now.from + step*float64(i)
		for len(within) > 0 && within[0] <= at {
			z.dots = append(z.dots, len(z.values))
			z.heights, z.values = append(z.heights, within[0]), append(z.values, there[0])
			within, there = within[1:], there[1:]
		}
		z.heights, z.values = append(z.heights, at), append(z.values, v)
	}
	z.wide, z.near = 1e-9, math.Inf(1)
	for i, v := range z.values {
		if z.pole(i) {
			continue
		}
		z.wide, z.near = max(z.wide, cmplx.Abs(v)), min(z.near, cmplx.Abs(v))
	}
	z.cycle = beampath.Cycle{Hz: cycleSpeed / (2 * now.long)}
	for i := range 2 * len(z.scratch) {
		at := i
		if i >= len(z.scratch) { // and back, so that the end meets the start
			at = 2*len(z.scratch) - 1 - i
		}
		v := z.scratch[at]
		if far := cmplx.Abs(v); far > z.wide {
			v *= complex(z.wide/far, 0)
		}
		z.cycle.Places = append(z.cycle.Places, beampath.Point{real(v), imag(v), float64(at) / float64(count) * z.wide})
	}
	z.cycle = z.cycle.Fitted()
}

// pole reports whether value i is too near the pole to draw.
func (z *Trace) pole(i int) bool { return math.Hypot(z.made.sigma-1, z.heights[i]) < poleRoom }

// cycleSpeed is how much height the sound goes through in a second at SPD 0.
// The term of a whole number n is then a tone of cycleSpeed*ln(n)/2pi Hz.
const cycleSpeed = 8000

// Cycle is the stretch as a waveform, there and back: the real part on X, the
// other on Y and the height on Z.
func (z *Trace) Cycle() beampath.Cycle {
	z.trace()
	return z.cycle
}

// Zeros is how many zeros of the line at one half are in the stretch.
func (z *Trace) Zeros() int {
	z.trace()
	return len(z.dots)
}

// Nearest is how near the middle the path comes.
func (z *Trace) Nearest() float64 {
	z.trace()
	return z.near
}

// place is where value i is in the picture.
func (z *Trace) place(i int) beampath.Point {
	k := Extent * 0.93 / z.Held(nil, func() float64 { return z.wide })
	v := z.values[i]
	if z.Solid {
		k *= 0.75
		return beampath.Point{k * real(v), Extent * 0.95 * (2*(z.heights[i]-z.made.from)/z.made.long - 1), -k * imag(v)}
	}
	if z.Names { // which stand outside the loops
		k *= 0.8
	}
	return beampath.Point{k * real(v), k * imag(v), 0}
}

// The light of the path at rest, under a note, and what a note adds.
const (
	pathLight = 1.15
	pathUnder = 0.35
	noteLight = 1.9
	dotHue    = 0.92
)

// Beam puts the path now in path.
func (z *Trace) Beam(path *beampath.Path) {
	z.trace()
	path.Reset()
	z.middle(path)
	loops := len(z.dots) + 1
	lit := make([]float64, loops)
	for c, l := range z.Listener.Level {
		lit[c%loops] = max(lit[c%loops], l)
	}
	rest := pathLight + (pathUnder-pathLight)*z.heard
	loop, drawing := 0, false
	for i := range z.values {
		at, hue := z.place(i), 0.04+0.8*(z.heights[i]-z.made.from)/z.made.long
		light := rest + noteLight*lit[loop]
		switch {
		case z.pole(i):
			drawing = false
		case !drawing:
			path.Begin(at, hue, light)
			drawing = true
		default:
			path.To(at, hue, light)
		}
		if loop < len(z.dots) && i == z.dots[loop] {
			loop++
			// On from the zero in the next loop's light.
			path.Begin(at, hue, rest+noteLight*lit[loop])
		}
	}
	last := beampath.Point{math.Inf(1)}
	for k, i := range z.dots {
		at := z.place(i)
		if math.Hypot(at[0]-last[0], at[1]-last[1]) < 1e-4 && !z.Solid {
			continue // they all are in the middle
		}
		last = at
		path.Rest(at, Extent*0.013, dotHue, 2-0.6*z.heard+0.8*max(lit[k], lit[k+1]))
	}
	if z.Names {
		z.names(path, lit)
	}
}

// middle marks the middle, where the function is zero: a small cross, or the
// axis up through it.
func (z *Trace) middle(path *beampath.Path) {
	const arm = Extent * 0.05
	if z.Solid {
		path.Line(beampath.Point{0, -Extent * 0.95}, beampath.Point{0, Extent * 0.95}, 0.5, 0.45)
		return
	}
	path.Line(beampath.Point{-arm}, beampath.Point{arm}, dotHue, 0.8)
	path.Line(beampath.Point{0, -arm}, beampath.Point{0, arm}, dotHue, 0.8)
}

// namesMost is how many heights are written at most.
const namesMost = 16

// names writes the heights of the zeros: beside each in space, and in the
// plane, where they all are in one place, at the far end of the loop that
// follows it.
func (z *Trace) names(path *beampath.Path, lit []float64) {
	var labels []beampath.Label
	every := len(z.dots)/namesMost + 1
	for k := 0; k < len(z.dots); k += every {
		i, last := z.dots[k], len(z.values)
		if k+1 < len(z.dots) {
			last = z.dots[k+1]
		}
		if !z.Solid {
			for j := i; j < last; j++ {
				if cmplx.Abs(z.values[j]) > cmplx.Abs(z.values[i]) {
					i = j
				}
			}
		}
		labels = append(labels, beampath.Label{
			Text: strconv.FormatFloat(z.heights[z.dots[k]], 'f', 2, 64), At: z.place(i), Room: Extent * 0.02, High: Extent * 0.065,
			Hue: 0.04 + 0.8*(z.heights[z.dots[k]]-z.made.from)/z.made.long, Light: 1.7 - 0.7*z.heard + 1.2*lit[k+1], Outward: true,
		})
	}
	z.labels.Write(path, z.View, labels, Extent)
}
