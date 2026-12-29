package dynamics

import "math"

// namedFlowsShort are the IE set and flows found for one odd trait.
var namedFlowsShort = []*NamedFlow{
	{
		Key: "ie5", Label: "Faghani IE5", Family: FamilyRest, Set: "ie", Ring: "5",
		Constants: []FlowConstant{{"a", "a", 0.3, 0.26, 0.39, 0.0005}, {"b", "b", 1.5, 1.2, 1.65, 0.002}, {"c", "c", 0.6, 0.53, 0.78, 0.001}},
		Equations: [4]string{"z", "z - y", "-y + z + a*x^2 - b*x*y + c*x*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return z, z - y, -y + z + float64(k[0])*x*x - float64(k[1])*x*y + float64(k[2])*x*z, 0
		},
		Start: [4]float32{-29.1, 25.7, 76.9}, Step: 0.005, Pose: [3]float64{-69, 0, 0},
		Source: "Faghani, Nazarimehr, Jafari, Sprott, IJBC 30 (2020) 2050026", Check: FlowCheckRead,
	},
	{
		Key: "ie7", Label: "Faghani IE7", Family: FamilyRest, Set: "ie", Ring: "7",
		Constants: []FlowConstant{{"a", "a", 2.1, 1.9, 2.31, 0.002}, {"b", "b", 0.23, 0.21, 0.253, 0.0002}, {"c", "c", 0.4, 0.36, 0.44, 0.0005}},
		Equations: [4]string{"-z", "-x + z", "-a*x^2 + b*y^2 + c*y*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return -z, -x + z, -float64(k[0])*x*x + float64(k[1])*y*y + float64(k[2])*y*z, 0
		},
		Start: [4]float32{0.738, -2.08, -0.322}, Step: 0.03, Pose: [3]float64{0, 0, 0},
		Source: "Faghani, Nazarimehr, Jafari, Sprott, IJBC 30 (2020) 2050026", Check: FlowCheckRead,
	},
	{
		Key: "rossler4", Label: "Rössler Prototype 4", Family: FamilyRest, Set: "short", Ring: "Röss4",
		Constants: []FlowConstant{{"a", "a", 0.5, 0.35, 0.55, 0.001}, {"b", "b", 0.5, 0.45, 0.65, 0.001}},
		Equations: [4]string{"-y - z", "x", "a*(y - y^2) - b*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return -y - z, x, float64(k[0])*(y-y*y) - float64(k[1])*z, 0
		},
		Start: [4]float32{-1.08, 0.176, -0.0372}, Step: 0.03, Pose: [3]float64{0, 69, 0},
		Source: "Rössler, Ann. N. Y. Acad. Sci. 316 (1979) 376; as in Nikolov and Vassilev, Mathematics 9 (2021) 352", Check: FlowCheckSecond,
	},
	{
		Key: "wangchen", Label: "Wang-Chen", Family: FamilyRest, Set: "short", Ring: "Wang",
		Constants: []FlowConstant{{"a", "a", 0.006, 0.0042, 0.0078, 0.00002}, {"b", "b", 4, 2.8, 5.2, 0.01}},
		Equations: [4]string{"y*z + a", "x^2 - y", "1 - b*x", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y*z + float64(k[0]), x*x - y, 1 - float64(k[1])*x, 0
		},
		Start: [4]float32{0.232, 0.494, -1.87}, Step: 0.04, Pose: [3]float64{-69, 0, 0},
		Source: "Wang, Chen, arXiv 1101.4067", Check: FlowCheckRead,
	},
	{
		Key: "sanum", Label: "San-Um-Srisuchinwong", Family: FamilyRest, Set: "short", Ring: "SanUm",
		Constants: []FlowConstant{{"a", "a", 2, 1.4, 2.6, 0.005}},
		Equations: [4]string{"y - x", "-z*tanh(x)", "-a + x*y + abs(y)", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y - x, -z * math.Tanh(x), -float64(k[0]) + x*y + math.Abs(y), 0
		},
		Start: [4]float32{-0.522, -0.0913, 1.26}, Step: 0.03, Pose: [3]float64{0, 69, 0},
		Source: "San-Um, Srisuchinwong, J. Comput. 7 (2012) 1041; as in Meier", Check: FlowCheckSecond,
	},
	{
		Key: "sprottmore", Label: "Sprott 2020", Family: FamilyRest, Set: "short", Ring: "2020",
		Constants: []FlowConstant{{"k", "k", 100, 70, 130, 0.2}},
		Equations: [4]string{"y", "-x - y*tanh(k*z)", "y^2 - exp(-x^2)", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, -x - y*math.Tanh(float64(k[0])*z), y*y - math.Exp(-x*x), 0
		},
		Start: [4]float32{0.115, 0.286, 0.0328}, Step: 0.006, Pose: [3]float64{0, 69, 0},
		Source: "Sprott, Chaos Theory Appl. 2 (2020) 1; as in DynamicalSystems.jl", Check: FlowCheckSecond,
	},
	{
		Key: "circlerest", Label: "Circle of Rest", Family: FamilyRest, Set: "short", Ring: "ring",
		Constants: []FlowConstant{{"a", "a", 5, 3.5, 6.5, 0.02}, {"b", "b", 3, 2.1, 3.9, 0.01}},
		Equations: [4]string{"z", "-z*(a*y + b*y^2 + x*z)", "x^2 + y^2 - 1", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return z, -z * (float64(k[0])*y + float64(k[1])*y*y + x*z), x*x + y*y - 1, 0
		},
		Start: [4]float32{-0.00632, 0.476, 0.511}, Step: 0.005, Pose: [3]float64{0, 69, 0},
		Source: "Gotthans, Sprott, Petrzela, IJBC 26 (2016) 1650137", Check: FlowCheckRead,
	},
	{
		Key: "squarerest", Label: "Square of Rest", Family: FamilyRest, Set: "short", Ring: "square",
		Constants: []FlowConstant{{"a", "a", 5, 3.5, 6.5, 0.02}, {"b", "b", 3, 2.1, 3.9, 0.01}},
		Equations: [4]string{"z", "-z*(a*y + b*abs(y)) - x*abs(z)", "abs(x) + abs(y) - 1", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return z, -z*(float64(k[0])*y+float64(k[1])*math.Abs(y)) - x*math.Abs(z), math.Abs(x) + math.Abs(y) - 1, 0
		},
		Start: [4]float32{0, 0, 0}, Step: 0.01, Pose: [3]float64{0, 69, 0},
		Source: "Gotthans, Sprott, Petrzela, IJBC 26 (2016) 1650137", Check: FlowCheckRead,
	},
	{
		Key: "crossedlines", Label: "Crossed Lines", Family: FamilyRest, Set: "short", Ring: "cross",
		Constants: []FlowConstant{{"a", "a", 2, 1.8, 2.6, 0.005}},
		Equations: [4]string{"-y*z", "(a*x + y + z^2)*z", "x - x^3", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return -y * z, (float64(k[0])*x + y + z*z) * z, x - x*x*x, 0
		},
		Start: [4]float32{0, 0, -0.94}, Step: 0.02, Pose: [3]float64{-29, 34, 0},
		Source: "Sprott, IJBC 25 (2015) 1550078", Check: FlowCheckRead,
	},
	{
		Key: "kisses", Label: "Kissing Pair", Family: FamilyRest, Set: "short", Ring: "kiss",
		Constants: []FlowConstant{{"a", "a", 0.3, 0.21, 0.39, 0.001}},
		Equations: [4]string{"x - x*y", "z", "-y - a*z + x^2", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return x - x*y, z, -y - float64(k[0])*z + x*x, 0
		},
		Start: [4]float32{0.5, 1, 0.1}, Step: 0.03, Pose: [3]float64{0, 69, 0},
		Source: "Sprott, IJBC 24 (2014) 1450009", Check: FlowCheckRead,
	},
	{
		Key: "perpetual", Label: "One Point of Rest", Family: FamilyRest, Set: "short", Ring: "1 pt",
		Constants: []FlowConstant{{"a", "a", 4, 2.8, 5.2, 0.01}},
		Equations: [4]string{"y", "z", "-x - a*x^2*y - x^2*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, z, -x - float64(k[0])*x*x*y - x*x*z, 0
		},
		Start: [4]float32{0, 0.5, 0.5}, Step: 0.02, Pose: [3]float64{0, 69, 0},
		Source: "Nazarimehr, Jafari, Golpayegani, Sprott, IJBC 27 (2017) 1750023", Check: FlowCheckRead,
	},
	{
		Key: "cs4", Label: "Hidden Symmetry", Family: FamilyRest, Set: "short", Ring: "sym",
		Constants: []FlowConstant{{"a", "a", 0.4, 0.28, 0.52, 0.001}, {"b", "b", 1.75, 1.2, 2.3, 0.005}, {"c", "c", 3, 2.1, 3.9, 0.01}},
		Equations: [4]string{"y^2 - a*z^2", "-z^2 - b*y + c", "y*z + x", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y*y - float64(k[0])*z*z, -z*z - float64(k[1])*y + float64(k[2]), y*z + x, 0
		},
		Start: [4]float32{1, -1, 1}, Step: 0.01, Pose: [3]float64{0, 69, 0},
		Source: "Li, Sprott, Xing, Nonlinear Dyn. 87 (2017) 1351", Check: FlowCheckRead,
	},
	{
		Key: "abslabyrinth", Label: "Adjustable Dimension", Family: FamilyRest, Set: "short", Ring: "dim",
		Constants: []FlowConstant{{"b", "b", 0.64, 0.45, 0.83, 0.002}, {"a", "a", 5, 3.5, 6.5, 0.02}},
		Equations: [4]string{"y - b*x", "y*z - x", "a - abs(y)", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y - float64(k[0])*x, y*z - x, float64(k[1]) - math.Abs(y), 0
		},
		Start: [4]float32{0, 5, 0}, Step: 0.01, Pose: [3]float64{0, 0, 0},
		Source: "Munmuangsaen and others, IJBC 25 (2015) 1530036", Check: FlowCheckRead,
	},
	{
		Key: "chuacubic", Label: "Chua (Cubic)", Family: FamilyRest, Set: "short", Ring: "Chua³",
		Constants: []FlowConstant{{"alpha", "α", 10, 7, 13, 0.02}, {"beta", "β", 16, 11, 21, 0.05}, {"c", "c", -0.143, -0.186, -0.1, 0.0005}},
		Equations: [4]string{"alpha*y - alpha*x^3 - alpha*c*x", "x - y + z", "-beta*y", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0]) * (y - x*x*x - float64(k[2])*x), x - y + z, -float64(k[1]) * y, 0
		},
		Start: [4]float32{0.1, 0.1, 0.1}, Step: 0.01, Pose: [3]float64{90, 0, 0},
		Source: "Huang, Pivka, Wu, Franz, IJBC 6 (1996) 2175; as in Meier", Check: FlowCheckSecond,
	},
	{
		Key: "chuascrolls", Label: "Chua (Many Scrolls)", Family: FamilyRest, Set: "short", Ring: "scrolls",
		Constants: []FlowConstant{{"alpha", "α", 9, 8.4, 9.4, 0.005}, {"beta", "β", 14.286, 13.8, 16, 0.005}},
		Equations: [4]string{"alpha*(y - 2*x/7 + 3/14*(abs(x + 1) - abs(x - 1)) - 3/7*(abs(x + 2.15) - abs(x - 2.15)) + 3/7*(abs(x + 3.6) - abs(x - 3.6)) - 3/7*(abs(x + 8.2) - abs(x - 8.2)) + 3/7*(abs(x + 13) - abs(x - 13)))", "x - y + z", "-beta*y", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			bend := func(at float64) float64 { return math.Abs(x+at) - math.Abs(x-at) }
			f := 2*x/7 - 3./14*bend(1) + 3./7*(bend(2.15)-bend(3.6)+bend(8.2)-bend(13))
			return float64(k[0]) * (y - f), x - y + z, -float64(k[1]) * y, 0
		},
		Start: [4]float32{-21.2, 1.03, 27.4}, Step: 0.01, Pose: [3]float64{90, 0, 0},
		Source: "Yalçin, Suykens, Vandewalle, Cellular Neural Networks, Multi-Scroll Chaos and Synchronization (2005); as in Meier and dysts", Check: FlowCheckSecond,
	},
	{
		Key: "strizhak", Label: "Strizhak-Kawczynski", Family: FamilyRest, Set: "short", Ring: "BZ",
		Constants: []FlowConstant{{"gamma", "γ", 0.5, 0.35, 0.65, 0.001}, {"mu", "μ", 2.9, 2.1, 3.7, 0.005}, {"beta", "β", -0.5, -0.65, -0.35, 0.001}, {"kappa", "κ", 0.2, 0.14, 0.26, 0.0005}},
		Equations: [4]string{"gamma*(y - x^3 + 3*mu*x)", "-2*mu*x - y - z + beta", "kappa*(x - z)", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			g, m := float64(k[0]), float64(k[1])
			return g * (y - x*x*x + 3*m*x), -2*m*x - y - z + float64(k[2]), float64(k[3]) * (x - z), 0
		},
		Start: [4]float32{-1.28, 9.25, -1.48}, Step: 0.08, StepMax: 0.12, Pose: [3]float64{45, 0, 0},
		Source: "Strizhak, Kawczynski, J. Phys. Chem. 99 (1995) 10830; as in dysts and Meier", Check: FlowCheckSecond,
	},
}
