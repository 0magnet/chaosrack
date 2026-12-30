package attractor

import (
	"strings"
	"sync"

	"github.com/0magnet/chaosrack/pkg/basin"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/fieldcode"
)

// knobMapSystem is a flow or a map that the Knob Map has, and how it is followed.
type knobMapSystem struct {
	key, name, ring string
	// constants are the ends of the ids of its constants, those that change it most
	// first: the first is across the map and the second up it as it opens.
	constants string
	// step is the time of a step, 0 for a map. A setting is followed for the time
	// rest first and count then, in steps of a map.
	step, rest, count float64
}

// knobMapSystems are in the order of FLOW, whose numbers links carry: one added
// later goes at the end.
var knobMapSystems = []knobMapSystem{
	{"lorenz", "Lorenz", "lorz", "r s b", 0.01, 30, 100},
	{"rossler", "Rossler", "ross", "c a b", 0.03, 150, 500},
	{"chua", "Chua", "chua", "alpha beta m0 m1", 0.02, 60, 200},
	{"chen", "Chen", "chen", "c a b", 0.0025, 10, 40},
	{"lu", "Lü", "lü", "c a b", 0.0025, 10, 40},
	{"dadras", "Dadras", "dadr", "p q r s e", 0.01, 40, 150},
	{"aizawa", "Aizawa", "aizw", "a c b d e f", 0.02, 100, 300},
	{"burkeshaw", "Burke-Shaw", "burk", "s v", 0.005, 15, 60},
	{"rabinovich", "Rabinovich-Fabrikant", "rabi", "alpha gamma", 0.01, 50, 200},
	{"newtonleipnik", "Newton-Leipnik", "leip", "b a", 0.04, 200, 600},
	{"chenlee", "Chen-Lee", "chle", "a b c d", 0.008, 60, 200},
	{"arneodo", "Arneodo", "arne", "a b d", 0.02, 80, 250},
	{"ueda", "Ueda Oscillator", "ueda", "b k", 0.02, 80, 250},
	{"windmi", "WINDMI", "wind", "b a", 0.05, 200, 800},
	{"colpitts", "Colpitts Oscillator", "colp", "g Q k", 0.02, 80, 250},
	{"willamowski", "Willamowski-Rössler", "chem", "a c d b k", 0.004, 20, 60},
	{"gissinger", "Field Reversals", "fiel", "mu g nu", 0.05, 300, 1000},
	{"henon", "Henon", "hén", "a b", 0, 800, 3200},
	{"clifford", "Clifford", "clif", "a b c d", 0, 800, 3200},
	{"dejong", "Peter de Jong", "jong", "a b c d", 0, 800, 3200},
	{"tinkerbell", "Tinkerbell", "tink", "a b c d", 0, 800, 3200},
	{"mira", "Gumowski-Mira", "mira", "mu a b", 0, 800, 3200},
	{"lozi", "Lozi Map", "lozi", "a b", 0, 800, 3200},
	{"svensson", "Svensson", "sven", "a b c d", 0, 800, 3200},
	{"burgersmap", "Burgers Map", "burg", "a b", 0, 800, 3200},
	{"duffingmap", "Duffing Map", "duff", "a b", 0, 800, 3200},
	{"coupledlogistic", "Coupled Logistic Maps", "coup", "r epsilon", 0, 800, 3200},
}

// knobMapCode is a system's equations compiled, its constants in the order of X and Y
// and where it starts.
type knobMapCode struct {
	system     knobMapSystem
	constants  []dynamics.Param
	names      []string // the constants' in the equations
	code, bare *fieldcode.Code
	start      basin.State
}

// knobMapCodes are those of knobMapSystems, each compiled when it is first asked for.
var knobMapCodes = func() (out []func() *knobMapCode) {
	for _, s := range knobMapSystems {
		out = append(out, sync.OnceValue(s.compile))
	}
	return out
}()

// compile makes the code, from the equations the Equation module shows.
func (s knobMapSystem) compile() *knobMapCode {
	c := &knobMapCode{system: s}
	equations := knobMapModel(s.key).Equations
	c.constants = s.params()
	for _, p := range c.constants {
		for _, name := range equationNames(p.Label) {
			if _, there := equations.params[name]; there {
				c.names = append(c.names, name)
				break
			}
		}
	}
	names := c.names
	var values []string
	for name := range equations.params {
		values = append(values, name)
	}
	if len(names) != len(c.constants) || len(values) != len(names) {
		panic("knob map: " + s.key + "'s equations have other constants than its knobs") // TestKnobMapSystems
	}
	var err error
	if c.code, err = fieldcode.Compile(equations.eq, names, true); err == nil {
		c.bare, err = fieldcode.Compile(equations.eq, names, false)
	}
	if err != nil {
		panic("knob map: " + s.key + ": " + err.Error()) // the same test
	}
	if m, ok := dynamics.MapFor(s.key); ok {
		c.start = basin.State{m.IC[0], m.IC[1], m.IC[2]}
		return c
	}
	at := dynamics.InitCondFor(s.key)
	c.start = basin.State{float64(at[0]), float64(at[1]), float64(at[2])}
	if f, ok := dynamics.FlowFor4(s.key); ok && c.code.Moves(3) {
		c.start[3] = f.W0
	}
	return c
}

// params are the system's constants but for the time of a step, those of the list
// first.
func (s knobMapSystem) params() (out []dynamics.Param) {
	var rest []dynamics.Param
	for _, p := range dynamics.Constants(s.key) {
		if p.Label != "dt" {
			rest = append(rest, p)
		}
	}
	for _, name := range strings.Fields(s.constants) {
		for i, p := range rest {
			if strings.HasSuffix(p.ID, "-"+name) {
				out, rest = append(out, p), append(rest[:i:i], rest[i+1:]...)
				break
			}
		}
	}
	return append(out, rest...)
}

// knobMapNames are the systems' names.
var knobMapNames, knobMapRings = func() (names, rings []string) {
	for _, s := range knobMapSystems {
		names, rings = append(names, s.name), append(rings, s.ring)
	}
	return names, rings
}()

// knobMapModel is ModelOf, as a variable: the Knob Map is itself one of the models
// that ModelOf looks among.
var knobMapModel func(key string) *Model

var _ = func() bool {
	knobMapModel = ModelOf
	return true
}()
