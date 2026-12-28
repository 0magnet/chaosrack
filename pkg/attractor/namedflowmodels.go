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
