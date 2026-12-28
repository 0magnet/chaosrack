package dynamics

import "math"

// namedFlowsCircuits are two circuits in no set.
var namedFlowsCircuits = []*NamedFlow{
	{
		Key: "anishchenko", Label: "Anishchenko-Astakhov", Family: FamilyCircuit,
		Constants: []FlowConstant{{"m", "m", 1.2, 0.84, 1.6, 0.005}, {"g", "g", 0.5, 0.35, 0.65, 0.002}},
		Equations: [4]string{"m*x + y - x*z", "-x", "-g*z + g*max(x, 0)*x", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0])*x + y - x*z, -x, -float64(k[1])*z + float64(k[1])*math.Max(x, 0)*x, 0
		},
		Start: [4]float32{0.401, -0.537, 2.24}, Step: 0.03, Pose: [3]float64{-29, 34, 0},
		Source: "Anishchenko and others, Nonlinear Dynamics of Chaotic and Stochastic Systems (2007); as in Meier", Check: FlowCheckSecond,
	},
	{
		Key: "cellneural", Label: "Cellular Neural Network", Family: FamilyCircuit,
		Constants: []FlowConstant{{"d", "d", 1.24, 0.87, 1.6, 0.005}, {"b", "b", 3.21, 2.2, 4.2, 0.01}, {"c", "c", 1.1, 0.77, 1.4, 0.002}, {"a", "a", 4.4, 3.1, 5.7, 0.01}},
		Equations: [4]string{"-x + d*0.5*(abs(x + 1) - abs(x - 1)) - b*(0.5*(abs(y + 1) - abs(y - 1) + abs(z + 1) - abs(z - 1)))", "-y - b*0.5*(abs(x + 1) - abs(x - 1)) + c*0.5*(abs(y + 1) - abs(y - 1)) - a*0.5*(abs(z + 1) - abs(z - 1))", "-z - b*0.5*(abs(x + 1) - abs(x - 1)) + a*0.5*(abs(y + 1) - abs(y - 1)) + 0.5*(abs(z + 1) - abs(z - 1))", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			fx, fy, fz := cellOutput(x), cellOutput(y), cellOutput(z)
			d, b, c, a := float64(k[0]), float64(k[1]), float64(k[2]), float64(k[3])
			return d*fx - x - b*(fy+fz), c*fy - y - b*fx - a*fz, fz - z - b*fx + a*fy, 0
		},
		Start: [4]float32{-0.452, -0.196, 0.281}, Step: 0.01, Pose: [3]float64{-69, 0, 0},
		Source: "Arena, Caponetto, Fortuna, Porto, IJBC 8 (1998) 1527; as in Meier", Check: FlowCheckSecond,
	},
}

// cellOutput is a cell's output, its state held between -1 and 1.
func cellOutput(v float64) float64 { return 0.5 * (math.Abs(v+1) - math.Abs(v-1)) }
