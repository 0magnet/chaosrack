package attractor

import "github.com/0magnet/chaosrack/pkg/dynamics"

// namedFlowModels are the models of dynamics.NamedFlows, in its order.
func namedFlowModels() []Model {
	var out []Model
	for _, f := range dynamics.NamedFlows {
		constants := make(map[string]float32, len(f.Constants))
		for _, c := range f.Constants {
			constants[c.Name] = c.Value
		}
		m := Model{
			Key: f.Key, Label: f.Label, Class: ClassFlow3D,
			Opens:     opens(f.Pose[0], f.Pose[1], f.Pose[2], 2, 8),
			Equations: builtinEq{f.EquationsDrawn(), constants, f.Equations[3] != "", f.Step},
		}
		if f.Equations[3] != "" {
			m.Class = ClassFlow4D
		}
		out = append(out, m)
	}
	return out
}

// namedMapModels are the models of dynamics.NamedMaps, in its order.
func namedMapModels() []Model {
	var out []Model
	for i, m := range dynamics.NamedMaps {
		constants := make(map[string]float32, len(m.Constants))
		for _, c := range m.Constants {
			constants[c.Name] = c.Value
		}
		eq := [4]string{m.Equations[0], m.Equations[1], m.Equations[2], ""}
		if eq[2] == "" {
			eq[2] = "0"
		}
		out = append(out, Model{
			Key: m.Key, Label: m.Label, Class: ClassMap,
			Opens:     opens(0, 0, 0, i%2, 8),
			Equations: builtinEq{eq, constants, false, 0.005},
		})
	}
	return out
}

// modelPointFractal is the Chaos Game, which has no equations to type: its next
// step is taken by dice.
var modelPointFractal = Model{Key: dynamics.PointFractalKey, Label: "Chaos Game", Class: ClassMap, Opens: opens(0, 0, 0, 1, 8)}

// solidMap is whether key is a map whose figure has a depth.
func solidMap(key string) bool {
	m := dynamics.NamedMapFor(key)
	return key == dynamics.SymmetricIconKey || key == dynamics.SymmetricQuiltKey || m != nil && m.Equations[2] != ""
}

// The maps of Symmetry in Chaos have a setting to choose where others have
// equations to type.
var (
	modelSymmetricIcon  = Model{Key: dynamics.SymmetricIconKey, Label: "Symmetric Icons", Class: ClassMap, Opens: opens(0, 0, 0, 0, 8)}
	modelSymmetricQuilt = Model{Key: dynamics.SymmetricQuiltKey, Label: "Symmetric Quilts", Class: ClassMap, Opens: opens(0, 0, 0, 1, 8)}
)
