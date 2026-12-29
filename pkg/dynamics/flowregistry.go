package dynamics

import (
	"maps"
	"math"
	"sort"
	"sync"
	"sync/atomic"
)

// Flow-derivative registry: one place that knows each flow mode's vector
// field, so anything that wants to integrate the SAME system the renderer
// draws (Model Out's FLOW sonification, and eventually others) reads it from
// here instead of duplicating equations that could drift.
//
// Sources, in priority order:
//   - flowSystems: the classic bespoke-loop modes register their deriv here
//     (each classic file defines its deriv ONCE and both its render loop and
//     this registry use it).
//   - integrate3D capture: the shared RK4 loop stashes the (dt, deriv) it was
//     last called with, which covers every integrate3D mode (Sprott B–S,
//     Rabinovich, Lü, …) with zero per-mode wiring.
//
// Modes in neither (4D equation modes with w/t state, parametric curves,
// geometry) simply aren't flows here — callers fall back to trail scanning.

// Deriv is a 3-D vector field.
type Deriv func(x, y, z float64) (float64, float64, float64)

type flowSys struct {
	dt func() float64 // the mode's BASE dt (live: reads the param var)
	f  Deriv
}

var flowSystems = map[string]flowSys{}

// classicSys is the native-float32 form of a classic system, used by the ONE
// shared render loop (generateClassic) — no float64 round-trips in the hot
// path. What measures or plays a system reads flowSystems.
type classicSys struct {
	dt *float32
	f  func(x, y, z float32) (float32, float32, float32)
}

var classicSystems = map[string]classicSys{}

// registerFlow adds a classic system to BOTH registries: its float32 form for
// the render loop, and f in double precision for all that measures or plays it,
// where float32's rounding would make a loop look like chaos. dt is captured by
// pointer so param edits are live.
func registerFlow(mode string, dt *float32, drawn func(x, y, z float32) (float32, float32, float32), f Deriv) {
	classicSystems[mode] = classicSys{dt: dt, f: drawn}
	registerFlow64(mode, dt, f)
}

// registerFlow64 adds a system whose field is already double precision — the
// ones that integrate through the shared RK4 loop rather than a bespoke
// float32 render loop. They go into flowSystems only: there is no float32
// form to put in classicSystems, which is the point of them.
//
// Before this existed those systems reached the registry only through the
// integrate3D capture below, which is refreshed by the RENDER LOOP — so they
// were registered only while being drawn, and a run with no browser saw an
// empty registry where the Sprott catalog should have been.
func registerFlow64(mode string, dt *float32, f Deriv) {
	flowSystems[mode] = flowSys{
		dt: func() float64 { return float64(*dt) },
		f:  f,
	}
}

// integrate3D capture — refreshed every frame the shared RK4 loop runs.
var (
	flowCapMode string
	flowCapDT   float64
	flowCapF    Deriv
)

// flowFor returns the vector field + dt for a mode, if it is a known 3D flow.
func flowFor(mode string) (flowSys, bool) {
	if s, ok := flowSystems[mode]; ok {
		return s, true
	}
	if mode != "" && mode == flowCapMode && flowCapF != nil {
		dt := flowCapDT
		return flowSys{dt: func() float64 { return dt }, f: flowCapF}, true
	}
	return flowSys{}, false
}

// ── 4D flows ──────────────────────────────────────────────────────────────
// The general form: (x,y,z,w) → derivatives. 3D systems are the w≡0 special
// case, so FlowFor4 is the ONE lookup every trajectory consumer (Model Out
// FLOW, the ring beam, the chaos guard) goes through — 4D equation modes
// (hyperrossler, custom) stopped being second-class citizens here.

// Deriv4 is a 4-D vector field: (x,y,z,w) to its derivatives.
type Deriv4 func(x, y, z, W float64) (dx, dy, dz, dw float64)

// Deriv4T is a 4-D vector field that also depends on time.
type Deriv4T func(x, y, z, W, t float64) (dx, dy, dz, dw float64)

// FlowSys4 is a registered four-dimensional flow: its vector field, its step,
// and the hidden fourth state the renderer carries between frames.
type FlowSys4 struct {
	Dt func() float64 // the mode's BASE dt (live: reads the param var)
	F  Deriv4
	// FT is F for a caller that keeps its trajectory's own time, or nil for a
	// flow that does not read it (At, StepAt).
	FT   Deriv4T
	W    func() float64  // current hidden 4th state (seed for a new integrator)
	SetW func(W float64) // write the hidden state back (beam → scan continuity)
	// Scale is the display scale applied to the (x,y,z) projection when the
	// renderer stores vertices (hyperrossler shrinks its huge natural extent);
	// beam-style consumers writing vertBuf directly must apply it too.
	Scale float32
	// W0 is the on-attractor SEED for the hidden state, as distinct from w,
	// which is wherever the running renderer has got to. A consumer starting
	// a fresh trajectory needs the seed: outside the browser w is still zero,
	// and the hyper-Rossler diverges from there.
	W0 float64
	// Round is how far the fourth state goes to be back where it began, for one
	// that is a drive's phase, and 0 for any other.
	Round float64
	// Settle is how long the flow takes from its start to its full size, for one
	// whose usual transient (DefaultTrajectory) is not enough.
	Settle float64
	// Interpreted marks equation-engine systems (AST evaluation, ~10× the
	// per-step cost of a compiled deriv) so consumers pick the right budget.
	Interpreted bool
	// Euler says the flow is being stepped by forward Euler rather than RK4.
	// The integrator is part of the system the app actually runs — measuring
	// an Euler-stepped mode with RK4 (or the reverse) reports a different
	// system — so anything reproducing a mode's dynamics has to know which it
	// is. FlowFor4 fills it in from the integrator in force (integrator.go);
	// what a registration says is not read.
	Euler bool
	// Steer holds the flow on one of its loops, and is nil for a flow running
	// free (FlowSteered4). StepAt nudges; F, FT and At are the flow's own.
	Steer *Steer
	run   *HoldRun // the caller's, for Steer
	// Own fills in the fields that keep scratch, for each caller of FlowFor4
	// its own: the scene and the speaker step a typed flow at once.
	Own func(s *FlowSys4)
}

// At is the field at state v and time t.
func (s FlowSys4) At(v [4]float64, t float64) (dx, dy, dz, dw float64) {
	if s.FT != nil {
		return s.FT(v[0], v[1], v[2], v[3], t)
	}
	return s.F(v[0], v[1], v[2], v[3])
}

// Rounded is the fourth state w within its Round, where it has one.
func (s FlowSys4) Rounded(w float64) float64 {
	if s.Round != 0 && math.Abs(w) >= s.Round {
		return math.Mod(w, s.Round)
	}
	return w
}

// StepAt is state v one step of dt on from time t, by the integrator the flow
// is marked with.
func (s FlowSys4) StepAt(v [4]float64, t, dt float64) [4]float64 {
	v = s.stepOn(v, t, dt)
	v[3] = s.Rounded(v[3])
	return v
}

func (s FlowSys4) stepOn(v [4]float64, t, dt float64) [4]float64 {
	if s.Steer != nil {
		return s.Steer.stepAt(s.run, s.F, v, dt)
	}
	if s.Euler {
		dx, dy, dz, dw := s.At(v, t)
		return [4]float64{v[0] + dt*dx, v[1] + dt*dy, v[2] + dt*dz, v[3] + dt*dw}
	}
	if s.FT == nil {
		return RK4x4(s.F, dt, v)
	}
	// RK4's four stages are at the step's start, its middle twice and its end.
	at, stage := [4]float64{t, t + dt/2, t + dt/2, t + dt}, 0
	return RK4x4(func(x, y, z, w float64) (float64, float64, float64, float64) {
		stage++
		return s.FT(x, y, z, w, at[stage-1])
	}, dt, v)
}

// WithRun is s keeping its place on the loop in r, for a caller that steps
// more than one point of a held flow.
func (s FlowSys4) WithRun(r *HoldRun) FlowSys4 {
	s.run = r
	return s
}

// A published map is never written again: Custom's system changes while the
// speaker and the scene look flows up from goroutines of their own.
var (
	flowSystems4Now atomic.Pointer[map[string]FlowSys4]
	flowSystems4Mu  sync.Mutex // held by whoever publishes the next
)

// flowSystems4 is the registry now, to be read and not written.
func flowSystems4() map[string]FlowSys4 {
	if m := flowSystems4Now.Load(); m != nil {
		return *m
	}
	return nil
}

// RegisterFlow4 records a mode's four-dimensional flow, filling in the
// defaults a system that has no hidden state leaves out.
func RegisterFlow4(mode string, s FlowSys4) {
	if s.Scale == 0 {
		s.Scale = 1
	}
	if s.W == nil {
		s.W = func() float64 { return 0 }
	}
	if s.SetW == nil {
		s.SetW = func(float64) {}
	}
	flowSystems4Edit(func(m map[string]FlowSys4) { m[mode] = s })
}

// flowSystems4Edit publishes a changed copy of the registry.
func flowSystems4Edit(edit func(map[string]FlowSys4)) {
	flowSystems4Mu.Lock()
	defer flowSystems4Mu.Unlock()
	m := maps.Clone(flowSystems4())
	if m == nil {
		m = map[string]FlowSys4{}
	}
	edit(m)
	flowSystems4Now.Store(&m)
}

// FlowFor4 returns the 4D form of a mode's flow: native 4D systems first,
// then any 3D flow (registered or integrate3D-captured) lifted with dw≡0.
func FlowFor4(mode string) (FlowSys4, bool) {
	if s, ok := flowSystems4()[mode]; ok {
		s.Euler = UsingEuler()
		if s.Own != nil {
			s.Own(&s)
		}
		return s, true
	}
	if s3, ok := flowFor(mode); ok {
		return FlowSys4{
			Euler: UsingEuler(),
			Dt:    s3.dt,
			F: func(x, y, z, _ float64) (float64, float64, float64, float64) {
				dx, dy, dz := s3.f(x, y, z)
				return dx, dy, dz, 0
			},
			W:     func() float64 { return 0 },
			SetW:  func(float64) {},
			Scale: 1,
		}, true
	}
	return FlowSys4{}, false
}

// InitCond seeds each mode's integrator (modes not listed use the
// generic fallback in resetAttractorState / defaultInitCond). Lives untagged
// with the registry so the native chaos test starts from the SAME state the
// app does.
var InitCond = map[string][3]float32{
	"chua":        {0.1, 0.0, 0.0},
	"rabinovich":  {-1.0, 0.0, 0.5},
	"burkeshaw":   {0.6, 0.0, 0.0},
	"chen":        {-3.0, 2.0, 20.0},
	"sprott":      {2, 0, 0},
	"thomas":      {1.0, 0.0, 0.0},
	"halvorsen":   {-1.48, -1.51, 2.04},
	"arneodo":     {0.1, 0, 0},
	"chenlee":     {1, 1, 1},
	"dequanli":    {0.349, 0, -0.16},
	"threescroll": {-0.29, -0.25, -0.59},
	"wangsun":     {0.5, 0.5, 0.5},
	"lorenzmod2":  {-2.636, 1.841, 6.629}, // on the attractor: from (5,5,5) its transient is long
}

// defaultInitCond is the fallback for modes without an InitCond row
// (must match resetAttractorState's else branch).
var defaultInitCond = [3]float32{0.1, 0.5, -0.6}

// InitCondFor is the initial condition a mode starts from.
func InitCondFor(mode string) [3]float32 {
	if ic, ok := InitCond[mode]; ok {
		return ic
	}
	return defaultInitCond
}

func init() {
	registerFlow("lorenz", &LorenzDT, lorenzDeriv[float32], lorenzDeriv[float64])
	registerFlow("rossler", &RosslerDT, rosslerDeriv[float32], rosslerDeriv[float64])
	registerFlow("chua", &ChuaDT, chuaDeriv[float32], chuaDeriv[float64])
	registerFlow("aizawa", &AizawaDT, aizawaDeriv[float32], aizawaDeriv[float64])
	registerFlow("sprott", &SprottDT, sprottDeriv[float32], sprottDeriv[float64])
	registerFlow("thomas", &ThomasDT, thomasDeriv[float32], thomasDeriv[float64])
	registerFlow("halvorsen", &HalvorsenDT, halvorsenDeriv[float32], halvorsenDeriv[float64])
	registerFlow("chen", &ChenDT, chenDeriv[float32], chenDeriv[float64])
	registerFlow("dadras", &DadrasDT, dadrasDeriv[float32], dadrasDeriv[float64])
	registerFlow("burkeshaw", &BurkeDT, burkeShawDeriv[float32], burkeShawDeriv[float64])
	registerFlow("arneodo", &ArneodoDT, arneodoDeriv[float32], arneodoDeriv[float64])
	registerFlow("chenlee", &ChenLeeDT, chenLeeDeriv[float32], chenLeeDeriv[float64])
	registerFlow("dequanli", &DequanDT, dequanDeriv[float32], dequanDeriv[float64])
	registerFlow("threescroll", &ThreeScrollDT, threeScrollDeriv[float32], threeScrollDeriv[float64])
	registerFlow("wangsun", &WangSunDT, wangSunDeriv[float32], wangSunDeriv[float64])
	registerFlow("lorenzmod2", &LorenzMod2DT, lorenzMod2Deriv[float32], lorenzMod2Deriv[float64])
	registerFlow("simone", &SimoneDT, simoneDeriv[float32], simoneDeriv[float64])
}

// Capture records the vector field the shared RK4 loop was last called with.
//
// A function rather than three exported variables, because it is one fact
// written atomically: the mode, its timestep and its field describe each
// other, and a caller that set two of the three would leave FlowFor handing
// out one system's equations at another's timestep.
//
// It exists because the integrating loop lives with the renderer — it writes
// into the vertex buffer as it goes — while the registry lives here. Every
// mode that goes through that loop (Sprott B–S, Rabinovich, Lü and the rest)
// therefore has no static entry, and this is how they become lookup-able
// without a per-mode registration each.
func Capture(mode string, dt float64, f Deriv) {
	flowCapMode, flowCapDT, flowCapF = mode, dt, f
}

// FlowFor is the vector field and timestep for a mode, if it has one.
func FlowFor(mode string) (dt float64, f Deriv, ok bool) {
	s, got := flowFor(mode)
	if !got {
		return 0, nil, false
	}
	return s.dt(), s.f, true
}

// The registries are not exported, and the accessors below are the reason.
//
// A map is a poor public surface: it invites a caller to write into it from
// anywhere, it hands out the zero value for a key that is not there instead
// of saying so, and — here — its element types have unexported fields, so an
// exported map of them could be ranged over and not much else. Each of these
// answers one question and says whether it could.

// IsClassic reports whether a mode's render loop steps forward Euler with a
// bespoke float32 field, rather than going through the shared RK4 loop.
//
// The distinction is not cosmetic and it is not an implementation detail: the
// integrator is part of the system the app actually runs. Measuring an
// Euler-stepped mode with RK4 measures a different system — Sprott M reads
// λ≈0.0005 that way and would be labeled periodic while visibly filling an
// attractor.
func IsClassic(mode string) bool {
	_, ok := classicSystems[mode]
	return ok
}

// Classic is a classic system's native float32 form: the timestep BY POINTER,
// so a knob turning the parameter is seen by the next step, and the field.
func Classic(mode string) (dt *float32, f func(x, y, z float32) (float32, float32, float32), ok bool) {
	s, got := classicSystems[mode]
	if !got {
		return nil, nil, false
	}
	return s.dt, s.f, true
}

// Registered4 reports whether a mode has its own 4-D entry, as opposed to a
// 3-D one that FlowFor4 would lift with dw = 0.
func Registered4(mode string) bool {
	_, ok := flowSystems4()[mode]
	return ok
}

// Unregister4 removes a 4-D system.
//
// It exists for the custom equation mode, which is whichever system the user
// last typed: when the expression stops being a flow — an iterated map, or a
// parse error — leaving the old one registered would have Model Out and the
// ring beam quietly playing the previous equation.
func Unregister4(mode string) {
	flowSystems4Edit(func(m map[string]FlowSys4) { delete(m, mode) })
}

// ClassicKeys is every classic system, sorted — the ones whose render loop
// steps forward Euler with a bespoke float32 field.
func ClassicKeys() []string {
	out := make([]string, 0, len(classicSystems))
	for k := range classicSystems {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
