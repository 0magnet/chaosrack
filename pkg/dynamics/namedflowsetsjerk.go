package dynamics

import "math"

// namedFlowsJerk are Sprott's jerk circuits and the HJ set.
var namedFlowsJerk = []*NamedFlow{
	{
		Key: "circuitabs", Label: "Absolute Jerk", Family: FamilyJerk, Set: "circuit", Ring: "abs",
		Constants: []FlowConstant{{"a", "a", 0.6, 0.54, 0.66, 0.0005}, {"b", "b", 1, 0.9, 1.1, 0.001}},
		Equations: [4]string{"y", "z", "-a*z - y - abs(x) + b", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, z, -float64(k[0])*z - y - math.Abs(x) + float64(k[1]), 0
		},
		Start: [4]float32{0.1, 0, 0}, Step: 0.03, Pose: [3]float64{0, 0, 0},
		Source: "Linz, Sprott, Phys. Lett. A 259 (1999) 240; as in Sprott's list of common chaotic systems", Check: FlowCheckSecond,
	},
	{
		Key: "circuitmax", Label: "Ramp Jerk", Family: FamilyJerk, Set: "circuit", Ring: "max",
		Constants: []FlowConstant{{"a", "a", 0.6, 0.42, 0.78, 0.002}, {"b", "b", 3, 2.1, 3.9, 0.01}},
		Equations: [4]string{"y", "z", "-a*z - y - b*(x + abs(x)) + 1", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, z, -float64(k[0])*z - y - float64(k[1])*(x+math.Abs(x)) + 1, 0
		},
		Start: [4]float32{0, 0, 0}, Step: 0.005, Pose: [3]float64{0, 0, 0},
		Source: "Sprott, Phys. Lett. A 266 (2000) 19", Check: FlowCheckRead,
	},
	{
		Key: "circuitsquare", Label: "Square Jerk", Family: FamilyJerk, Set: "circuit", Ring: "x²",
		Constants: []FlowConstant{{"a", "a", 0.6, 0.54, 0.78, 0.001}, {"b", "b", 0.58, 0.41, 0.638, 0.001}},
		Equations: [4]string{"y", "z", "-a*z - y + b*(x^2 - 1)", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, z, -float64(k[0])*z - y + float64(k[1])*(x*x-1), 0
		},
		Start: [4]float32{0.1, 0, 0}, Step: 0.05, Pose: [3]float64{0, 0, 0},
		Source: "Sprott, Phys. Lett. A 266 (2000) 19", Check: FlowCheckRead,
	},
	{
		Key: "circuitsignminus", Label: "Sign Jerk", Family: FamilyJerk, Set: "circuit", Ring: "−sgn",
		Constants: []FlowConstant{{"a", "a", 0.6, 0.54, 0.78, 0.001}, {"b", "b", 1.2, 0.84, 1.32, 0.002}, {"c", "c", 2, 1.4, 2.6, 0.005}},
		Equations: [4]string{"y", "z", "-a*z - y - b*x + c*tanh(100*x)", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, z, -float64(k[0])*z - y - float64(k[1])*x + float64(k[2])*math.Tanh(100*x), 0
		},
		Start: [4]float32{0.1, 0, 0}, Step: 0.003, Pose: [3]float64{0, 0, 0},
		Source: "Sprott, Phys. Lett. A 266 (2000) 19", Check: FlowCheckRead,
		Corrected: "The paper's sign function is a steep tanh curve here, which a fixed step can follow.",
	},
	{
		Key: "circuittanh", Label: "Tanh Jerk", Family: FamilyJerk, Set: "circuit", Ring: "tanh",
		Constants: []FlowConstant{{"a", "a", 0.6, 0.54, 0.78, 0.001}, {"b", "b", 2.2, 1.5, 2.42, 0.005}, {"c", "c", 2, 1.4, 2.2, 0.005}},
		Equations: [4]string{"y", "z", "-a*z - y - b*(x - c*tanh(x))", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, z, -float64(k[0])*z - y - float64(k[1])*(x-float64(k[2])*math.Tanh(x)), 0
		},
		Start: [4]float32{0.1, 0, 0}, Step: 0.05, Pose: [3]float64{0, 0, 0},
		Source: "Sprott, Phys. Lett. A 266 (2000) 19", Check: FlowCheckRead,
	},
	{
		Key: "circuitsine", Label: "Sine Jerk", Family: FamilyJerk, Set: "circuit", Ring: "sin",
		Constants: []FlowConstant{{"a", "a", 0.6, 0.4, 0.8, 0.005}, {"b", "b", 2.7, 1.5, 4, 0.01}},
		Equations: [4]string{"y", "z", "-a*z - y + b*sin(x)", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, z, -float64(k[0])*z - y + float64(k[1])*math.Sin(x), 0
		},
		Start: [4]float32{0.1, 0, 0}, Step: 0.05, Pose: [3]float64{0, 0, 0},
		Source: "Sprott, Phys. Lett. A 266 (2000) 19", Check: FlowCheckRead,
	},
	{
		Key: "diodejerk", Label: "Diode Jerk", Family: FamilyJerk, Set: "circuit", Ring: "diode",
		Constants: []FlowConstant{{"a", "a", 1, 0.7, 1.3, 0.002}, {"b", "b", 0.026, 0.018, 0.034, 0.0001}},
		Equations: [4]string{"y", "z", "-z - x - a*exp(y/b - 20.72)", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, z, -z - x - float64(k[0])*math.Exp(y/float64(k[1])-20.72), 0
		},
		Start: [4]float32{-0.0592, -0.744, -0.308}, Step: 0.01, Pose: [3]float64{-29, 34, 0},
		Source: "Sprott, IEEE Trans. Circuits Syst. II 58 (2011) 240", Check: FlowCheckRead,
	},
	{
		Key: "hj2", Label: "Sprott HJ2", Family: FamilyJerk, Set: "hj", Ring: "2",
		Constants: []FlowConstant{{"a", "a", 1.25, 0.99, 1.6, 0.002}, {"b", "b", 0.6, 0.42, 0.78, 0.002}, {"c", "c", 1, 0.7, 1.3, 0.002}},
		Equations: [4]string{"y", "z", "-a*tanh(100*x) - y - b*z - c", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, z, -float64(k[0])*math.Tanh(100*x) - y - float64(k[1])*z - float64(k[2]), 0
		},
		Start: [4]float32{1, 0, -1}, Step: 0.005, Pose: [3]float64{0, 0, 0},
		Source: "Li, Sprott, Xing, Phys. Lett. A 380 (2016) 1172", Check: FlowCheckRead,
		Corrected: "The paper's sign function is a steep tanh curve here, which a fixed step can follow.",
	},
	{
		Key: "hj3", Label: "Sprott HJ3", Family: FamilyJerk, Set: "hj", Ring: "3",
		Constants: []FlowConstant{{"a", "a", 1, 0.9, 1.3, 0.002}, {"b", "b", 0.6, 0.54, 0.78, 0.001}},
		Equations: [4]string{"abs(y) - a", "z", "x - y - b*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return math.Abs(y) - float64(k[0]), z, x - y - float64(k[1])*z, 0
		},
		Start: [4]float32{2, 0, -1}, Step: 0.01, Pose: [3]float64{0, 69, 0},
		Source: "Li, Sprott, Xing, Phys. Lett. A 380 (2016) 1172", Check: FlowCheckRead,
	},
	{
		Key: "hj4", Label: "Sprott HJ4", Family: FamilyJerk, Set: "hj", Ring: "4",
		Constants: []FlowConstant{{"a", "a", 0.2, 0.18, 0.26, 0.0005}, {"b", "b", 1.5, 1.4, 2, 0.002}},
		Equations: [4]string{"tanh(100*y)", "z", "-a*y - x - b*x*y - x*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return math.Tanh(100 * y), z, -float64(k[0])*y - x - float64(k[1])*x*y - x*z, 0
		},
		Start: [4]float32{3, 2, -1}, Step: 0.002, Pose: [3]float64{0, 69, 0},
		Source: "Li, Sprott, Xing, Phys. Lett. A 380 (2016) 1172", Check: FlowCheckRead,
		Corrected: "The paper's sign function is a steep tanh curve here, which a fixed step can follow.",
	},
	{
		Key: "hj5", Label: "Sprott HJ5", Family: FamilyJerk, Set: "hj", Ring: "5",
		Constants: []FlowConstant{{"a", "a", 1, 0.7, 1.3, 0.002}, {"b", "b", 0.6, 0.54, 0.78, 0.001}, {"c", "c", 2, 1.4, 2.6, 0.005}},
		Equations: [4]string{"abs(y) - a", "z", "abs(x) - y - b*z - c", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return math.Abs(y) - float64(k[0]), z, math.Abs(x) - y - float64(k[1])*z - float64(k[2]), 0
		},
		Start: [4]float32{2, 0, -1}, Step: 0.01, Pose: [3]float64{0, 69, 0},
		Source: "Li, Sprott, Xing, Phys. Lett. A 380 (2016) 1172", Check: FlowCheckRead,
	},
	{
		Key: "hj6", Label: "Sprott HJ6", Family: FamilyJerk, Set: "hj", Ring: "6",
		Constants: []FlowConstant{{"a", "a", 1, 0.7, 1.3, 0.002}, {"b", "b", 1.5, 1, 2, 0.005}, {"c", "c", 0.65, 0.45, 0.85, 0.002}, {"d", "d", 2, 1.4, 2.5, 0.005}},
		Equations: [4]string{"abs(y) - a", "z", "b*tanh(100*x) - y - c*z - d", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return math.Abs(y) - float64(k[0]), z, float64(k[1])*math.Tanh(100*x) - y - float64(k[2])*z - float64(k[3]), 0
		},
		Start: [4]float32{-2, 0, 1}, Step: 0.005, Pose: [3]float64{0, 69, 0},
		Source: "Li, Sprott, Xing, Phys. Lett. A 380 (2016) 1172", Check: FlowCheckRead,
		Corrected: "The paper's sign function is a steep tanh curve here, which a fixed step can follow.",
	},
	{
		Key: "hj7", Label: "Sprott HJ7", Family: FamilyJerk, Set: "hj", Ring: "7",
		Constants: []FlowConstant{{"a", "a", 2.1, 1.9, 2.31, 0.002}, {"b", "b", 0.54, 0.49, 0.594, 0.0005}, {"c", "c", 0.365, 0.33, 0.402, 0.0005}},
		Equations: [4]string{"tanh(100*y)", "z", "-z + a*y^2 - z^2 - b*abs(x) + c", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return math.Tanh(100 * y), z, -z + float64(k[0])*y*y - z*z - float64(k[1])*math.Abs(x) + float64(k[2]), 0
		},
		Start: [4]float32{3, -2, 2}, Step: 0.01, Pose: [3]float64{0, 69, 0},
		Source: "Li, Sprott, Xing, Phys. Lett. A 380 (2016) 1172", Check: FlowCheckRead,
		Corrected: "The paper's sign function is a steep tanh curve here, which a fixed step can follow.",
	},
	{
		Key: "hj8", Label: "Sprott HJ8", Family: FamilyJerk, Set: "hj", Ring: "8",
		Constants: []FlowConstant{{"a", "a", 0.4, 0.2, 0.6, 0.005}, {"b", "b", 3, 2, 4, 0.01}},
		Equations: [4]string{"tanh(100*y)", "z", "-b*y - a*z^2 + y*z + tanh(100*x)", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return math.Tanh(100 * y), z, -float64(k[1])*y - float64(k[0])*z*z + y*z + math.Tanh(100*x), 0
		},
		Start: [4]float32{1, -2, -1}, Step: 0.01, Pose: [3]float64{-29, 34, 0},
		Source: "Li, Sprott, Xing, Phys. Lett. A 380 (2016) 1172", Check: FlowCheckRead,
		Corrected: "The paper's two sign functions are steep tanh curves here, which a fixed step can follow.",
	},
}
