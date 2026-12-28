package dynamics

import "math"

// namedFlowsDriven are the driven oscillators and the flows of living things.
var namedFlowsDriven = []*NamedFlow{
	{
		Key: "ueda", Label: "Ueda Oscillator", Family: FamilyPhysics, Set: "driven", Ring: "Ueda",
		Constants: []FlowConstant{{"k", "k", 0.05, 0.035, 0.065, 0.0001}, {"b", "b", 7.5, 5.3, 9.8, 0.02}},
		Equations: [4]string{"y", "-x^3 - k*y + b*z", "1", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, -x*x*x - float64(k[0])*y + float64(k[1])*z, 1, 0
		},
		Start: [4]float32{-1.38, -1.45, 0}, Step: 0.01, RingRadius: 5, Pose: [3]float64{-29, 34, 0},
		Source: "Ueda, J. Stat. Phys. 20 (1979) 181; as in Sprott's list of common chaotic systems", Check: FlowCheckSecond,
	},
	{
		Key: "drivenseventh", Label: "Driven Seventh Power", Family: FamilyPhysics, Set: "driven", Ring: "x⁷",
		Constants: []FlowConstant{{"a", "a", 1, 0.7, 1.3, 0.002}, {"omega", "ω", 2.32, 1.6, 3, 0.005}},
		Equations: [4]string{"y", "-x^7 + a*w", "omega", ""},
		Field: func(k []float32, x, y, _, w float64) (float64, float64, float64, float64) {
			return y, -x*x*x*x*x*x*x + float64(k[0])*w, float64(k[1]), 0
		},
		Start: [4]float32{0, 0, 0}, Step: 0.01, RingRadius: 3, Pose: [3]float64{-69, 0, 0},
		Source: "Gottlieb, Sprott, Phys. Lett. A 291 (2001) 385; Sprott's page on driven conservative flows", Check: FlowCheckRead,
	},
	{
		Key: "iceages", Label: "Ice Ages", Family: FamilyPhysics, Set: "driven", Ring: "ice",
		Constants: []FlowConstant{{"l", "l", 0.1, 0.07, 0.13, 0.0002}, {"a", "a", 0.8, 0.56, 1, 0.002}, {"k", "k", 0.15, 0.1, 0.2, 0.0005}, {"g", "g", 1.3, 0.91, 1.7, 0.005}, {"omega", "ω", 0.6283, 0.44, 0.82, 0.002}},
		Equations: [4]string{"l*y", "-(a - x + x^3) - k*y - g*x*w", "omega", ""},
		Field: func(k []float32, x, y, _, w float64) (float64, float64, float64, float64) {
			return float64(k[0]) * y, -(float64(k[1]) - x + x*x*x) - float64(k[2])*y - float64(k[3])*x*w, float64(k[4]), 0
		},
		Start: [4]float32{0.0281, 0.214, 0}, Step: 0.04, RingRadius: 3.5, Pose: [3]float64{-29, 34, 0},
		Source: "Daruka, Ditlevsen, Clim. Dyn. 46 (2016) 29", Check: FlowCheckRead,
	},
	{
		Key: "pulsedneurons", Label: "Driven Neurons", Family: FamilyPhysics, Set: "driven", Ring: "neur",
		Constants: []FlowConstant{{"d", "d", 1, 0.7, 1.3, 0.002}, {"h", "h", 2.5, 1.8, 3.3, 0.005}, {"j", "j", 10.5, 7.3, 14, 0.02}, {"g", "g", 3, 2.1, 3.9, 0.01}, {"omega", "ω", 3.1416, 2.2, 4.1, 0.01}},
		Equations: [4]string{"d/pi + 2*x*y", "y^2 - h + j*x + g*w - (pi*x)*(pi*x)", "omega", ""},
		Field: func(k []float32, x, y, _, w float64) (float64, float64, float64, float64) {
			return float64(k[0])/math.Pi + 2*x*y, y*y - float64(k[1]) + float64(k[2])*x + float64(k[3])*w - (math.Pi*x)*(math.Pi*x), float64(k[4]), 0
		},
		Start: [4]float32{0.376, -0.943, 0}, Step: 0.01, RingRadius: 2.5, Pose: [3]float64{-29, 34, 0},
		Source: "Montbrió, Pazó, Roxin, arXiv 1506.06581", Check: FlowCheckRead,
	},
	{
		Key: "wilsoncowan", Label: "Wilson-Cowan", Family: FamilyPhysics, Set: "driven", Ring: "W-C",
		Constants: []FlowConstant{{"a", "a", 10, 7, 13, 0.02}, {"g", "g", 2.8, 2, 3.6, 0.01}, {"b", "b", 8.5, 5.9, 11, 0.02}, {"d", "d", 2, 1.4, 2.6, 0.005}, {"omega", "ω", 0.224, 0.16, 0.29, 0.0005}},
		Equations: [4]string{"-x + 1/(1 + exp(1 - a*x + a*y - g*z))", "-y + 1/(1 + exp(b - a*x - d*y))", "omega", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return -x + 1/(1+math.Exp(1-float64(k[0])*x+float64(k[0])*y-float64(k[1])*z)), -y + 1/(1+math.Exp(float64(k[2])-float64(k[0])*x-float64(k[3])*y)), float64(k[4]), 0
		},
		Start: [4]float32{0.0915, 0.00266, 0}, Step: 0.05, RingRadius: 1.5, Pose: [3]float64{-29, 34, 0},
		Source: "Yoshikawa, Ono, Ueta, NOLTA 14 (2023) 366", Check: FlowCheckRead,
	},
	{
		Key: "blinkingvortex", Label: "Blinking Vortex", Family: FamilyPhysics, Set: "driven", Ring: "stir",
		Constants: []FlowConstant{{"b", "b", 0.5, 0.35, 0.65, 0.001}, {"core", "core", 0.1, 0.07, 0.2, 0.001}, {"omega", "ω", 2.0944, 1.5, 4, 0.005}},
		Equations: [4]string{
			"y*((1 + tanh(10*w))/2*(b^2/((1 - b*x)^2 + (b*y)^2 + core^2) - 1/((x - b)^2 + y^2 + core^2)) + (1 - tanh(10*w))/2*(b^2/((1 + b*x)^2 + (b*y)^2 + core^2) - 1/((x + b)^2 + y^2 + core^2)))",
			"(1 + tanh(10*w))/2*((x - b)/((x - b)^2 + y^2 + core^2) + b*(1 - b*x)/((1 - b*x)^2 + (b*y)^2 + core^2)) + (1 - tanh(10*w))/2*((x + b)/((x + b)^2 + y^2 + core^2) - b*(1 + b*x)/((1 + b*x)^2 + (b*y)^2 + core^2))",
			"omega", "",
		},
		Field: func(k []float32, x, y, _, w float64) (dx, dy, _, _ float64) {
			b, core, first := float64(k[0]), float64(k[1]), (1+math.Tanh(10*w))/2
			for _, part := range [2]float64{first, 1 - first} {
				own := (x-b)*(x-b) + y*y + core*core
				image := (1-b*x)*(1-b*x) + b*b*y*y + core*core
				dx += part * y * (b*b/image - 1/own)
				dy += part * ((x-b)/own + b*(1-b*x)/image)
				b = -b
			}
			return dx, dy, float64(k[2]), 0
		},
		Start: [4]float32{-0.0854, -0.052, 0}, Step: 0.01, RingRadius: 2.5, Pose: [3]float64{-29, 34, 0},
		Source: "H. Aref, J. Fluid Mech. 143 (1984) 1, https://doi.org/10.1017/s0022112084001233; as in dysts", Check: FlowCheckSecond,
		Corrected: "Each vortex has a core of a finite size, and gives way to the other in a moment and not at once. Aref's are points, and no step is short enough beside one.",
	},
	{
		Key: "tumor", Label: "Tumor and Immunity", Family: FamilyLife, Set: "life", Ring: "tumor",
		Constants: []FlowConstant{{"a", "a", 1, 0.7, 1.3, 0.002}, {"b", "b", 2.5, 1.8, 3.3, 0.005}, {"r", "r", 0.6, 0.42, 0.78, 0.002}, {"c", "c", 1.5, 1, 2, 0.005}, {"s", "s", 4.5, 3.1, 5.9, 0.01}, {"d", "d", 0.2, 0.14, 0.26, 0.0005}, {"k", "k", 0.5, 0.35, 0.65, 0.002}},
		Equations: [4]string{"x*(1 - x) - a*x*y - b*x*z", "r*y*(1 - y) - c*x*y", "s*x*z/(x + 1) - d*x*z - k*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return x*(1-x) - float64(k[0])*x*y - float64(k[1])*x*z, float64(k[2])*y*(1-y) - float64(k[3])*x*y, float64(k[4])*x*z/(x+1) - float64(k[5])*x*z - float64(k[6])*z, 0
		},
		Start: [4]float32{0.188, 0.0557, 0.128}, Step: 0.1, Pose: [3]float64{-29, 34, 0},
		Source: "Itik, Banks, IJBC 20 (2010) 71; as in arXiv 2309.04446", Check: FlowCheckSecond,
	},
	{
		Key: "genemotif", Label: "Three Genes", Family: FamilyLife, Set: "life", Ring: "genes",
		Constants: []FlowConstant{{"h", "h", 0.0045, 0.0031, 0.0059, 0.00001}},
		Equations: [4]string{"h/(y^3 + h) - x", "x^3*h/((x^3 + h)*(z^3 + h)) - y", "z^3*h/((z^3 + h)*(x^3 + h)) - z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0])/(y*y*y+float64(k[0])) - x, x*x*x*float64(k[0])/((x*x*x+float64(k[0]))*(z*z*z+float64(k[0]))) - y, z*z*z*float64(k[0])/((z*z*z+float64(k[0]))*(x*x*x+float64(k[0]))) - z, 0
		},
		Start: [4]float32{0.247, 0.385, 0.112}, Step: 0.01, Pose: [3]float64{0, 0, 0},
		Source: "Zhang and others, PLoS ONE 7 (2012) e39355", Check: FlowCheckRead,
	},
	{
		Key: "canard", Label: "Canard Spikes", Family: FamilyLife, Set: "life", Ring: "spikes",
		Constants: []FlowConstant{{"f", "f", 0.03, 0.021, 0.039, 0.0001}, {"a", "a", -1.00927, -1.3, -0.71, 0.002}, {"k", "k", 3, 2.1, 3.9, 0.01}},
		Equations: [4]string{"z", "-f*(x - a)", "(y + x - x^3/3 - z)/k", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return z, -float64(k[0]) * (x - float64(k[1])), (y + x - x*x*x/3 - z) / float64(k[2]), 0
		},
		Start: [4]float32{-1.22, 0.637, 0.0391}, Step: 0.1, Pose: [3]float64{-69, 0, 0},
		Source: "Ciszak, Balle, Piro, Marino, arXiv 2210.00872", Check: FlowCheckRead,
	},
	{
		Key: "willamowski", Label: "Willamowski-Rössler", Family: FamilyLife, Set: "life", Ring: "W-R",
		Constants: []FlowConstant{{"a", "a", 30, 21, 39, 0.1}, {"b", "b", 0.25, 0.17, 0.33, 0.001}, {"c", "c", 10, 7, 13, 0.02}, {"d", "d", 16.5, 12, 21, 0.05}, {"k", "k", 0.5, 0.35, 0.65, 0.002}},
		Equations: [4]string{"a*x - b*x^2 - x*y - x*z", "x*y - c*y", "-x*z + d*z - k*z^2", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0])*x - float64(k[1])*x*x - x*y - x*z, x*y - float64(k[2])*y, -x*z + float64(k[3])*z - float64(k[4])*z*z, 0
		},
		Start: [4]float32{2.69, 4.01, 25.8}, Step: 0.002, Pose: [3]float64{-29, 34, 0},
		Source: "Willamowski, Rössler, Z. Naturforsch. A 35 (1980) 317; as in arXiv 2511.02041", Check: FlowCheckSecond,
	},
}
