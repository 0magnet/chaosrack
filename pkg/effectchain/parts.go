package effectchain

import "math"

// The parts more than one effect is made of.

const turn = 2 * math.Pi

// levelerSeconds is how long a leveler takes to let go.
const levelerSeconds = 0.25

// leveler holds an effect to the loudness of what went into it, or to least
// where that is quieter.
type leveler struct {
	in, out, fall, least float64
}

// next is the gain for a sample as loud as out, made from one as loud as in.
func (v *leveler) next(in, out float64) float64 {
	v.in = max(in, v.in*v.fall)
	v.out = max(out, v.out*v.fall)
	return min(1, max(v.least, v.in)/max(v.out, 1e-9))
}

// ramp is a value worked out once a tick, and straight in between.
type ramp struct {
	was, now float64
}

func (r *ramp) start(v float64) {
	r.was = v
	r.now = v
}

func (r *ramp) next(v float64) {
	r.was = r.now
	r.now = v
}

// at is the value at sample i of the tick.
func (r *ramp) at(i int) float64 { return r.was + (r.now-r.was)*float64(i+1)/tickSize }

// swing is a slow sine, worked out once a tick.
type swing struct {
	phase, now float64
}

// start has it begin, lead turns ahead of its own phase.
func (s *swing) start(lead float64) {
	s.phase = 0
	s.now = math.Sin(turn * lead)
}

// next moves it a tick on at hz.
func (s *swing) next(hz, lead, rate float64) {
	s.phase += hz * tickSize / rate
	s.phase -= math.Floor(s.phase)
	s.now = math.Sin(turn * (s.phase + lead))
}

// line is a delay line: what was put in, for as long back as it is.
type line struct {
	past []float32
	head int // where the next sample goes
}

func newLine(samples int) *line { return &line{past: make([]float32, samples+4)} }

func (d *line) clear() {
	clear(d.past)
	d.head = 0
}

func (d *line) put(x float64) {
	d.past[d.head] = float32(x)
	d.head++
	if d.head == len(d.past) {
		d.head = 0
	}
}

// back is the sample put in whole samples ago, 1 for the last.
func (d *line) back(whole int) float64 {
	i := d.head - whole
	if i < 0 {
		i += len(d.past)
	}
	return float64(d.past[i])
}

// read is the line late samples ago, 2 or more, by the cubic through the four
// samples around it (Catmull and Rom).
func (d *line) read(late float64) float64 {
	whole := int(late)
	f := late - float64(whole)
	i := d.head - whole - 2
	if i < 0 {
		i += len(d.past)
	}
	if i+3 < len(d.past) {
		return between(f, float64(d.past[i+3]), float64(d.past[i+2]), float64(d.past[i+1]), float64(d.past[i]))
	}
	return between(f, d.back(whole-1), d.back(whole), d.back(whole+1), d.back(whole+2))
}

// between is the cubic through a, b, c and e at f of the way from b to c.
func between(f, a, b, c, e float64) float64 {
	return b + 0.5*f*(c-a+f*(2*a-5*b+4*c-e+f*(3*(b-c)+e-a)))
}

// chance is numbers by chance, the same ones every time (Park and Miller,
// Random number generators: good ones are hard to find, 1988).
type chance struct {
	seed int64
}

// next is a number from 0 to 1.
func (c *chance) next() float64 {
	c.seed = c.seed * 16807 % 2147483647
	return float64(c.seed) / 2147483647
}

// smooth is x from 0 to 1 with no corner at either end.
func smooth(x float64) float64 { return x * x * (3 - 2*x) }

// semitones is the ratio of two notes n semitones apart.
func semitones(n float64) float64 { return math.Pow(2, n/12) }

// bent is x flattened as it nears 1, for the inside of a feedback.
func bent(x float64) float64 {
	x = min(max(x, -3), 3)
	return x * (27 + x*x) / (27 + 9*x*x)
}

// edgeOf is a filter's edge at hz as its integrators take it.
func edgeOf(hz, rate float64) float64 {
	return math.Tan(math.Pi * min(max(hz, 20), 0.45*rate) / rate)
}

// combGain keeps a sound added to its copy as loud as it was, on the whole,
// however much of the copy goes round again.
func combGain(back float64) float64 { return 0.5 * math.Sqrt(1-back*back) }
