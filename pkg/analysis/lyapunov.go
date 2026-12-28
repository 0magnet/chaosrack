package analysis

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// The largest Lyapunov exponent — how fast two nearby trajectories separate,
// which is the number that says whether what is on screen is actually chaotic.
//
// This lived in chaos_test.go, where it guarded the mode defaults against
// settling into periodic windows, and was never shown to anyone. It is the
// same estimator; it is only in a file the app can also reach now, so the
// measurement the test suite trusts is the measurement the panel displays.
// There is deliberately one implementation: a readout that agreed with the
// tests only by coincidence would be worse than none.
//
// Method: two-trajectory renormalization. Integrate a reference and a copy
// perturbed by d0, let them run for a fixed interval, take ln(separation/d0),
// pull the copy back to d0 along the separation, repeat, average. Positive λ
// is chaos (nearby states diverge, prediction has a horizon); λ ≈ 0 is
// periodic or quasi-periodic; negative is a sink.
//
// Untagged so both the native tests and the js build use it.

// lyapDefaultD0 is the perturbation size: above float32 round-off, far below
// the scale of any attractor here, so the separation grows in the linear
// regime rather than folding around the attractor before it is measured.
const lyapDefaultD0 = 1e-4

// lyapunovPauseSteps is how many advances go by between two calls of pause.
const lyapunovPauseSteps = 256

// LyapunovResult carries the estimate with enough context to say what it
// means. Verdict is the plain-language reading — the point of showing this at
// all is that "0.906" means nothing to most people and "chaotic" does.
type LyapunovResult struct {
	Lambda  float64 // largest exponent, per unit time (flows) or per iterate (maps)
	Verdict string  // "chaotic" | "periodic" | "converging" | "diverged"
	PerStep bool    // true when Lambda is per iterate rather than per time unit
	OK      bool    // false when the system could not be measured at all
}

// Classify turns an exponent into the reading. The thresholds are not
// arbitrary: the estimator's own noise floor on a periodic orbit is around
// 1e-3 (a closed orbit's neighbors neither separate nor converge, and what is
// left is round-off), so anything inside that band is "not measurably
// exponential" rather than "exactly zero".
func Classify(lam float64) string {
	switch {
	case math.IsNaN(lam) || math.IsInf(lam, 0):
		return "diverged"
	case lam > 5e-3:
		return "chaotic"
	case lam < -5e-3:
		return "converging"
	default:
		return "periodic"
	}
}

// lyapunovStep is the general estimator over an arbitrary state advance. Both
// the flow and map forms below are this function with a different step: a flow
// advances by dt, a map advances by one iterate, and the only difference to the
// arithmetic is what "per unit" means in the answer.
//
// n is how many advances make one renormalization interval, and intervals is
// how many of those to average over.
//
// step writes the advanced state into dst rather than returning a new slice,
// and dst is never src. A measurement is two trajectories over two thousand
// intervals of a hundred steps — better than four hundred thousand advances —
// and returning a fresh three-element slice from each was four hundred
// thousand allocations for an answer that is one float64. Measured in the
// browser, the readout took 296ms and blocked the main thread for all of it,
// a quarter of a second after every model change.
//
// pause, when not nil, is called now and then between two advances, for a
// caller that shares the constants with another (dynamics.ParamSet).
func lyapunovStep(step func(dst, src []float64), ic []float64, transient, n, intervals int, pause func()) float64 {
	if n < 1 || intervals < 1 || len(ic) == 0 {
		return math.NaN()
	}
	if pause != nil {
		advance, done := step, 0
		step = func(dst, src []float64) {
			done++
			if done%lyapunovPauseSteps == 0 {
				pause()
			}
			advance(dst, src)
		}
	}
	s := append([]float64(nil), ic...)
	next := make([]float64, len(ic))
	advance := func(cur []float64) []float64 {
		step(next, cur)
		cur, next = next, cur // the old state is the next call's scratch
		return cur
	}
	for range transient {
		s = advance(s)
		if !finiteSlice(s) {
			return math.NaN()
		}
	}
	p := append([]float64(nil), s...)
	p[0] += lyapDefaultD0
	pNext := make([]float64, len(ic))
	advanceP := func(cur []float64) []float64 {
		step(pNext, cur)
		cur, pNext = pNext, cur
		return cur
	}

	var sum float64
	var count int
	for range intervals {
		for range n {
			s = advance(s)
			p = advanceP(p)
		}
		if !finiteSlice(s) || !finiteSlice(p) {
			return math.NaN()
		}
		var d2 float64
		for i := range s {
			d := p[i] - s[i]
			d2 += d * d
		}
		d := math.Sqrt(d2)
		if d <= 0 || math.IsNaN(d) || math.IsInf(d, 0) {
			return math.NaN()
		}
		sum += math.Log(d / lyapDefaultD0)
		count++
		// Pull the copy back to d0 along the separation, keeping the direction
		// it has grown into — that direction converges on the most unstable
		// one, which is what makes this the LARGEST exponent and not just some
		// exponent.
		sc := lyapDefaultD0 / d
		for i := range p {
			p[i] = s[i] + (p[i]-s[i])*sc
		}
	}
	if count == 0 {
		return math.NaN()
	}
	return sum / float64(count)
}

func finiteSlice(v []float64) bool {
	for _, x := range v {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return false
		}
	}
	return true
}

// LyapunovForMap estimates the exponent of a registered discrete map, per
// ITERATE — a map has no dt, so per-time would be meaningless.
func LyapunovForMap(key string) LyapunovResult { return lyapunovMap(key, nil) }

func lyapunovMap(key string, pause func()) LyapunovResult {
	m, ok := dynamics.MapFor(key)
	if !ok {
		return LyapunovResult{Verdict: "unknown", PerStep: true}
	}
	step, ic := m.Step, m.IC
	adv := func(dst, s []float64) {
		dst[0], dst[1], dst[2] = step(s[0], s[1], s[2])
	}
	// One iterate per interval: for a map the natural unit IS the iterate, and
	// renormalizing every step keeps the separation firmly in the linear
	// regime, where a chaotic map would otherwise saturate across the whole
	// attractor within a few dozen steps and report a floor instead of a rate.
	lam := lyapunovStep(adv, []float64{ic[0], ic[1], ic[2]}, 20000, 1, 20000, pause)
	return LyapunovResult{
		Lambda:  lam,
		Verdict: Classify(lam),
		PerStep: true,
		OK:      !math.IsNaN(lam) && !math.IsInf(lam, 0),
	}
}

// LyapunovForFlow estimates the exponent of a registered flow, per unit time,
// integrating the way the flow registry does.
func LyapunovForFlow(key string) LyapunovResult { return lyapunovFlow(key, nil) }

func lyapunovFlow(key string, pause func()) LyapunovResult {
	dt, f, ok := dynamics.FlowFor(key)
	if !ok {
		return LyapunovResult{Verdict: "unknown"}
	}
	if dt <= 0 {
		return LyapunovResult{Verdict: "unknown"}
	}
	// Integrate the way THE APP is integrating it: by the integrator in force
	// (dynamics.SetIntegrator). Measuring an RK4 system with Euler at its own
	// timestep measures a different system — Sprott M reads λ≈0.0005 that way
	// and would be labeled "periodic" on screen while visibly filling an
	// attractor.
	euler := dynamics.UsingEuler()
	adv := func(dst, s []float64) {
		if euler {
			dx, dy, dz := f(s[0], s[1], s[2])
			dst[0], dst[1], dst[2] = s[0]+dt*dx, s[1]+dt*dy, s[2]+dt*dz
			return
		}
		dst[0], dst[1], dst[2] = dynamics.RK4(f, dt, s[0], s[1], s[2])
	}
	ic := dynamics.InitCondFor(key)
	// One time unit per renormalization, as the guard test uses.
	n := max(int(1.0/dt+0.5), 1)
	lam := lyapunovStep(adv, []float64{float64(ic[0]), float64(ic[1]), float64(ic[2])},
		int(200.0/dt), n, 2000, pause)
	return LyapunovResult{
		Lambda:  lam,
		Verdict: Classify(lam),
		OK:      !math.IsNaN(lam) && !math.IsInf(lam, 0),
	}
}

// LyapunovForFlow4 handles the flows with a hidden fourth state (the
// hyper-Rössler, and the equation engine when a w term is in use). They are a
// separate registry rather than a special case, and they matter here for a
// reason beyond completeness: a HYPERchaotic system has more than one positive
// exponent, and projecting it to three dimensions would measure the wrong
// object. The seed is w0, the on-attractor value — not the running renderer's
// w, which outside a browser is zero, and the hyper-Rössler diverges from
// there.
func LyapunovForFlow4(key string) LyapunovResult { return lyapunovFlow4(key, nil) }

func lyapunovFlow4(key string, pause func()) LyapunovResult {
	s, ok := dynamics.FlowFor4(key)
	if !ok {
		return LyapunovResult{Verdict: "unknown"}
	}
	dt := s.Dt()
	if dt <= 0 {
		return LyapunovResult{Verdict: "unknown"}
	}
	// The fifth number is the time, the same for both copies.
	adv := func(dst, v []float64) {
		out := s.StepAt([4]float64{v[0], v[1], v[2], v[3]}, v[4], dt)
		dst[0], dst[1], dst[2], dst[3], dst[4] = out[0], out[1], out[2], out[3], v[4]+dt
	}
	ic := dynamics.InitCondFor(key)
	n := max(int(1.0/dt+0.5), 1)
	lam := lyapunovStep(adv,
		[]float64{float64(ic[0]), float64(ic[1]), float64(ic[2]), s.W0, 0},
		int(200.0/dt), n, 2000, pause)
	return LyapunovResult{
		Lambda:  lam,
		Verdict: Classify(lam),
		OK:      !math.IsNaN(lam) && !math.IsInf(lam, 0),
	}
}

// LyapunovFor measures whichever kind the mode is, or reports that the mode is
// not a dynamical system at all — a polyhedron has no exponent, and saying so
// is better than printing a number for it.
func LyapunovFor(mode string) LyapunovResult { return LyapunovPausing(mode, nil) }

// LyapunovPausing is LyapunovFor, with pause called now and then between two
// steps: a measurement runs up to half a second, and holds up whoever else
// wants the constants meanwhile.
func LyapunovPausing(mode string, pause func()) LyapunovResult {
	// 4-D before 3-D: a native 4-D system is also reachable through the 3-D
	// lookup (the registry lifts and projects), and measuring the projection
	// would measure a system that does not exist.
	if dynamics.Registered4(mode) {
		return lyapunovFlow4(mode, pause)
	}
	switch {
	case dynamics.IsMap(mode):
		if m, _ := dynamics.MapFor(mode); m.Diced {
			return LyapunovResult{Verdict: "n/a"}
		}
		return lyapunovMap(mode, pause)
	case dynamics.HasFlow(mode):
		return lyapunovFlow(mode, pause)
	}
	return LyapunovResult{Verdict: "n/a"}
}
