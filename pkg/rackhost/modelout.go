package rackhost

import (
	"math"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/audiosrc"
	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// modelVoice is Model Out: the model as a signal generator, its x, y and z
// the outputs an analog computer solving the same equations would have, run
// at audio rate. The page's (attractor's sonify_js.go), ported. A parametric
// curve plays by its drawn trail, and a solid by the beam (modelRound).
// A figure with a waveform of its own (attractor.CycledFigure) plays that, here
// and there.
//
// SPD is integrator steps a sample, in semitones: 0 is one step a sample and
// every 12 up twice as fast. LVL is the level. Each output is centered and
// scaled to its own swing (audiosrc.ModelScale). A flow drawn in other
// coordinates than its state plays its state (dynamics.SignalsFor).
type modelVoice struct {
	params *dynamics.ParamSet // the rack's constants, which it runs at

	want         string // the model chosen
	cell         int    // the cell of the Grid it is of, or -1
	splice       attractor.ModelOutSplice
	speed, level float64 // SPD as steps a sample, LVL as 0..1

	mode       string // the model the state was seeded for
	x, y, z, w float64
	t          float64 // the state's own time, for a flow that reads it
	px, py, pz float64 // the state a step ago, to interpolate between
	acc        float64 // fractional steps owed
	scale      audiosrc.ModelScale
	hold       dynamics.HoldRun // its place on the loop of a held flow

	pair   attractor.CoupledVoice // the Coupled Pair's
	cycle  beampath.Cycle         // the waveform of model cycled, a figure that has its own
	cycled string
	phase  float64 // where on it, or on the trail, 0 to 1
	round  modelRound
	beamAt attractor.BeamPlace
}

// modelRound is what the drawn figure of a model without equations gives the
// voice (beam.go): the circuit of its beam, or its trail as one period.
type modelRound struct {
	key   string
	beam  attractor.BeamCircuit
	trail [][3]float64
}

// coupledKey is the Coupled Pair, whose two flows Model Out plays by the side
// of each other.
const coupledKey = "coupled"

// cycles reports whether the chosen model has a waveform of its own.
func (v *modelVoice) cycles() bool {
	return v.cycled != "" && v.cycled == v.want && len(v.cycle.Places) > 0
}

// plays reports whether the chosen model has equations or a waveform to play.
func (v *modelVoice) plays() (known bool) {
	if v.cycles() || v.want == coupledKey || v.rounds() {
		return true
	}
	v.params.Use(func() { _, known = dynamics.FlowFor4(v.want) })
	return known
}

// rounds reports whether the chosen model is played by its drawing.
func (v *modelVoice) rounds() bool {
	return v.round.key != "" && v.round.key == v.want && (v.round.beam.Sounds() || len(v.round.trail) > 1)
}

// render fills out[c][:n] with n samples of x, y and z, with no step where what
// is played changes.
func (v *modelVoice) render(out *[3][]float32, n int) {
	v.play(out, n)
	v.splice.Join(v.want+" "+strconv.Itoa(v.cell), out, n, sampleRate)
}

// play is render before the join: silence for a model with no equations.
func (v *modelVoice) play(out *[3][]float32, n int) {
	for c := range out {
		if cap(out[c]) < n {
			out[c] = make([]float32, n)
		}
		out[c] = out[c][:n]
	}
	if v.want == coupledKey {
		v.mode = ""
		v.pair.Render(out, n, v.speed, v.level, sampleRate)
		return
	}
	if v.rounds() {
		if v.round.beam.Sounds() {
			v.beamAt.Play(out, v.round.beam, attractor.BeamSpeed*v.speed/sampleRate, v.level)
			return
		}
		v.phase = attractor.TrailPlay(out, v.round.trail, v.phase, v.speed, sampleRate)
		v.scale.Scale(out, n, v.level, sampleRate)
		return
	}
	if v.cycles() {
		v.phase = attractor.CyclePlay(out, v.cycle, v.phase, v.speed, v.level, sampleRate)
		return
	}
	played := false
	v.params.Use(func() {
		var sys dynamics.FlowSys4
		if sys, played = dynamics.FlowSteered4(v.want, &v.hold); played {
			v.flow(out, n, sys)
		}
	})
	if !played {
		for c := range out {
			clear(out[c])
		}
		return
	}
	v.scale.Scale(out, n, v.level, sampleRate)
}

// modelYieldSamples is how many samples are made between two chances for
// another rack, or this one's scene, to have the constants.
const modelYieldSamples = 64

// flow integrates the model's own equations, speed steps a sample.
func (v *modelVoice) flow(out *[3][]float32, n int, sys dynamics.FlowSys4) {
	reseed := func() {
		ic := dynamics.InitCondFor(v.want)
		v.x, v.y, v.z = float64(ic[0]), float64(ic[1]), float64(ic[2])
		if v.x == 0 && v.y == 0 && v.z == 0 {
			v.x = 0.1 // not stranded at a fixed point
		}
		v.w = sys.W()
		v.t = 0
		v.px, v.py, v.pz = v.x, v.y, v.z
		v.acc = 0
		v.scale.Reset() // an escaped orbit's swing is not the new one's
	}
	if v.mode != v.want {
		v.mode = v.want
		reseed()
		v.scale.Reset()
	}
	signals, mapped := dynamics.SignalsFor(v.mode)
	dt := sys.Dt()
	const lim = 1e5
	for i := range n {
		if i%modelYieldSamples == modelYieldSamples-1 {
			v.params.Yield()
		}
		v.acc += v.speed
		for v.acc >= 1 {
			v.acc--
			v.px, v.py, v.pz = v.x, v.y, v.z
			if sys.Steer != nil {
				s := sys.StepAt([4]float64{v.x, v.y, v.z, v.w}, v.t, dt)
				v.x, v.y, v.z, v.w = s[0], s[1], s[2], s[3]
				v.t += dt
			} else {
				dx, dy, dz, dw := sys.At([4]float64{v.x, v.y, v.z, v.w}, v.t)
				v.t += dt
				v.x += dt * dx
				v.y += dt * dy
				v.z += dt * dz
				v.w = sys.Rounded(v.w + dt*dw)
			}
			if !(math.Abs(v.x) < lim && math.Abs(v.y) < lim && math.Abs(v.z) < lim && math.Abs(v.w) < lim) {
				reseed()
			}
		}
		t := v.acc // between the previous state and this one
		x, y, z := v.px+(v.x-v.px)*t, v.py+(v.y-v.py)*t, v.pz+(v.z-v.pz)*t
		if mapped {
			s := signals(x, y, z)
			x, y, z = s[0], s[1], s[2]
		}
		out[0][i], out[1][i], out[2][i] = float32(x), float32(y), float32(z)
	}
}
