package dynamics

import "math"

// namedFlowsNear are Lorenz's relatives and the VB set.
var namedFlowsNear = []*NamedFlow{
	{
		Key: "tigan", Label: "Tigan", Family: FamilyQuadratic, Set: "near", Ring: "Tigan",
		Constants: []FlowConstant{{"a", "a", 2.1, 1.5, 2.7, 0.005}, {"c", "c", 30, 21, 39, 0.1}, {"b", "b", 0.6, 0.42, 0.78, 0.002}},
		Equations: [4]string{"a*(y - x)", "(c - a)*x - a*x*z", "-b*z + x*y", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0]) * (y - x), (float64(k[1])-float64(k[0]))*x - float64(k[0])*x*z, -float64(k[2])*z + x*y, 0
		},
		Start: [4]float32{-1.92, 1.47, 13.6}, Step: 0.01, Pose: [3]float64{0, 69, 0},
		Source: "Tigan, Opris, Chaos Solitons Fractals 36 (2008) 1315", Check: FlowCheckRead,
	},
	{
		Key: "liu", Label: "Liu", Family: FamilyQuadratic, Set: "near", Ring: "Liu",
		Constants: []FlowConstant{{"a", "a", 10, 7, 13, 0.02}, {"b", "b", 40, 28, 52, 0.1}, {"k", "k", 1, 0.7, 1.3, 0.002}, {"c", "c", 2.5, 1.8, 3.3, 0.005}, {"h", "h", 4, 2.8, 5.2, 0.01}},
		Equations: [4]string{"a*(y - x)", "b*x - k*x*z", "-c*z + h*x^2", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0]) * (y - x), float64(k[1])*x - float64(k[2])*x*z, -float64(k[3])*z + float64(k[4])*x*x, 0
		},
		Start: [4]float32{-2.23, -4.15, 48.7}, Step: 0.004, Pose: [3]float64{-69, 0, 0},
		Source: "Liu, Liu, Liu, Liu, Chaos Solitons Fractals 22 (2004) 1031; as in Lassoued and Boubaker", Check: FlowCheckSecond,
	},
	{
		Key: "zhouchen", Label: "Zhou-Chen", Family: FamilyQuadratic, Set: "near", Ring: "Zhou",
		Constants: []FlowConstant{{"a", "a", 2.97, 2.1, 3.9, 0.01}, {"b", "b", 0.15, 0.1, 0.2, 0.0005}, {"c", "c", -3, -3.9, -2.1, 0.01}, {"d", "d", 1, 0.7, 1.3, 0.002}, {"k", "k", -8.78, -11, -6.1, 0.02}},
		Equations: [4]string{"a*x + b*y + y*z", "c*y - x*z + d*y*z", "k*z - x*y", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0])*x + float64(k[1])*y + y*z, float64(k[2])*y - x*z + float64(k[3])*y*z, float64(k[4])*z - x*y, 0
		},
		Start: [4]float32{2.82, -0.311, -0.0241}, Step: 0.003, Pose: [3]float64{0, 0, 0},
		Source: "Zhou, Chen, IJBC 14 (2004) 1795; as in Meier", Check: FlowCheckSecond,
	},
	{
		Key: "act", Label: "Arneodo-Coullet-Tresser", Family: FamilyQuadratic, Set: "near", Ring: "ACT",
		Constants: []FlowConstant{{"a", "a", 1.8, 1.3, 2.3, 0.005}, {"m", "m", 0.02, 0.014, 0.026, 0.00005}, {"d", "d", 1.5, 1, 2, 0.005}, {"b", "b", -0.07, -0.091, -0.049, 0.0002}},
		Equations: [4]string{"a*(x - y)", "-4*a*y + x*z + m*x^3", "-d*a*z + x*y + b*z^2", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0]) * (x - y), -4*float64(k[0])*y + x*z + float64(k[1])*x*x*x, -float64(k[2])*float64(k[0])*z + x*y + float64(k[3])*z*z, 0
		},
		Start: [4]float32{2.16, 1.2, 2.84}, Step: 0.005, Pose: [3]float64{0, 0, 0},
		Source: "Arneodo, Coullet, Tresser, Phys. Lett. A 81 (1981) 197; as in Meier", Check: FlowCheckSecond,
	},
	{
		Key: "yuwang", Label: "Yu-Wang", Family: FamilyQuadratic, Set: "near", Ring: "exp",
		Constants: []FlowConstant{{"a", "a", 10, 7, 13, 0.02}, {"b", "b", 40, 28, 52, 0.1}, {"c", "c", 2, 1.4, 2.6, 0.005}, {"d", "d", 2.5, 1.8, 3.3, 0.005}},
		Equations: [4]string{"a*(y - x)", "b*x - c*x*z", "exp(x*y) - d*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0]) * (y - x), float64(k[1])*x - float64(k[2])*x*z, math.Exp(x*y) - float64(k[3])*z, 0
		},
		Start: [4]float32{-0.0208, -0.404, 19.5}, Step: 0.001, Pose: [3]float64{-69, 0, 0},
		Source: "Yu, Wang, Eng. Technol. Appl. Sci. Res. 2 (2012) 209", Check: FlowCheckRead,
	},
	{
		Key: "yuwang2", Label: "Yu-Wang Cosh", Family: FamilyQuadratic, Set: "near", Ring: "cosh",
		Constants: []FlowConstant{{"a", "a", 10, 7, 13, 0.02}, {"b", "b", 30, 21, 39, 0.1}, {"c", "c", 2, 1.4, 2.6, 0.005}, {"d", "d", 2.5, 1.8, 3.3, 0.005}},
		Equations: [4]string{"a*(y - x)", "b*x - c*x*z", "cosh(x*y) - d*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0]) * (y - x), float64(k[1])*x - float64(k[2])*x*z, math.Cosh(x*y) - float64(k[3])*z, 0
		},
		Start: [4]float32{-0.345, -0.606, 8.27}, Step: 0.002, Pose: [3]float64{0, 69, 0},
		Source: "Yu, Wang, Eng. Technol. Appl. Sci. Res. 3 (2013) 352", Check: FlowCheckRead,
	},
	{
		Key: "thinbutterfly", Label: "Thin Butterfly", Family: FamilyQuadratic, Set: "near", Ring: "thin",
		Constants: []FlowConstant{{"a", "a", 0.6, 0.42, 0.78, 0.002}, {"b", "b", 3, 2.1, 3.9, 0.01}},
		Equations: [4]string{"y + y*z", "-x*z + y*z", "-a*z - x*y + b", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y + y*z, -x*z + y*z, -float64(k[0])*z - x*y + float64(k[1]), 0
		},
		Start: [4]float32{1, -1, 1}, Step: 0.01, Pose: [3]float64{-29, 34, 0},
		Source: "Li, Sprott, IJBC 23 (2013) 1350199", Check: FlowCheckRead,
	},
	{
		Key: "fourwings", Label: "Four Wings", Family: FamilyQuadratic, Set: "near", Ring: "4wing",
		Constants: []FlowConstant{{"a", "a", 1, 0.7, 1.3, 0.002}, {"m", "m", 1, 0.7, 1.3, 0.002}, {"b", "b", 1, 0.7, 1.3, 0.002}},
		Equations: [4]string{"a*x + y + y*z", "-x*z + y*z", "-z - m*x*y + b", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0])*x + y + y*z, -x*z + y*z, -z - float64(k[1])*x*y + float64(k[2]), 0
		},
		Start: [4]float32{1, -1, 1}, Step: 0.01, Pose: [3]float64{-29, 34, 0},
		Source: "Li, Pehlivan, Sprott, Akgul, IEICE Electron. Express 12 (2015) 20141116", Check: FlowCheckRead,
	},
	{
		Key: "qichen", Label: "Qi-Chen", Family: FamilyQuadratic, Set: "near", Ring: "Qi 3D",
		Constants: []FlowConstant{{"a", "a", 38, 27, 49, 0.1}, {"b", "b", 2.667, 1.9, 3.5, 0.01}, {"c", "c", 80, 56, 104, 0.2}},
		Equations: [4]string{"a*(y - x) + y*z", "c*x + y - x*z", "x*y - b*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0])*(y-x) + y*z, float64(k[2])*x + y - x*z, x*y - float64(k[1])*z, 0
		},
		Start: [4]float32{23.2, 3.33, 85.1}, Step: 0.001, Pose: [3]float64{90, 0, 0},
		Source: "Qi, Chen, Du, Chen, Yuan, Physica A 352 (2005) 295; as in Meier", Check: FlowCheckSecond,
	},
	{
		Key: "luchen", Label: "Lü-Chen-Cheng", Family: FamilyQuadratic, Set: "near", Ring: "LüChen",
		Constants: []FlowConstant{{"a", "a", -10, -13, -7, 0.02}, {"b", "b", -4, -5.2, -2.8, 0.01}, {"c", "c", 18.1, 0, 23, 0.1}},
		Equations: [4]string{"-a*b/(a + b)*x - y*z + c", "a*y + x*z", "b*z + x*y", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			a, b := float64(k[0]), float64(k[1])
			return -a*b/(a+b)*x - y*z + float64(k[2]), a*y + x*z, b*z + x*y, 0
		},
		Start: [4]float32{-5.52, 2.5, 10.5}, Step: 0.004,
		Source: "Lü, Chen, Cheng, Int. J. Bifurcation Chaos 14 (2004) 1507; as in Meier and dysts", Check: FlowCheckSecond,
	},
	{
		Key: "dongwings", Label: "Dong Four-Wing", Family: FamilyQuadratic, Set: "near", Ring: "Dong",
		Constants: []FlowConstant{{"a", "a", 4, 2.8, 5.2, 0.01}, {"b", "b", 6, 4.2, 7.8, 0.02}, {"c", "c", 10, 7, 13, 0.02}, {"d", "d", 5, 3.5, 6.5, 0.01}, {"k", "k", 1, 0, 2, 0.01}},
		Equations: [4]string{"a*x - b*y*z", "x*z - c*y", "k*x - d*z + x*y", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0])*x - float64(k[1])*y*z, x*z - float64(k[2])*y, float64(k[4])*x - float64(k[3])*z + x*y, 0
		},
		Start: [4]float32{1, 1, 1}, Step: 0.002, Pose: [3]float64{-34, 46, 0},
		Source: "Dong, Chen, Chen, Yuan, Chin. Phys. B 18 (2009) 2680; as in Meier", Check: FlowCheckSecond,
	},
	{
		Key: "wangwings", Label: "Wang Four-Wing", Family: FamilyQuadratic, Set: "near", Ring: "Wang",
		Constants: []FlowConstant{{"a", "a", 0.977, 0.7, 1.3, 0.001}, {"b", "b", 10, 7, 13, 0.02}, {"c", "c", 4, 2.8, 5.2, 0.01}, {"d", "d", 0.1, 0, 0.2, 0.001}},
		Equations: [4]string{"a*(x - y) - y*z", "x*z - b*y", "d*x - c*z + x*y", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0])*(x-y) - y*z, x*z - float64(k[1])*y, float64(k[3])*x - float64(k[2])*z + x*y, 0
		},
		Start: [4]float32{1, 1, 1}, Step: 0.005, Pose: [3]float64{-34, 46, 0},
		Source: "Wang, Nonlinear Dyn. 56 (2009) 453; as in Meier and arXiv 2511.13332", Check: FlowCheckSecond,
	},
	{
		Key: "vb5", Label: "Sprott VB5", Family: FamilyQuadratic, Set: "vb", Ring: "5",
		Constants: []FlowConstant{{"a", "a", 1, 0.7, 1.3, 0.002}},
		Equations: [4]string{"a*y*z", "1 - z^2", "x + y*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0]) * y * z, 1 - z*z, x + y*z, 0
		},
		Start: [4]float32{0.349, -0.248, -0.467}, Step: 0.02, Pose: [3]float64{-29, 34, 0},
		Source: "Li, Sprott, Optik 127 (2016) 10389", Check: FlowCheckRead,
	},
	{
		Key: "vb6", Label: "Sprott VB6", Family: FamilyQuadratic, Set: "vb", Ring: "6",
		Constants: []FlowConstant{{"a", "a", 0.22, 0.15, 0.29, 0.0005}},
		Equations: [4]string{"1 - y*z", "a*z^2 - y*z", "x", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return 1 - y*z, float64(k[0])*z*z - y*z, x, 0
		},
		Start: [4]float32{0.0346, 0.725, -0.757}, Step: 0.03, Pose: [3]float64{-29, 34, 0},
		Source: "Li, Sprott, Optik 127 (2016) 10389", Check: FlowCheckRead,
	},
	{
		Key: "vb14", Label: "Sprott VB14", Family: FamilyQuadratic, Set: "vb", Ring: "14",
		Constants: []FlowConstant{{"a", "a", 3.55, 2.5, 4.6, 0.01}, {"b", "b", 0.5, 0.35, 0.65, 0.002}},
		Equations: [4]string{"1 - a*y*z", "z^2 - z", "x - b*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return 1 - float64(k[0])*y*z, z*z - z, x - float64(k[1])*z, 0
		},
		Start: [4]float32{0.128, 1.6, 0.214}, Step: 0.01, Pose: [3]float64{-29, 34, 0},
		Source: "Li, Sprott, Optik 127 (2016) 10389", Check: FlowCheckRead,
	},
	{
		Key: "vb16", Label: "Sprott VB16", Family: FamilyQuadratic, Set: "vb", Ring: "16",
		Constants: []FlowConstant{{"a", "a", 4.2, 2.9, 4.62, 0.01}, {"b", "b", 3, 2.7, 3.9, 0.005}},
		Equations: [4]string{"y", "-a*z - y*z", "x + y^2 - b*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, -float64(k[0])*z - y*z, x + y*y - float64(k[1])*z, 0
		},
		Start: [4]float32{-0.272, -0.685, 0.0853}, Step: 0.03, Pose: [3]float64{-29, 34, 0},
		Source: "Li, Sprott, Optik 127 (2016) 10389", Check: FlowCheckRead,
	},
	{
		Key: "vb17", Label: "Sprott VB17", Family: FamilyQuadratic, Set: "vb", Ring: "17",
		Constants: []FlowConstant{{"a", "a", 4, 2.8, 5.2, 0.01}, {"b", "b", 0.5, 0.35, 0.65, 0.002}},
		Equations: [4]string{"y*z", "a*z - y - z^2", "x - b*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y * z, float64(k[0])*z - y - z*z, x - float64(k[1])*z, 0
		},
		Start: [4]float32{0.432, -5.25, -1.81}, Step: 0.01, Pose: [3]float64{-29, 34, 0},
		Source: "Li, Sprott, Optik 127 (2016) 10389", Check: FlowCheckRead,
	},
	{
		Key: "vb18", Label: "Sprott VB18", Family: FamilyQuadratic, Set: "vb", Ring: "18",
		Constants: []FlowConstant{{"a", "a", 2.8, 2, 3.6, 0.01}, {"b", "b", 4, 2.8, 5.2, 0.01}},
		Equations: [4]string{"a*z + y^2 - 1", "b*y*z", "-x - z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0])*z + y*y - 1, float64(k[1]) * y * z, -x - z, 0
		},
		Start: [4]float32{-1.85, 0.0036, 1.09}, Step: 0.01, Pose: [3]float64{-29, 34, 0},
		Source: "Li, Sprott, Optik 127 (2016) 10389", Check: FlowCheckRead,
	},
	{
		Key: "vb19", Label: "Sprott VB19", Family: FamilyQuadratic, Set: "vb", Ring: "19",
		Constants: []FlowConstant{{"a", "a", 1, 0.7, 1.3, 0.002}, {"b", "b", 0.9, 0.74, 1.2, 0.002}},
		Equations: [4]string{"z^2 - a*y - y*z", "z", "x - b*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return z*z - float64(k[0])*y - y*z, z, x - float64(k[1])*z, 0
		},
		Start: [4]float32{0.754, -0.714, 0.14}, Step: 0.03, Pose: [3]float64{-29, 34, 0},
		Source: "Li, Sprott, Optik 127 (2016) 10389", Check: FlowCheckRead,
	},
	{
		Key: "vb20", Label: "Sprott VB20", Family: FamilyQuadratic, Set: "vb", Ring: "20",
		Constants: []FlowConstant{{"a", "a", 4, 2.8, 4.4, 0.01}, {"b", "b", 9, 8.1, 12, 0.02}},
		Equations: [4]string{"z - 1", "a*z^2 - b*y*z", "y^2 - x", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return z - 1, float64(k[0])*z*z - float64(k[1])*y*z, y*y - x, 0
		},
		Start: [4]float32{0.151, 0.984, 2.26}, Step: 0.01, Pose: [3]float64{-29, 34, 0},
		Source: "Li, Sprott, Optik 127 (2016) 10389", Check: FlowCheckRead,
	},
	{
		Key: "vb21", Label: "Sprott VB21", Family: FamilyQuadratic, Set: "vb", Ring: "21",
		Constants: []FlowConstant{{"a", "a", 6, 4.2, 7.8, 0.02}, {"b", "b", 1, 0.7, 1.3, 0.002}},
		Equations: [4]string{"a*y*z - y^2", "z - b*y - z^2", "x", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0])*y*z - y*y, z - float64(k[1])*y - z*z, x, 0
		},
		Start: [4]float32{-0.513, 0.0551, 0.516}, Step: 0.01, Pose: [3]float64{-29, 34, 0},
		Source: "Li, Sprott, Optik 127 (2016) 10389", Check: FlowCheckRead,
	},
	{
		Key: "vb22", Label: "Sprott VB22", Family: FamilyQuadratic, Set: "vb", Ring: "22",
		Constants: []FlowConstant{{"a", "a", 1, 0.7, 1.3, 0.002}, {"b", "b", 0.25, 0.17, 0.33, 0.001}},
		Equations: [4]string{"y - a*y^2 - y*z", "b*z^2 - y", "x", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y - float64(k[0])*y*y - y*z, float64(k[1])*z*z - y, x, 0
		},
		Start: [4]float32{1.94, 0.313, 0.479}, Step: 0.03, Pose: [3]float64{-29, 34, 0},
		Source: "Li, Sprott, Optik 127 (2016) 10389", Check: FlowCheckRead,
	},
	{
		Key: "vb23", Label: "Sprott VB23", Family: FamilyQuadratic, Set: "vb", Ring: "23",
		Constants: []FlowConstant{{"a", "a", 1, 0.7, 1.3, 0.002}, {"b", "b", 2, 1.4, 2.6, 0.005}},
		Equations: [4]string{"z^2 - 1", "a*z^2 + b*y*z", "x - y^2", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return z*z - 1, float64(k[0])*z*z + float64(k[1])*y*z, x - y*y, 0
		},
		Start: [4]float32{0.916, 0.798, 0.495}, Step: 0.02, Pose: [3]float64{-29, 34, 0},
		Source: "Li, Sprott, Optik 127 (2016) 10389", Check: FlowCheckRead,
	},
	{
		Key: "vb24", Label: "Sprott VB24", Family: FamilyQuadratic, Set: "vb", Ring: "24",
		Constants: []FlowConstant{{"a", "a", 1.5, 1.2, 1.7, 0.002}, {"b", "b", 0.75, 0.52, 0.95, 0.002}},
		Equations: [4]string{"a*z^2 - y*z", "z^2 - b", "x - z^2", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0])*z*z - y*z, z*z - float64(k[1]), x - z*z, 0
		},
		Start: [4]float32{2.09, 3.14, 0.577}, Step: 0.01, Pose: [3]float64{-29, 34, 0},
		Source: "Li, Sprott, Optik 127 (2016) 10389", Check: FlowCheckRead,
	},
}
