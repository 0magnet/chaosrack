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
			"y*((1 + 20*w/sqrt(1 + 400*w*w))/2*(b^2/((1 - b*x)^2 + (b*y)^2 + core^2) - 1/((x - b)^2 + y^2 + core^2)) + (1 - 20*w/sqrt(1 + 400*w*w))/2*(b^2/((1 + b*x)^2 + (b*y)^2 + core^2) - 1/((x + b)^2 + y^2 + core^2)))",
			"(1 + 20*w/sqrt(1 + 400*w*w))/2*((x - b)/((x - b)^2 + y^2 + core^2) + b*(1 - b*x)/((1 - b*x)^2 + (b*y)^2 + core^2)) + (1 - 20*w/sqrt(1 + 400*w*w))/2*((x + b)/((x + b)^2 + y^2 + core^2) - b*(1 + b*x)/((1 + b*x)^2 + (b*y)^2 + core^2))",
			"omega", "",
		},
		Field: func(k []float32, x, y, _, w float64) (dx, dy, _, _ float64) {
			b, core, first := float64(k[0]), float64(k[1]), (1+driveSide(w))/2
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
		Key: "blinkingrotlet", Label: "Blinking Rotlet", Family: FamilyPhysics, Set: "driven", Ring: "rotlet",
		Constants: []FlowConstant{{"b", "b", 0.53, 0.37, 0.69, 0.001}, {"core", "core", 0.15, 0.1, 0.3, 0.001}, {"omega", "ω", 2.0944, 1.5, 4, 0.005}},
		Equations: [4]string{
			"(1 + 20*w/sqrt(1 + 400*w*w))/2*y*(" + rotletAlong("-") + ") + (1 - 20*w/sqrt(1 + 400*w*w))/2*y*(" + rotletAlong("+") + ")",
			"(1 + 20*w/sqrt(1 + 400*w*w))/2*(" + rotletUp("-", "b") + ") + (1 - 20*w/sqrt(1 + 400*w*w))/2*(" + rotletUp("+", "(-b)") + ")",
			"omega", "",
		},
		Field: func(k []float32, x, y, _, w float64) (dx, dy, _, _ float64) {
			b, core, first := float64(k[0]), float64(k[1]), (1+driveSide(w))/2
			r := x*x + y*y
			for _, part := range [2]float64{first, 1 - first} {
				own, image := (x-b)*(x-b)+y*y+core*core, 1+b*b*r-2*b*x
				pull := (1-r)*(1-b*b*r)/(image*image) + 1/image
				turn := (1 + b*b - 2*b*b*r) / image
				dx += part * y * (b*b*pull + turn - 1/own)
				dy += part * ((x-b)/own - b*(b*x-1)*pull - x*turn)
				b = -b
			}
			return dx, dy, float64(k[2]), 0
		},
		Start: [4]float32{0.28, -0.12, 0}, Step: 0.005, StepMax: 0.007, RingRadius: 2.5, Pose: [3]float64{-29, 34, 0},
		Source: "Meleshko, Aref, Phys. Fluids 8 (1996) 3215; as in dysts", Check: FlowCheckSecond,
		Corrected: "Each rod has a size, and gives way to the other in a moment and not at once. The paper's are points.",
	},
	{
		Key: "doublegyre", Label: "Double Gyre", Family: FamilyPhysics, Set: "driven", Ring: "gyre",
		Constants: []FlowConstant{{"a", "a", 0.1, 0.07, 0.13, 0.0002}, {"epsilon", "ε", 0.1, 0, 0.4, 0.001}, {"omega", "ω", 0.6283, 0.44, 0.82, 0.002}},
		Equations: [4]string{
			"-a*pi*sin(pi*x*(1 + epsilon*w*(x - 2)))*cos(pi*y)",
			"a*pi*cos(pi*x*(1 + epsilon*w*(x - 2)))*sin(pi*y)*(1 + 2*epsilon*w*(x - 1))",
			"omega", "",
		},
		Field: func(k []float32, x, y, _, w float64) (float64, float64, float64, float64) {
			a, e := float64(k[0])*math.Pi, float64(k[1])*w
			sin, cos := sincosPi(x * (1 + e*(x-2)))
			up, along := sincosPi(y)
			return -a * sin * along, a * cos * up * (1 + 2*e*(x-1)), float64(k[2]), 0
		},
		Start: [4]float32{1.1, 0.5, 0}, Step: 0.05, RingRadius: 1, Pose: [3]float64{-29, 34, 0},
		Source: "Shadden, Lekien, Marsden, Physica D 212 (2005) 271; as in dysts", Check: FlowCheckSecond,
	},
	{
		Key: "squirmer", Label: "Interior Squirmer", Family: FamilyPhysics, Set: "driven", Ring: "squirm",
		Constants: []FlowConstant{{"a", "a", 0.5, 0.35, 0.65, 0.001}, {"g", "g", 0.5, 0.35, 0.65, 0.001}, {"omega", "ω", 2.0944, 1.5, 4, 0.005}},
		Equations: [4]string{
			"(1 + 20*w/sqrt(1 + 400*w*w))/2*a*((x^2 + y^2 - 1)*(" + squirmSlopeIm + ") - 2*y*(" + squirmRe + ")) + (1 - 20*w/sqrt(1 + 400*w*w))/2*g*((x^2 + y^2 - 1)*(" + squirmSlopeRe + ") + 2*y*(" + squirmIm + "))",
			"(1 + 20*w/sqrt(1 + 400*w*w))/2*a*((x^2 + y^2 - 1)*(" + squirmSlopeRe + ") + 2*x*(" + squirmRe + ")) - (1 - 20*w/sqrt(1 + 400*w*w))/2*g*((x^2 + y^2 - 1)*(" + squirmSlopeIm + ") + 2*x*(" + squirmIm + "))",
			"omega", "",
		},
		Field: func(k []float32, x, y, _, w float64) (dx, dy, _, _ float64) {
			first := (1 + driveSide(w)) / 2
			a, g := first*float64(k[0]), (1-first)*float64(k[1])
			wall, power := x*x+y*y-1, complex(1, 0)
			var all, slopes complex128
			for n := 1; n <= 5; n++ {
				slopes += complex(float64(n), 0) * power
				power *= complex(x, y)
				all += power
			}
			dx = a*(wall*imag(slopes)-2*y*real(all)) + g*(wall*real(slopes)+2*y*imag(all))
			dy = a*(wall*real(slopes)+2*x*real(all)) - g*(wall*imag(slopes)+2*x*imag(all))
			return dx, dy, float64(k[2]), 0
		},
		Start: [4]float32{0.1, 0.01, 0}, Step: 0.01, RingRadius: 2.5, Pose: [3]float64{-29, 34, 0},
		Source: "Blake, Bull. Aust. Math. Soc. 5 (1971) 255; as in dysts", Check: FlowCheckSecond,
		Corrected: "The two ways its skin moves give way to each other in a moment and not at once.",
	},
	{
		Key: "lidcavity", Label: "Lid-Driven Cavity", Family: FamilyPhysics, Set: "driven", Ring: "lid",
		Constants: []FlowConstant{{"p", "p", 9.928, 6.9, 12.9, 0.02}, {"q", "q", 8.349, 5.8, 10.9, 0.02}, {"omega", "ω", 5.712, 4, 7.4, 0.01}},
		Equations: [4]string{
			"20*w/sqrt(1 + 400*w*w)*p*2/(pi/3 + sinh(pi/3))*sin(pi/6*(x + 3))*(" + lidAlong("pi/6") + ") + q*2/(2*pi/3 + sinh(2*pi/3))*sin(pi/3*(x + 3))*(" + lidAlong("pi/3") + ")",
			"20*w/sqrt(1 + 400*w*w)*p*2/(pi/3 + sinh(pi/3))*pi/6*cos(pi/6*(x + 3))*(" + lidUp("pi/6") + ") + q*2/(2*pi/3 + sinh(2*pi/3))*pi/3*cos(pi/3*(x + 3))*(" + lidUp("pi/3") + ")",
			"omega", "",
		},
		Field: func(k []float32, x, y, _, w float64) (dx, dy, _, _ float64) {
			sin, cos := sincosPi((x + 3) / 6)
			shy, chy := sinhcosh(math.Pi / 6 * y)
			for n, u := range [2]float64{driveSide(w) * float64(k[0]), float64(k[1])} {
				m, sh, ch := lidWaves[n].m, lidWaves[n].sinh, lidWaves[n].cosh
				u *= lidWaves[n].share
				dx += u * sin * (ch*(m*y*chy+shy) - m*sh*shy)
				dy += u * m * cos * (sh*chy - ch*y*shy)
				// The second wave is twice as fine.
				sin, cos = 2*sin*cos, 1-2*sin*sin
				shy, chy = 2*shy*chy, 1+2*shy*shy
			}
			return dx, dy, float64(k[2]), 0
		},
		Start: [4]float32{0.967, 0.184, 0}, Step: 0.01, RingRadius: 5, Pose: [3]float64{-29, 34, 0},
		Source: "Grover, Ross, Stremler, Kumar, Chaos 22 (2012) 043135; as in dysts", Check: FlowCheckSecond,
		Corrected: "The lids turn about in a moment and not at once.",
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

// rotletAlong and rotletUp are what the rod at b, or for the side "+" at -b,
// does along x (without its y) and along y.
func rotletAlong(side string) string {
	return "b^2*" + rotletPull(side) + " + " + rotletTurn(side) + " - 1/" + rotletOwn(side)
}

func rotletUp(side, b string) string {
	return "(x " + side + " b)/" + rotletOwn(side) + " - " + b + "*(" + b + "*x - 1)*" + rotletPull(side) + " - x*" + rotletTurn(side)
}

func rotletOwn(side string) string { return "((x " + side + " b)^2 + y^2 + core^2)" }

func rotletImage(side string) string { return "(1 + b^2*(x^2 + y^2) " + side + " 2*b*x)" }

func rotletPull(side string) string {
	return "((1 - x^2 - y^2)*(1 - b^2*(x^2 + y^2))/" + rotletImage(side) + "^2 + 1/" + rotletImage(side) + ")"
}

func rotletTurn(side string) string {
	return "(1 + b^2 - 2*b^2*(x^2 + y^2))/" + rotletImage(side)
}

// The sum of the first five powers of x + iy, and of its slopes n(x + iy)^(n-1).
const (
	squirmRe      = "x + x^2 - y^2 + x^3 - 3*x*y^2 + x^4 - 6*x^2*y^2 + y^4 + x^5 - 10*x^3*y^2 + 5*x*y^4"
	squirmIm      = "y + 2*x*y + 3*x^2*y - y^3 + 4*x^3*y - 4*x*y^3 + 5*x^4*y - 10*x^2*y^3 + y^5"
	squirmSlopeRe = "1 + 2*x + 3*x^2 - 3*y^2 + 4*x^3 - 12*x*y^2 + 5*x^4 - 30*x^2*y^2 + 5*y^4"
	squirmSlopeIm = "2*y + 6*x*y + 12*x^2*y - 4*y^3 + 20*x^3*y - 20*x*y^3"
)

// lidAlong and lidUp are how a wave of m along the cavity goes over its height.
func lidAlong(m string) string {
	return "cosh(" + m + ")*(" + m + "*y*cosh(" + m + "*y) + sinh(" + m + "*y)) - " + m + "*sinh(" + m + ")*sinh(" + m + "*y)"
}

func lidUp(m string) string {
	return "sinh(" + m + ")*cosh(" + m + "*y) - cosh(" + m + ")*y*sinh(" + m + "*y)"
}

// lidWaves are the cavity's two waves along it, with what each takes of its lid.
var lidWaves = [2]lidWave{lidWaveOf(1), lidWaveOf(2)}

type lidWave struct{ m, sinh, cosh, share float64 }

func lidWaveOf(n float64) lidWave {
	m := n * math.Pi / 6
	return lidWave{m, math.Sinh(m), math.Cosh(m), 2 / (2*m + math.Sinh(2*m))}
}

// driveSide is which half of its turn a drive is in, 1 or -1, and goes from one
// to the other in a moment. A root costs a page much less than a tanh.
func driveSide(w float64) float64 { return 20 * w / math.Sqrt(1+400*w*w) }

// sincosPi is math.Sincos(math.Pi*x) in a third of its time on a page, where
// a trail takes a hundred thousand of them a frame. It is off by 1e-13.
func sincosPi(x float64) (sin, cos float64) {
	quarter := math.Floor(2*x + 0.5)
	r := (x - quarter/2) * math.Pi
	q := r * r
	sin = r * (1 - q*(1./6)*(1-q*(1./20)*(1-q*(1./42)*(1-q*(1./72)*(1-q*(1./110)*(1-q*(1./156)))))))
	cos = 1 - q*(1./2)*(1-q*(1./12)*(1-q*(1./30)*(1-q*(1./56)*(1-q*(1./90)*(1-q*(1./132)*(1-q*(1./182)))))))
	switch int64(quarter) & 3 {
	case 1:
		return cos, -sin
	case 2:
		return -sin, -cos
	case 3:
		return -cos, sin
	}
	return sin, cos
}

// sinhcosh is math.Sinh and math.Cosh of an x between -2 and 2, off by 1e-9.
func sinhcosh(x float64) (sinh, cosh float64) {
	q := x * x
	sinh = x * (1 + q*(1./6)*(1+q*(1./20)*(1+q*(1./42)*(1+q*(1./72)*(1+q*(1./110)*(1+q*(1./156)*(1+q*(1./210))))))))
	cosh = 1 + q*(1./2)*(1+q*(1./12)*(1+q*(1./30)*(1+q*(1./56)*(1+q*(1./90)*(1+q*(1./132)*(1+q*(1./182)))))))
	return sinh, cosh
}
