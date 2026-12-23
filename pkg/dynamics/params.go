package dynamics

import (
	"fmt"
	"sort"
	"strings"
)

// The tunable constants of the systems, as data.
//
// These rows were in pkg/attractor, in a file tagged js && wasm, which is the
// only reason a host could not read them: nothing in a range and a default
// needs a browser. They describe pointers that already live here — LorenzR is
// in lorenz.go — so the table had been separated from the variables it
// describes by a build tag and a package boundary, and the one thing that
// could not be done without a browser was the one thing worth doing from a
// test: set a constant, integrate, and look at what changed.
//
// The panel still builds its knobs from these; see paramdefs_js.go, which now
// reads this table instead of restating it. There is one list.

// Param is a tunable constant: what to call it, where it lives, and the range
// a control may move it over.
type Param struct {
	ID    string // "lorenz-r", the id the panel, permalink and MIDI map use
	Label string // "ρ", what is printed under the knob
	Value *float32
	Def   float32
	Min   float32
	Max   float32
	Step  float32
}

// params is the registry, keyed by mode.
var params = map[string][]Param{
	// The systems that integrate through the shared RK4 loop, and the maps:
	// their rows were the front end's until a rack without a page had to
	// turn them too.
	"lu": {
		{"lu-dt", "dt", &LuDT, 0.005, 0.001, 0.02, 0.001},
		{"lu-a", "a", &LuA, 36, 1, 50, 0.1},
		{"lu-b", "b", &LuB, 3, 0.1, 10, 0.1},
		{"lu-c", "c", &LuC, 20, 1, 40, 0.1},
	},
	"newtonleipnik": {
		{"nl-dt", "dt", &NlDT, 0.005, 0.001, 0.02, 0.001},
		{"nl-a", "a", &NlA, 0.4, 0.1, 1, 0.01},
		{"nl-b", "b", &NlB, 0.175, 0.01, 0.5, 0.01},
	},
	"hyperrossler": {
		{"hyperrossler-dt", "dt", &HyperDT, 0.001, 0.0002, 0.005, 0.0002},
		{"hyperrossler-a", "a", &HyperA, 0.25, 0.01, 0.5, 0.01},
		{"hyperrossler-b", "b", &HyperB, 3.0, 0.1, 6, 0.1},
		{"hyperrossler-c", "c", &HyperC, 0.5, 0.05, 2, 0.01},
		{"hyperrossler-d", "d", &HyperD, 0.05, 0.01, 0.5, 0.01},
	},
	"sprotta": {
		{"sprotta-dt", "dt", &SprottADT, 0.01, 0.0001, 0.02, 0.0001},
	},
	// Every map reseeds on a parameter edit: an orbit is only meaningful for
	// the parameters that produced it.
	"henon": {
		{"henon-a", "a", &HenonA, 1.4, 0.1, 1.45, 0.001},
		{"henon-b", "b", &HenonB, 0.3, 0.01, 0.4, 0.001},
	},
	"ikeda": {
		{"ikeda-u", "u", &IkedaU, 0.9, 0.5, 1.0, 0.001},
	},
	"clifford": {
		{"clifford-a", "a", &CliffordA, -1.4, -3, 3, 0.01},
		{"clifford-b", "b", &CliffordB, 1.6, -3, 3, 0.01},
		{"clifford-c", "c", &CliffordC, 1.0, -3, 3, 0.01},
		{"clifford-d", "d", &CliffordD, 0.7, -3, 3, 0.01},
	},
	"dejong": {
		{"dejong-a", "a", &DejongA, 1.641, -3, 3, 0.01},
		{"dejong-b", "b", &DejongB, 1.902, -3, 3, 0.01},
		{"dejong-c", "c", &DejongC, 0.316, -3, 3, 0.01},
		{"dejong-d", "d", &DejongD, 1.525, -3, 3, 0.01},
	},
	"mira": {
		{"mira-mu", "μ", &MiraMu, -0.496, -1, 1, 0.001},
		{"mira-a", "a", &MiraA, 0.008, 0, 0.1, 0.001},
		{"mira-b", "b", &MiraB, 0.05, 0, 1, 0.001},
	},
	"tinkerbell": {
		{"tinkerbell-a", "a", &TinkA, 0.9, -1, 1, 0.001},
		{"tinkerbell-b", "b", &TinkB, -0.6013, -1, 1, 0.001},
		{"tinkerbell-c", "c", &TinkC, 2.0, -3, 3, 0.01},
		{"tinkerbell-d", "d", &TinkD, 0.5, -1, 1, 0.001},
	},
	"hopalong": {
		{"hopalong-a", "a", &HopA, -30, -200, 200, 0.1},
		{"hopalong-b", "b", &HopB, 2, -20, 20, 0.01},
		{"hopalong-c", "c", &HopC, -40, -200, 200, 0.1},
	},
	"standardmap": {
		{"standardmap-k", "K", &StdK, 0.971635, 0, 6, 0.001},
	},
	"lorenz": {
		{"lorenz-dt", "dt", &LorenzDT, 0.005, 0.001, 0.05, 0.001},
		{"lorenz-s", "σ", &LorenzS, 10.0, 1, 30, 0.1},
		{"lorenz-r", "ρ", &LorenzR, 28.0, 1, 60, 0.1},
		{"lorenz-b", "β", &LorenzB, 2.7, 0.1, 10, 0.1},
	},
	"rossler": {
		{"rossler-dt", "dt", &RosslerDT, 0.005, 0.001, 0.05, 0.001},
		{"rossler-a", "a", &RosslerA, 0.2, 0.01, 1, 0.01},
		{"rossler-b", "b", &RosslerB, 0.2, 0.01, 1, 0.01},
		{"rossler-c", "c", &RosslerC, 5.7, 1, 20, 0.1},
	},
	"chua": {
		{"chua-dt", "dt", &ChuaDT, 0.005, 0.001, 0.05, 0.001},
		{"chua-alpha", "α", &ChuaAlpha, 15.6, 5, 30, 0.1},
		{"chua-beta", "β", &ChuaBeta, 28.0, 10, 50, 0.1},
		{"chua-m0", "m0", &ChuaM0, -1.143, -2, 0, 0.001},
		{"chua-m1", "m1", &ChuaM1, -0.714, -2, 0, 0.001},
	},
	"aizawa": {
		{"aizawa-dt", "dt", &AizawaDT, 0.0052, 0.001, 0.02, 0.0001},
		{"aizawa-a", "a", &AizawaA, 0.95, 0.1, 2, 0.01},
		{"aizawa-b", "b", &AizawaB, 0.7, 0.1, 2, 0.01},
		{"aizawa-c", "c", &AizawaC, 0.6, 0.1, 2, 0.01},
		{"aizawa-d", "d", &AizawaD, 3.5, 0.1, 8, 0.01},
		{"aizawa-e", "e", &AizawaE, 0.25, 0.01, 1, 0.01},
		{"aizawa-f", "f", &AizawaF, 0.1, 0, 1, 0.01},
	},
	"sprott": {
		{"sprott-dt", "dt", &SprottDT, 0.04, 0.001, 0.05, 0.001},
		{"sprott-a", "a", &SprottA, 1.6, 0.1, 5, 0.01},
		{"sprott-b", "b", &SprottB, 1.85, 0.1, 5, 0.01},
	},
	"thomas": {
		{"thomas-dt", "dt", &ThomasDT, 0.05, 0.001, 0.1, 0.001},
		{"thomas-b", "b", &ThomasB, 0.185, 0.01, 1.0, 0.001},
	},
	"halvorsen": {
		{"halvorsen-dt", "dt", &HalvorsenDT, 0.003, 0.001, 0.05, 0.001},
		{"halvorsen-a", "a", &HalvorsenA, 1.4, 0.1, 5, 0.01},
	},
	"chen": {
		{"chen-dt", "dt", &ChenDT, 0.0005, 0.0001, 0.005, 0.0001},
		{"chen-a", "a", &ChenA, 35.0, 10, 50, 0.1},
		{"chen-b", "b", &ChenB, 3.0, 0.1, 10, 0.1},
		{"chen-c", "c", &ChenC, 28.0, 10, 40, 0.1},
	},
	"dadras": {
		{"dadras-dt", "dt", &DadrasDT, 0.005, 0.001, 0.05, 0.001},
		{"dadras-p", "p", &DadrasP, 3.0, 0.1, 10, 0.1},
		{"dadras-q", "q", &DadrasQ, 2.7, 0.1, 10, 0.1},
		{"dadras-r", "r", &DadrasR, 1.7, 0.1, 10, 0.1},
		{"dadras-s", "s", &DadrasS, 2.0, 0.1, 10, 0.1},
		{"dadras-e", "e", &DadrasE, 9.0, 0.1, 20, 0.1},
	},
	"rabinovich": {
		{"rab-dt", "dt", &RabDT, 0.001, 0.0001, 0.01, 0.0001},
		{"rab-alpha", "α", &RabAlpha, 1.1, 0.01, 2, 0.01},
		{"rab-gamma", "γ", &RabGamma, 0.87, 0.01, 1, 0.01},
	},
	"burkeshaw": {
		{"burke-dt", "dt", &BurkeDT, 0.005, 0.001, 0.05, 0.001},
		{"burke-s", "S", &BurkeS, 10.0, 1, 20, 0.1},
		{"burke-v", "V", &BurkeV, 4.272, 1, 10, 0.001},
	},
	"arneodo": {
		{"arneodo-dt", "dt", &ArneodoDT, 0.005, 0.001, 0.02, 0.001},
		{"arneodo-a", "a", &ArneodoA, -5.5, -10, 0, 0.1},
		{"arneodo-b", "b", &ArneodoB, 3.5, 0.1, 10, 0.1},
		{"arneodo-d", "d", &ArneodoD, -1.0, -5, 0, 0.1},
	},
	"chenlee": {
		{"chenlee-dt", "dt", &ChenLeeDT, 0.002, 0.0005, 0.004, 0.0005},
		{"chenlee-a", "a", &ChenLeeA, 5.0, 0.1, 10, 0.1},
		{"chenlee-b", "b", &ChenLeeB, -10.0, -20, -0.1, 0.1},
		{"chenlee-c", "c", &ChenLeeC, -0.38, -2, 0, 0.01},
		{"chenlee-d", "d", &ChenLeeD, 3.0, 0.5, 10, 0.1},
	},
	"dequanli": {
		{"dequan-dt", "dt", &DequanDT, 0.0001, 0.00002, 0.0002, 0.00001},
		{"dequan-a", "a", &DequanA, 40.0, 10, 60, 0.1},
		{"dequan-b", "b", &DequanB, 1.833, 0.1, 5, 0.001},
		{"dequan-c", "c", &DequanC, 0.16, 0.01, 1, 0.01},
		{"dequan-d", "d", &DequanD, 0.65, 0.1, 2, 0.01},
		{"dequan-e", "e", &DequanE, 55.0, 10, 80, 0.1},
		{"dequan-f", "f", &DequanF, 20.0, 5, 30, 0.1},
	},
	"threescroll": {
		{"tscroll-dt", "dt", &ThreeScrollDT, 0.0008, 0.0001, 0.001, 0.0001},
		{"tscroll-a", "a", &ThreeScrollA, 40.0, 10, 60, 0.1},
		{"tscroll-b", "b", &ThreeScrollB, 0.833, 0.1, 3, 0.001},
		{"tscroll-c", "c", &ThreeScrollC, 0.6, 0.01, 2, 0.01},
		{"tscroll-d", "d", &ThreeScrollD, 0.65, 0.1, 2, 0.01},
		{"tscroll-e", "e", &ThreeScrollE, 20.0, 5, 30, 0.1},
	},
	"wangsun": {
		{"wangsun-dt", "dt", &WangSunDT, 0.01, 0.002, 0.03, 0.001},
		{"wangsun-a", "a", &WangSunA, 0.2, -1, 1, 0.01},
		{"wangsun-b", "b", &WangSunB, -0.01, -1, 1, 0.01},
		{"wangsun-c", "c", &WangSunC, 1, -1, 1, 0.01},
		{"wangsun-d", "d", &WangSunD, -0.4, -2, 1, 0.01},
		{"wangsun-e", "e", &WangSunE, -1, -3, 0, 0.01},
		{"wangsun-f", "f", &WangSunF, -1, -3, 0, 0.01},
	},
	"lorenzmod2": {
		{"lmod2-dt", "dt", &LorenzMod2DT, 0.002, 0.0005, 0.005, 0.0005},
		{"lmod2-a", "a", &LorenzMod2A, 0.9, 0.1, 3, 0.01},
		{"lmod2-b", "b", &LorenzMod2B, 5.0, 0.5, 10, 0.1},
		{"lmod2-c", "c", &LorenzMod2C, 9.9, 1, 20, 0.1},
		{"lmod2-d", "d", &LorenzMod2D, 1.0, 0, 5, 0.1},
	},
	"simone": {
		{"simone-dt", "dt", &SimoneDT, 0.005, 0.001, 0.02, 0.001},
		{"simone-a", "a", &SimoneA, 5.4, 0.1, 6, 0.01},
		{"simone-b", "b", &SimoneB, 2.4, 0.1, 6, 0.01},
		{"simone-s", "s", &SimoneS, 2.0, 0.5, 5, 0.1},
	},
}

// Params are the tunable constants of one mode, in panel order, and for a
// flow its INTG position after them (integrator.go).
func Params(mode string) []Param {
	ps := params[mode]
	if HasFlow(mode) {
		ps = append(ps[:len(ps):len(ps)], integratorParam(mode))
		ps = append(ps, steerParams(mode)...)
	}
	return ps
}

// Constants are a mode's constants and its step, without the INTG, HOLD and LOOP
// Params adds after them: what a bifurcation sweeps and a modulation routes
// to, which a switch between two integrators or a hold on the flow is not.
func Constants(mode string) []Param { return params[mode] }

// ParamModes lists the modes that have tunable constants, in stable order.
func ParamModes() []string {
	out := make([]string, 0, len(params))
	for k := range params {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ParamByID finds a parameter by the id a control addresses it with.
func ParamByID(id string) (Param, bool) {
	if mode, ok := SteerParam(id); ok {
		for _, p := range steerParams(mode) {
			if p.ID == id {
				return p, true
			}
		}
	}
	if mode, ok := strings.CutSuffix(id, IntegratorSuffix); ok && HasFlow(mode) {
		return integratorParam(mode), true
	}
	for _, ps := range params {
		for _, p := range ps {
			if p.ID == id {
				return p, true
			}
		}
	}
	return Param{}, false
}

// SetParam moves a parameter the way a knob would, refusing a value the knob
// could not have produced.
//
// Clamping silently would make a test that sets rho to 600 pass while
// measuring rho=60, which is a worse answer than an error: the caller asked
// for something the instrument cannot do and should be told so.
func SetParam(id string, v float32) error {
	p, ok := ParamByID(id)
	if !ok {
		return fmt.Errorf("no parameter %q", id)
	}
	if v < p.Min || v > p.Max {
		return fmt.Errorf("%s = %g is outside %g..%g", id, v, p.Min, p.Max)
	}
	if mode, ok := SteerParam(id); ok && v != p.Def && HoldRefusal(mode) != "" {
		return fmt.Errorf("%s: %s", id, HoldRefusal(mode))
	}
	*p.Value = v
	return nil
}

// ResetParams puts every parameter back to its default, so a test that moved
// one does not leave it moved for the next.
func ResetParams() {
	for _, ps := range params {
		for _, p := range ps {
			*p.Value = p.Def
		}
	}
	SetIntegrator(RK4Integrator) // every flow's INTG position, which no row of the table holds
	for _, k := range steerKnobsOf {
		k.hold, k.loop = 0, 1
	}
}
