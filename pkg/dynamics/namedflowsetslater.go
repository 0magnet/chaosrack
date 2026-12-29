package dynamics

import "math"

// namedFlowsLater are flows of 1994 to 2023 found in one collection of them,
// whydenyscry's Dynamics of Chaotic Attractors, and then in their papers.
var namedFlowsLater = []*NamedFlow{
	{
		Key: "sundarapandian", Label: "Sundarapandian", Family: FamilyQuadratic, Set: "near", Ring: "Sund",
		Constants: []FlowConstant{{"a", "a", 21.5, 15, 28, 0.05}, {"b", "b", 20.6, 14, 27, 0.05}, {"c", "c", 11, 7.7, 14.3, 0.02}, {"d", "d", 6.4, 4.5, 8.3, 0.01}},
		Equations: [4]string{"a*(y - x) + y*z", "b*x + c*y - x*z", "-d*z + x^2", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0])*(y-x) + y*z, float64(k[1])*x + float64(k[2])*y - x*z, -float64(k[3])*z + x*x, 0
		},
		Start: [4]float32{0.5, 2.1, 1.8}, Step: 0.001, Pose: [3]float64{-69, 0, 0},
		Source: "Sundarapandian, J. Eng. Sci. Technol. Rev. 6(4) (2013) 45", Check: FlowCheckRead,
	},
	{
		Key: "vaidyanathancosh", Label: "Vaidyanathan Cosh", Family: FamilyQuadratic, Set: "near", Ring: "Vaid",
		Constants: []FlowConstant{{"a", "a", 10, 8.4, 12.6, 0.02}, {"b", "b", 98, 70, 107, 0.1}, {"c", "c", 2, 1.78, 2.6, 0.005}, {"d", "d", 10, 7, 12, 0.02}},
		Equations: [4]string{"a*(y - x) + 10*y*z", "b*x - 10*c*x*z", "-d*z + cosh(x*y)/10", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0])*(y-x) + 10*y*z, float64(k[1])*x - 10*float64(k[2])*x*z, -float64(k[3])*z + math.Cosh(x*y)/10, 0
		},
		Start: [4]float32{2.7, 2.7, 3.6}, Step: 0.0001, StepMax: 0.00012, Pose: [3]float64{-69, 0, 0},
		Source: "Vaidyanathan, J. Eng. Sci. Technol. Rev. 6(4) (2013) 53", Check: FlowCheckRead,
	},
	{
		Key: "liou", Label: "Li-Ou", Family: FamilyQuadratic, Set: "near", Ring: "Li-Ou",
		Constants: []FlowConstant{{"a", "a", 10, 7, 13, 0.02}, {"b", "b", 3, 2.1, 3.9, 0.01}, {"c", "c", 6, 4.2, 7.8, 0.02}, {"d", "d", 1, 0.7, 1.3, 0.002}, {"h", "h", 0, -0.5, 0.5, 0.005}},
		Equations: [4]string{"a*(y - x)", "c*y - x*z", "-b*z + d*x^2 + h*x*y", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0]) * (y - x), float64(k[2])*y - x*z, -float64(k[1])*z + float64(k[3])*x*x + float64(k[4])*x*y, 0
		},
		Start: [4]float32{1, 1, 1}, Step: 0.004, Pose: [3]float64{0, 69, 0},
		Source: "only on whydenyscry's page, https://github.com/whydenyscry/Dynamics-of-Chaotic-Attractors-Part-1, after Li, Ou, Nonlinear Dyn. 65 (2011) 255", Check: FlowCheckPage,
	},
	{
		Key: "elhadjsprottflow", Label: "Elhadj-Sprott Flow", Family: FamilyQuadratic, Set: "near", Ring: "Elhadj",
		Constants: []FlowConstant{{"a", "a", 40, 28, 52, 0.1}, {"b", "b", 33, 23, 43, 0.1}, {"c", "c", 10, 7, 13, 0.02}},
		Equations: [4]string{"a*(y - x)", "-a*x - b*y*z", "-c + y^2", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0]) * (y - x), -float64(k[0])*x - float64(k[1])*y*z, -float64(k[2]) + y*y, 0
		},
		Start: [4]float32{1, 1, -1}, Step: 0.001, Pose: [3]float64{-63, 0, 46},
		Source: "Elhadj, Sprott, Appl. Math. Mech. 33 (2012) 371", Check: FlowCheckRead,
	},
	{
		Key: "pehlivan", Label: "Pehlivan", Family: FamilyQuadratic, Set: "near", Ring: "Pehl",
		Constants: []FlowConstant{{"a", "a", 4, 2.8, 5.2, 0.01}, {"b", "b", 0.5, 0.35, 0.65, 0.001}, {"c", "c", 0.6, 0.42, 0.78, 0.002}},
		Equations: [4]string{"-a*x + y + y*z", "x - a*y + b*x*z", "c*z - b*x*y", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return -float64(k[0])*x + y + y*z, x - float64(k[0])*y + float64(k[1])*x*z, float64(k[2])*z - float64(k[1])*x*y, 0
		},
		Start: [4]float32{1, 1, 1}, Step: 0.004, Pose: [3]float64{17, 40, 0},
		Source: "only on whydenyscry's page, https://github.com/whydenyscry/Dynamics-of-Chaotic-Attractors-Part-1, after Pehlivan, Optoelectron. Adv. Mater. Rapid Commun. 5 (2011) 1003", Check: FlowCheckPage,
	},
	{
		Key: "akgul", Label: "Akgul-Hussain-Pehlivan", Family: FamilyQuadratic, Set: "near", Ring: "Akgul",
		Constants: []FlowConstant{{"a", "a", 1.8, 1.3, 2.3, 0.005}, {"c", "c", 0.12, 0.084, 0.156, 0.0002}, {"d", "d", 1.5, 1, 2, 0.005}, {"b", "b", -0.07, -0.091, -0.049, 0.0002}},
		Equations: [4]string{"a*(x - y)", "-4*a*y + x*z + c*x^3", "-a*d*z + x^3*y + b*z^2", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0]) * (x - y), -4*float64(k[0])*y + x*z + float64(k[1])*x*x*x, -float64(k[0])*float64(k[2])*z + x*x*x*y + float64(k[3])*z*z, 0
		},
		Start: [4]float32{1, 1, 1}, Step: 0.003, Pose: [3]float64{0, 69, 0},
		Source: "only on whydenyscry's page, https://github.com/whydenyscry/Dynamics-of-Chaotic-Attractors-Part-1, after Akgul, Hussain, Pehlivan, Optik 127 (2016) 7062", Check: FlowCheckPage,
	},
	{
		Key: "liu2009", Label: "Liu 2009", Family: FamilyQuadratic, Set: "near", Ring: "Liu 09",
		Constants: []FlowConstant{{"a", "a", 1, 0.7, 1.3, 0.002}, {"b", "b", 2.5, 1.8, 3.3, 0.005}, {"c", "c", 1, 0.7, 1.3, 0.002}, {"d", "d", 4, 2.8, 5.2, 0.01}, {"h", "h", 1, 0.7, 1.3, 0.002}},
		Equations: [4]string{"a*(y - x + y*z)", "b*y - h*x*z", "c*y - d*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0]) * (y - x + y*z), float64(k[1])*y - float64(k[4])*x*z, float64(k[2])*y - float64(k[3])*z, 0
		},
		Start: [4]float32{1, 1, 1}, Step: 0.01, Pose: [3]float64{0, 0, 0},
		Source: "only on whydenyscry's page, https://github.com/whydenyscry/Dynamics-of-Chaotic-Attractors-Part-1, after Liu, Chaos Solitons Fractals 39 (2009) 1037", Check: FlowCheckPage,
	},
	{
		Key: "sundarapandianpehlivan", Label: "Sundarapandian-Pehlivan", Family: FamilyRest, Set: "short", Ring: "S-P",
		Constants: []FlowConstant{{"a", "a", 1, 1, 1.3, 0.002}, {"b", "b", 0.46, 0.46, 0.59, 0.001}, {"c", "c", 0.46, 0.33, 0.46, 0.001}},
		Equations: [4]string{"a*y - x", "-b*x - z", "c*z + x*y^2 - x", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0])*y - x, -float64(k[1])*x - z, float64(k[2])*z + x*y*y - x, 0
		},
		Start: [4]float32{0.1, 0.1, 0.1}, Step: 0.02, Pose: [3]float64{17, 40, 0},
		Source: "only on whydenyscry's page, https://github.com/whydenyscry/Dynamics-of-Chaotic-Attractors-Part-1, after Sundarapandian, Pehlivan, Math. Comput. Model. 55 (2012) 1904", Check: FlowCheckPage,
	},
	{
		Key: "qiuxujiang", Label: "Qiu-Xu-Jiang", Family: FamilyRest, Set: "short", Ring: "Qiu",
		Constants: []FlowConstant{{"a", "a", 0.23, 0.15, 0.27, 0.0005}, {"b", "b", 0.5, 0.35, 0.65, 0.001}, {"c", "c", 0.1, 0.07, 0.13, 0.0002}, {"d", "d", 0.8, 0.56, 1.04, 0.002}},
		Equations: [4]string{"y - 2*x*z", "-x + b*(1 - x^2)*y - b*y*z", "c*x*y + a*x^2 - d", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y - 2*x*z, -x + float64(k[1])*(1-x*x)*y - float64(k[1])*y*z, float64(k[2])*x*y + float64(k[0])*x*x - float64(k[3]), 0
		},
		Start: [4]float32{0.1, 2, 0.1}, Step: 0.01, Pose: [3]float64{0, 0, 0},
		Source: "Qiu, Xu, Jiang, Sun, Cao, Sci. Rep. 13 (2023) 1893", Check: FlowCheckRead,
	},
	{
		Key: "sprottjafari", Label: "Sprott-Jafari", Family: FamilyRest, Set: "hidden", Ring: "node",
		Constants: []FlowConstant{{"a", "a", 8.888, 8.54, 8.9, 0.002}, {"b", "b", 4, 4, 4.4, 0.002}},
		Equations: [4]string{"y", "-x + y*z", "z + a*x^2 - y^2 - b", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, -x + y*z, z + float64(k[0])*x*x - y*y - float64(k[1]), 0
		},
		Start: [4]float32{0, 3.9, 0.7}, Step: 0.004, Pose: [3]float64{0, 69, 0},
		Source: "Jafari, Sprott, Nazarimehr, Eur. Phys. J. Spec. Top. 224 (2015) 1469", Check: FlowCheckRead,
	},
	{
		Key: "kingni", Label: "Kingni-Jafari-Simo", Family: FamilyRest, Set: "hidden", Ring: "Kingni",
		Constants: []FlowConstant{{"a", "a", 1.3, 1.25, 1.35, 0.0005}, {"b", "b", 1.01, 0.92, 1.08, 0.001}},
		Equations: [4]string{"-z", "-x - z", "3*x - a*y + x^2 - z^2 - y*z + b", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return -z, -x - z, 3*x - float64(k[0])*y + x*x - z*z - y*z + float64(k[1]), 0
		},
		Start: [4]float32{0.7, 2.3, -1.5}, Step: 0.01, Pose: [3]float64{17, 40, 0},
		Source: "only on whydenyscry's page, https://github.com/whydenyscry/Dynamics-of-Chaotic-Attractors-Part-1, after Kingni, Jafari, Simo, Woafo, Eur. Phys. J. Plus 129 (2014) 76", Check: FlowCheckPage,
	},
	{
		Key: "vaidyanathanvolos", Label: "Vaidyanathan-Volos", Family: FamilyRest, Set: "hidden", Ring: "V-Volos",
		Constants: []FlowConstant{{"a", "a", 0.05, 0.035, 0.065, 0.0001}, {"b", "b", 1, 0.7, 1.3, 0.002}},
		Equations: [4]string{"a*y + x*z", "-b*x + y*z", "1 - x^2 - y^2", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0])*y + x*z, -float64(k[1])*x + y*z, 1 - x*x - y*y, 0
		},
		Start: [4]float32{-1, -1, 4}, Step: 0.01, Pose: [3]float64{-69, 0, 0},
		Source: "Vaidyanathan, Volos, Arch. Control Sci. 25 (2015) 333", Check: FlowCheckRead,
	},
	{
		Key: "neamahshukur", Label: "Neamah-Shukur", Family: FamilyRest, Set: "hidden", Ring: "Neamah",
		Constants: []FlowConstant{{"gamma", "γ", 1, 0.7, 1.3, 0.002}, {"beta", "β", 0.3, 0.21, 0.39, 0.0005}},
		Equations: [4]string{"y", "-x - y*z", "cosh(y) - 1 - gamma*cos(x^2) - beta*cos(y)", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, -x - y*z, math.Cosh(y) - 1 - float64(k[0])*math.Cos(x*x) - float64(k[1])*math.Cos(y), 0
		},
		Start: [4]float32{1, 1, 1}, Step: 0.01, Pose: [3]float64{0, 69, 0},
		Source: "Neamah, Shukur, Symmetry 15 (2023) 1511", Check: FlowCheckRead,
	},
	{
		Key: "sambas", Label: "Sambas-Vaidyanathan-Zhang", Family: FamilyRest, Set: "hidden", Ring: "Sambas",
		Constants: []FlowConstant{{"a", "a", 5, 3.5, 6.5, 0.01}, {"b", "b", 2, 1.4, 2.6, 0.005}},
		Equations: [4]string{"y*z", "x - y", "a*abs(x) - b*x^2", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y * z, x - y, float64(k[0])*math.Abs(x) - float64(k[1])*x*x, 0
		},
		Start: [4]float32{0.2, 0.2, 0.2}, Step: 0.01, Pose: [3]float64{-69, 0, 0},
		Source: "Sambas, Vaidyanathan, Zhang, Zeng, Mohamed, Mamat, IEEE Access 7 (2019) 115454", Check: FlowCheckRead,
	},
	{
		Key: "deng", Label: "Deng", Family: FamilyRest,
		Constants: []FlowConstant{{"lambda", "λ", -2, -2.6, -1.7, 0.005}, {"mu", "μ", 1.155, 0.85, 1.3, 0.002}, {"a", "a", 2.8, 2, 3.6, 0.01}, {"b", "b", 5, 3.5, 6.5, 0.01}, {"d", "d", 0.1, 0.07, 0.115, 0.0002}, {"h", "h", 3.312, 2.3, 4.3, 0.005}, {"epsilon", "ε", 0.1, 0.08, 0.12, 0.0002}},
		Equations: [4]string{
			"z*(lambda*x - mu*y) + (2 - z)*(a*x*(1 - (x^2 + y^2)/100) - b*y)",
			"z*(mu*x + lambda*y) + (2 - z)*(a*y*(1 - (x^2 + y^2)/100) + b*x)",
			"(z*((2 - z)*(3*(z - 2)^2 + 0.8) - d*x)*(z + 0.05*(x^2 + y^2) - h) - epsilon*(z - 1))/epsilon", "",
		},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			l, m, a, b, d, h, g := float64(k[0]), float64(k[1]), float64(k[2]), float64(k[3]), float64(k[4]), float64(k[5]), float64(k[6])
			rr := x*x + y*y
			return z*(l*x-m*y) + (2-z)*(a*x*(1-rr/100)-b*y),
				z*(m*x+l*y) + (2-z)*(a*y*(1-rr/100)+b*x),
				(z*((2-z)*(3*(z-2)*(z-2)+0.8)-d*x)*(z+0.05*rr-h) - g*(z-1)) / g, 0
		},
		Start: [4]float32{1, 1, 1}, Step: 0.0015, Pose: [3]float64{17, 40, 0},
		Source: "Deng, IJBC 4 (1994) 823; as in arXiv 2602.01575, eq. 5", Check: FlowCheckSecond,
	},
	{
		Key: "wanghutian", Label: "Wang-Hu-Tian", Family: FamilyCircuit, Set: "memristor", Ring: "Wang",
		Constants: []FlowConstant{{"a", "a", 2, 1.4, 2.6, 0.005}, {"b", "b", 2.5, 1.8, 3.3, 0.005}, {"c", "c", 2, 1.4, 2.6, 0.005}},
		Equations: [4]string{"a*y + b*(0.1 + 0.5*y^2)*z", "z", "x - c*y - z - 0.0002682*sinh(4.0485*x)", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0])*y + float64(k[1])*(0.1+0.5*y*y)*z, z, x - float64(k[2])*y - z - 0.0002682*math.Sinh(4.0485*x), 0
		},
		Start: [4]float32{0.1, 0.1, 0.1}, Step: 0.01, Pose: [3]float64{-69, 0, 0},
		Source: "only on whydenyscry's page, https://github.com/whydenyscry/Dynamics-of-Chaotic-Attractors-Part-1, after Wang, Hu, Tian, Wu, Sang, Cui, Results Phys. 56 (2024) 107201", Check: FlowCheckPage,
	},
	{
		Key: "zhangliao", Label: "Zhang-Liao", Family: FamilyCircuit, Set: "memristor", Ring: "Zhang",
		Constants: []FlowConstant{{"a", "a", -1.03, -1.34, -0.72, 0.002}, {"b", "b", -0.5, -0.65, -0.35, 0.001}, {"c", "c", 0.98, 0.69, 1.27, 0.002}, {"f", "f", 0.2, 0.14, 0.26, 0.0005}, {"omega", "ω", 0.75, 0.53, 0.97, 0.002}},
		Equations: [4]string{"y - x*(b + (a - b)/2*(sign(z + 1) - sign(z - 1))) + f*cos(w)", "-c*(x + y)", "x", "omega"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			g := float64(k[1])
			if z > -1 && z < 1 {
				g = float64(k[0])
			}
			return y - x*g + float64(k[3])*math.Cos(w), -float64(k[2]) * (x + y), x, float64(k[4])
		},
		Start: [4]float32{0, 0, 0.001}, Step: 0.01, DrivePhase: true, Pose: [3]float64{-69, 0, 0},
		Source: "only on whydenyscry's page, https://github.com/whydenyscry/Dynamics-of-Chaotic-Attractors-Part-1, after Zhang, Liao, AEU 75 (2017) 82", Check: FlowCheckPage,
	},
	{
		Key: "kountchou", Label: "Kountchou-Louodop", Family: FamilyCircuit, Set: "memristor", Ring: "Kount",
		Constants: []FlowConstant{{"a", "a", 2, 1.4, 2.6, 0.005}, {"c", "c", 6, 4.2, 7.8, 0.01}, {"omega", "ω", 2.5, 1.8, 3.3, 0.005}},
		Equations: [4]string{"cos(w) + a*y*(1 + z^2 - z^4)", "x - y + cos(w)", "-c*y", "omega"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			drive := math.Cos(w)
			return drive + float64(k[0])*y*(1+z*z-z*z*z*z), x - y + drive, -float64(k[1]) * y, float64(k[2])
		},
		Start: [4]float32{0.1, 0.3, 0.09}, Step: 0.01, DrivePhase: true, Pose: [3]float64{17, 40, 0},
		Source: "only on whydenyscry's page, https://github.com/whydenyscry/Dynamics-of-Chaotic-Attractors-Part-1, after Kountchou, Louodop, Bowong, Fotsin, Kurths, IJBC 26 (2016) 1650093", Check: FlowCheckPage,
	},
}
