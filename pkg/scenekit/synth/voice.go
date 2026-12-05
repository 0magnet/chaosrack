package synth

import "math"

// voice is one note sounding.
type voice struct {
	pitch, vel float64
	held       int // samples until the note is let go
	age        int
	phase      []float64
	amp, fenv  envelope
	ic1, ic2   float64 // the filter's state
	noise      uint32
	t          float64 // seconds since the note began
	// What control works out every controlEvery samples: each oscillator's
	// phase step and the filter's coefficients.
	ctl           int
	inc           []float64
	k, a1, a2, a3 float64
}

func (v *voice) begin(p *Patch, pitch, vel float64, held int) {
	v.pitch, v.vel, v.held, v.age, v.t = pitch, vel, held, 0, 0
	if len(v.phase) != len(p.Osc) {
		v.phase = make([]float64, len(p.Osc))
	}
	for i := range v.phase {
		v.phase[i] = 0
	}
	v.amp.begin()
	v.fenv.begin()
	v.ic1, v.ic2, v.ctl = 0, 0, 0
	// The same noise each time a note at this pitch begins, so a render is
	// the same every time.
	v.noise = 2463534242 ^ uint32(pitch*977) //nolint:gosec // a seed: wrapping is fine
}

func (v *voice) done() bool { return v.amp.stage == stageIdle }

// next is the voice's next sample.
func (v *voice) next(p *Patch, rate int) float64 {
	dt := 1 / float64(rate)
	if v.held > 0 {
		v.held--
		if v.held == 0 {
			v.amp.release()
			v.fenv.release()
		}
	}
	v.age++
	if v.ctl <= 0 {
		v.control(p, rate)
		v.ctl = controlEvery
	}
	v.ctl--
	var x float64
	for i, o := range p.Osc {
		inc := v.inc[i]
		x += o.Level * v.osc(o.Wave, v.phase[i], inc)
		v.phase[i] += inc
		v.phase[i] -= math.Floor(v.phase[i])
	}
	if p.Filter.Mode != FilterOff {
		x = v.filter(p.Filter.Mode, x)
	}
	a := v.amp.next(p.Amp, dt)
	v.fenv.next(p.FilterEnv, dt)
	v.t += dt
	return x * a * v.vel
}

// controlEvery is how many samples the pitch and the filter's cutoff are
// held between updates: they move far slower than the sound itself.
const controlEvery = 32

// control works out each oscillator's step and the filter's coefficients
// for the next controlEvery samples.
func (v *voice) control(p *Patch, rate int) {
	pitch := v.pitch
	if p.Sweep != 0 && p.SweepTime > 0 {
		pitch += p.Sweep * math.Exp(-v.t/p.SweepTime*4)
	}
	if len(v.inc) != len(p.Osc) {
		v.inc = make([]float64, len(p.Osc))
	}
	for i, o := range p.Osc {
		v.inc[i] = 440 * math.Pow(2, (pitch+o.Semitones-69)/12) / float64(rate)
	}
	fl := p.Filter
	if fl.Mode == FilterOff {
		return
	}
	fc := fl.Cutoff
	if fc <= 0 {
		fc = 1000
	}
	fc *= math.Pow(2, fl.Env*v.fenv.level+fl.KeyTrack*(v.pitch-60)/12)
	fc = min(max(fc, 20), float64(rate)*0.45)
	g := math.Tan(math.Pi * fc / float64(rate))
	v.k = 2 - 2*min(max(fl.Resonance, 0), 0.98)
	v.a1 = 1 / (1 + g*(g+v.k))
	v.a2 = g * v.a1
	v.a3 = g * v.a2
}

// osc is wave w at phase ph, advancing inc a sample; the saw and the square
// are band-limited with polyBLEP, so high notes do not alias.
func (v *voice) osc(w Wave, ph, inc float64) float64 {
	switch w {
	case Saw:
		return 2*ph - 1 - blep(ph, inc)
	case Square:
		s := 1.0
		if ph >= 0.5 {
			s = -1
		}
		return s + blep(ph, inc) - blep(math.Mod(ph+0.5, 1), inc)
	case Triangle:
		return 1 - 4*math.Abs(ph-0.5)
	case Noise:
		v.noise ^= v.noise << 13
		v.noise ^= v.noise >> 17
		v.noise ^= v.noise << 5
		return float64(v.noise)/float64(math.MaxUint32)*2 - 1
	}
	return math.Sin(2 * math.Pi * ph)
}

// blep is the polyBLEP correction near a step at phase 0.
func blep(t, dt float64) float64 {
	switch {
	case dt <= 0:
		return 0
	case t < dt:
		t /= dt
		return t + t - t*t - 1
	case t > 1-dt:
		t = (t - 1) / dt
		return t*t + t + t + 1
	}
	return 0
}

// filter is a topology-preserving state variable filter (Zavalishin, "The
// Art of VA Filter Design", ch. 5), stable as its cutoff moves.
func (v *voice) filter(mode FilterMode, x float64) float64 {
	v3 := x - v.ic2
	v1 := v.a1*v.ic1 + v.a2*v3
	v2 := v.ic2 + v.a2*v.ic1 + v.a3*v3
	v.ic1 = 2*v1 - v.ic1
	v.ic2 = 2*v2 - v.ic2
	switch mode {
	case HighPass:
		return x - v.k*v1 - v2
	case BandPass:
		return v1
	}
	return v2
}

// The stages of an envelope.
const (
	stageIdle = iota
	stageAttack
	stageDecay
	stageSustain
	stageRelease
)

type envelope struct {
	stage int
	level float64
}

func (e *envelope) begin() { e.stage = stageAttack }

func (e *envelope) release() {
	if e.stage != stageIdle {
		e.stage = stageRelease
	}
}

// next moves the envelope on dt seconds along adsr and returns its level.
func (e *envelope) next(adsr ADSR, dt float64) float64 {
	switch e.stage {
	case stageAttack:
		if adsr.A <= 0 {
			e.level = 1
		} else {
			e.level += dt / adsr.A
		}
		if e.level >= 1 {
			e.level, e.stage = 1, stageDecay
		}
	case stageDecay:
		if adsr.D <= 0 {
			e.level = adsr.S
		} else {
			e.level -= dt / adsr.D * (1 - adsr.S)
		}
		if e.level <= adsr.S {
			e.level, e.stage = adsr.S, stageSustain
		}
		if e.level <= 0 {
			e.stage = stageIdle
		}
	case stageSustain:
		e.level = adsr.S
		if e.level <= 0 {
			e.stage = stageIdle
		}
	case stageRelease:
		if adsr.R <= 0 {
			e.level = 0
		} else {
			e.level -= dt / adsr.R
		}
		if e.level <= 0 {
			e.level, e.stage = 0, stageIdle
		}
	}
	return e.level
}

// room is a Schroeder reverb: four combs in parallel, then two allpasses,
// each side tuned a little apart for width.
type room struct {
	combs [2][4]delayLine
	alls  [2][2]delayLine
	lp    [2][4]float64
}

type delayLine struct {
	buf []float32
	pos int
}

func newRoom(rate int) *room {
	rm := &room{}
	combs := [4]float64{0.0297, 0.0371, 0.0411, 0.0437}
	alls := [2]float64{0.005, 0.0017}
	for side := range 2 {
		spread := 1 + 0.023*float64(side)
		for i, s := range combs {
			rm.combs[side][i].buf = make([]float32, int(s*spread*float64(rate)))
		}
		for i, s := range alls {
			rm.alls[side][i].buf = make([]float32, int(s*spread*float64(rate)))
		}
	}
	return rm
}

func (rm *room) run(l, r []float32, size, mix float64) {
	fb := float32(0.7 + 0.28*min(max(size, 0), 1))
	m := float32(mix)
	for side, buf := range [][]float32{l, r} {
		for i, x := range buf {
			var wet float32
			for c := range rm.combs[side] {
				d := &rm.combs[side][c]
				y := d.buf[d.pos]
				// A gentle low pass in the loop, so the tail darkens.
				rm.lp[side][c] = 0.8*float64(y) + 0.2*rm.lp[side][c]
				d.buf[d.pos] = x*0.25 + float32(rm.lp[side][c])*fb
				d.pos++
				if d.pos == len(d.buf) {
					d.pos = 0
				}
				wet += y
			}
			for a := range rm.alls[side] {
				d := &rm.alls[side][a]
				y := d.buf[d.pos]
				d.buf[d.pos] = wet + y*0.5
				d.pos++
				if d.pos == len(d.buf) {
					d.pos = 0
				}
				wet = y - wet*0.5
			}
			buf[i] = x + wet*m
		}
	}
}
