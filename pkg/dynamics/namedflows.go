package dynamics

import "math"

// NamedFlow is a published flow, described in one place: its constants, field,
// start and step, its equations as text, and where they were checked. The
// registries here and the models of pkg/attractor are made from it.
type NamedFlow struct {
	Key   string
	Label string
	// Family is what kind of flow it is, which the table is sorted by.
	Family FlowFamily
	// Set is the key of the FlowSet it was published in, whose members share a
	// position of the MODEL knob, and Ring its name on that set's own dial.
	Set, Ring string
	// Constants are its knobs after the step's, and what Field reads as k.
	Constants []FlowConstant
	// Equations are Field as text, in the names of Constants. A fourth is a
	// hidden state's, and a ring's third is its drive's rate (RingRadius).
	Equations [4]string
	Field     func(k []float32, x, y, z, w float64) (dx, dy, dz, dw float64)
	Start     [4]float32
	Step      float32
	// StepMax is the longest step its knob gives, twice Step when 0.
	StepMax float32
	// DrivePhase says the fourth of Equations is the rate of a drive whose phase,
	// in radians, Field gets as w.
	DrivePhase bool
	// RingRadius has it a driven flow of x and y, bent round a ring of that
	// radius by the drive's phase. Field gets the phase's cosine and sine as z
	// and w, and gives the drive's rate as dz.
	RingRadius float64
	// Pose is the side it opens on, in degrees about X, Y and Z.
	Pose [3]float64
	// Source is the paper, and Check how its equations were checked. Corrected
	// is what was changed in them, and why.
	Source    string
	Check     FlowCheck
	Corrected string

	step   float32
	values []float32
	hidden float32
}

// FlowConstant is one constant of a NamedFlow.
type FlowConstant struct {
	Name             string // in Equations, and in its knob's id
	Label            string
	Value            float32
	Least, Most, Per float32
}

// FlowFamily is what a flow is a model of, or was found by looking for.
type FlowFamily string

// The families, in the order of the table.
const (
	FamilyJerk      FlowFamily = "jerk"
	FamilyCircuit   FlowFamily = "circuit"
	FamilyQuadratic FlowFamily = "quadratic"
	FamilyRest      FlowFamily = "rest"
	FamilyPhysics   FlowFamily = "physics"
	FamilyLaser     FlowFamily = "laser"
	FamilyLife      FlowFamily = "life"
	FamilyFour      FlowFamily = "four"
)

// FlowSet is a set of flows published together: one position of the MODEL knob.
type FlowSet struct{ Key, Label string }

// FlowSets are the sets, in the order of the table.
var FlowSets = []FlowSet{
	{"circuit", "Sprott's Jerk Circuits"},
	{"memristor", "Memristor Circuits"},
	{"hj", "Sprott HJ2–HJ8"},
	{"m", "Casas-García M1–M10"},
	{"sl", "Sprott SL1–SL12"},
	{"ne", "Sprott NE3–NE17"},
	{"se", "Sprott SE1–SE23"},
	{"le", "Sprott LE1–LE9"},
	{"ce", "Sprott CE2–CE4"},
	{"es", "Sprott ES2–ES12"},
	{"nh", "Sprott NHA–NHI"},
	{"near", "Lorenz's Relatives"},
	{"vb", "Sprott VB5–VB24"},
	{"ie", "Faghani IE5, IE7"},
	{"short", "Short Equations"},
	{"hidden", "Hidden Attractors"},
	{"driven", "Driven Oscillators"},
	{"life", "Living Things"},
	{"hyperjerks", "Hyperjerks (4D)"},
	{"hyper", "Flows of Four Variables"},
}

// FlowCheck is how a flow's equations were checked.
type FlowCheck string

// The ways, best first.
const (
	FlowCheckRead     FlowCheck = "read"          // the paper itself was read
	FlowCheckSecond   FlowCheck = "second source" // another place prints the same
	FlowCheckExponent FlowCheck = "exponent"      // only its Lyapunov exponent agrees
	FlowCheckPage     FlowCheck = "one page"      // read on one page, which quotes a paper
)

// FlowPublished is what a paper gives as the largest Lyapunov exponent, for the
// tests to hold the flow to.
var FlowPublished = map[string]float64{
	"le1": 0.0717, "ce2": 0.125, "es8": 0.0323, "es10": 0.042, "es11": 0.0283,
	"ne16": 0.0607, "ne17": 0.2257, "se15": 0.0414, "se18": 0.1469,
	"sl1": 0.1889, "sl4": 0.239, "sl10": 0.028, "hj8": 0.0926,
	"circuitsine": 0.069, "hyperjerk": 0.157, "malasoma": 0.0769, "hyperxu": 1.0088, "m7": 4.28,
	"circuitmax": 0.093, "circuitsignminus": 0.162, "circuitsquare": 0.073, "circuittanh": 0.221, "hj2": 0.0605, "hj3": 0.0305,
	"hj4": 0.0429, "hj5": 0.0534, "hj6": 0.0419, "hj7": 0.0299, "m2": 5, "m3": 1.71,
	"m4": 2.39, "m6": 3.13, "m8": 1.06, "m9": 10.15, "m10": 0.44, "sl2": 0.2191,
	"sl3": 0.0734, "sl6": 0.1304, "sl7": 0.134, "sl8": 0.0337, "sl9": 0.0749, "sl11": 0.1401,
	"sl12": 0.0096, "ne3": 0.0522, "ne4": 0.0235, "ne6": 0.028, "ne7": 0.0252, "ne8": 0.0314,
	"ne9": 0.0504, "ne10": 0.0061, "ne11": 0.0706, "ne12": 0.0654, "ne13": 0.1028, "ne14": 0.0532,
	"ne15": 0.1101, "se1": 0.0377, "se2": 0.0804, "se3": 0.0711, "se4": 0.0434, "se6": 0.0638,
	"se8": 0.1412, "se9": 0.0203, "se10": 0.0963, "se11": 0.0801, "se13": 0.054, "se14": 0.0657,
	"se16": 0.0775, "se17": 0.0832, "se20": 0.2125, "se21": 0.0484, "se22": 0.0557, "le2": 0.0564,
	"le3": 0.0556, "le4": 0.0539, "le8": 0.0521, "le9": 0.0642, "ce3": 0.0345, "ce4": 0.1433,
	"es2": 0.0644, "es3": 0.0661, "es4": 0.056, "es5": 0.1242, "es6": 0.0294, "es9": 0.0388,
	"es12": 0.0068, "nha": 0.1127, "nhb": 0.1476, "nhc": 0.1028, "nhf": 0.1629, "nhg": 0.0389,
	"nhh": 0.1503, "nhi": 0.1575, "circuitabs": 0.0362, "se19": 0.0241, "se23": 0.0159, "ne5": 0.0168,
	"sl5": 0.0748, "sundarapandian": 5.0894, "vaidyanathancosh": 15.1121, "elhadjsprottflow": 2.6721, "sambas": 0.1425,
	"thinbutterfly": 0.1528, "fourwings": 0.409, "vb5": 0.1271, "vb6": 0.0717, "vb14": 0.151, "vb16": 0.0454,
	"vb17": 0.0947, "vb18": 0.1155, "vb19": 0.1183, "vb20": 0.2033, "vb21": 0.1107, "vb22": 0.0689,
	"vb23": 0.1223, "vb24": 0.1144, "ie5": 0.0887, "ie7": 0.0369, "cs4": 0.1191, "abslabyrinth": 0.2086,
	"ueda": 0.1034, "drivenseventh": 0.198, "hyperjerk7": 0.185, "hyperjerk10a": 0.37, "hyperjerk12": 0.141, "hyperjerk13": 0.132,
	"hyperjerk15": 0.031, "hyperniu": 1.4164, "hyperdadras": 1.844, "hyperwan": 2.108, "hyperli14": 1.2306, "hyperpang": 1.4106,
}

// NamedFlows are the flows, those of a family together and in it those of a set.
var NamedFlows = namedFlowsSorted(
	namedFlowsAlone, namedFlowsCircuits, namedFlowsJerk, namedFlowsNear, namedFlowsQuadratic,
	namedFlowsRest, namedFlowsShort, namedFlowsLater, namedFlowsDriven, namedFlowsFour,
)

// namedFlowsAlone are the ones in no set.
var namedFlowsAlone = []*NamedFlow{
	{
		Key: "malasoma", Label: "Malasoma", Family: FamilyJerk,
		Constants: []FlowConstant{{"a", "a", 2.03, 2.028, 2.084, 0.001}},
		Equations: [4]string{"y", "z", "-a*z + x*y^2 - x", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, z, -float64(k[0])*z + x*y*y - x, 0
		},
		Start: [4]float32{0, 0.96, 0}, Step: 0.04, Pose: [3]float64{0, 0, 0},
		Source: "Malasoma, Phys. Lett. A 264 (2000) 383; as in Sprott, IJBC 24 (2014) 1450009", Check: FlowCheckSecond,
	},
	{
		Key: "windmi", Label: "WINDMI", Family: FamilyJerk,
		Constants: []FlowConstant{{"a", "a", 0.7, 0.4, 1, 0.005}, {"b", "b", 2.5, 1, 8, 0.05}},
		Equations: [4]string{"y", "z", "-a*z - y + b - exp(x)", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, z, -float64(k[0])*z - y + float64(k[1]) - math.Exp(x), 0
		},
		Start: [4]float32{0, 0.8, 0}, Step: 0.05, Pose: [3]float64{0, 0, 0},
		Source: "Horton, Weigel, Sprott, Chaos 11 (2001) 507; as in Cevher, Tehnicki vjesnik 29 (2022) 504", Check: FlowCheckSecond,
	},

	{
		Key: "colpitts", Label: "Colpitts Oscillator", Family: FamilyCircuit,
		Constants: []FlowConstant{{"g", "g", 3.1623, 1.5, 10, 0.01}, {"Q", "Q", 1.4158, 0.8, 3, 0.01}, {"k", "k", 0.5, 0.2, 0.8, 0.005}},
		Equations: [4]string{"g/(Q*(1 - k))*(1 - exp(-y) + z)", "g/(Q*k)*z", "-Q*k*(1 - k)/g*(x + y) - z/Q", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			g, q, c := float64(k[0]), float64(k[1]), float64(k[2])
			return g / (q * (1 - c)) * (1 - math.Exp(-y) + z), g / (q * c) * z, -q*c*(1-c)/g*(x+y) - z/q, 0
		},
		Start: [4]float32{0.1, 0.1, 0}, Step: 0.02, Pose: [3]float64{0, 0, 0},
		Source: "Maggio, De Feo, Kennedy, IEEE Trans. Circuits Syst. I 46 (1999) 1118", Check: FlowCheckRead,
	},
	{
		Key: "muthuswamychua", Label: "Muthuswamy-Chua", Family: FamilyCircuit,
		Constants: []FlowConstant{{"alpha", "α", 0.6, 0.4, 0.8, 0.002}, {"beta", "β", 1.5, 1, 1.8, 0.002}, {"L", "L", 3, 2.5, 3.6, 0.005}},
		Equations: [4]string{"y", "-(x + beta*(z^2 - 1)*y)/L", "y - alpha*z - y*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y, -(x + float64(k[1])*(z*z-1)*y) / float64(k[2]), y - float64(k[0])*z - y*z, 0
		},
		Start: [4]float32{0.1, 0, 0.1}, Step: 0.05, Pose: [3]float64{-29, 34, 0},
		Source: "Muthuswamy, Chua, IJBC 20 (2010) 1567; as at analyticphysics.com and in Meier", Check: FlowCheckSecond,
	},
	{
		Key: "pikovskyrabinovich", Label: "Noise Generator", Family: FamilyCircuit,
		Constants: []FlowConstant{{"delta", "δ", 0.66, 0.3, 1, 0.005}, {"gamma", "γ", 0.2, 0.05, 0.4, 0.002}, {"alpha", "α", 0.1, -0.4, 0.8, 0.005}, {"beta", "β", 0, -0.2, 0.2, 0.005}, {"mu", "μ", 0.1, 0.04, 0.4, 0.005}},
		Equations: [4]string{"y - delta*z", "-x + 2*gamma*y + alpha*z + beta", "(x - z^3 + z)/mu", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return y - float64(k[0])*z, -x + 2*float64(k[1])*y + float64(k[2])*z + float64(k[3]), (x - z*z*z + z) / float64(k[4]), 0
		},
		Start: [4]float32{0.4, 0.4, 1}, Step: 0.02, Pose: [3]float64{-29, 34, 0},
		Source: "Pikovsky, Rabinovich, Dokl. Akad. Nauk SSSR 239 (1978) 301", Check: FlowCheckRead,
		Corrected: "At the paper's two sets of values, from its analog computer, these equations settle to a loop. The rates here are near them, and chaotic.",
	},
	{
		Key: "squid", Label: "RF SQUID", Family: FamilyCircuit,
		Constants: []FlowConstant{{"gamma", "γ", 0.024, 0, 0.1, 0.001}, {"beta", "β", 0.1369, 0.05, 0.3, 0.001}, {"omega", "ω", 0.5, 0.2, 0.9, 0.002}, {"dc", "dc", 0.36, 0, 0.5, 0.005}, {"ac", "ac", 0.16, 0, 0.3, 0.002}},
		Equations: [4]string{"y", "-gamma*y - x - beta*sin(tau*x) + dc + ac*z", "omega", ""},
		Field: func(k []float32, x, y, c, _ float64) (float64, float64, float64, float64) {
			return y, -float64(k[0])*y - x - float64(k[1])*math.Sin(2*math.Pi*x) + float64(k[3]) + float64(k[4])*c, float64(k[2]), 0
		},
		Start: [4]float32{0, 0, 0, 0}, Step: 0.05, RingRadius: 1.5, Pose: [3]float64{-29, 34, 0},
		Source: "Hizanidis, Lazarides, Tsironis, Chaos 28 (2018) 063117", Check: FlowCheckRead,
	},

	{
		Key: "xingyun", Label: "Liu Xing-Yun", Family: FamilyQuadratic,
		Constants: []FlowConstant{{"a", "a", 50, 40, 60, 0.1}, {"b", "b", 10, 6, 14, 0.05}, {"c", "c", 13, 9, 17, 0.05}, {"d", "d", 6, 2, 10, 0.05}},
		Equations: [4]string{"a*(y - x) + y*z^2", "b*(x + y) - x*z^2", "-c*z + d*y + x*y*z", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0])*(y-x) + y*z*z, float64(k[1])*(x+y) - x*z*z, -float64(k[2])*z + float64(k[3])*y + x*y*z, 0
		},
		Start: [4]float32{0.1, 0.2, 0.3}, Step: 0.0005, Pose: [3]float64{0, 69, 0},
		Source: "Liu Xing-Yun, Chin. Phys. Lett. 26 (2009) 090504; as at analyticphysics.com and in Meier", Check: FlowCheckSecond,
	},

	{
		Key: "stokesdrop", Label: "Stokes Drop", Family: FamilyPhysics,
		Constants: []FlowConstant{{"alpha", "α", 1, 0, 1, 0.01}, {"omega", "ω", 1.5, 0, 4, 0.02}, {"theta", "θ", 0.8639, 0, 1.57, 0.005}},
		Equations: [4]string{
			"0.5*(5*(x^2 + y^2 + z^2) - 3)*x/(1 + alpha) - x*((x^2 + alpha*y^2)/(1 + alpha) - z^2) - 0.5*omega*cos(theta)*y",
			"0.5*(5*(x^2 + y^2 + z^2) - 3)*alpha*y/(1 + alpha) - y*((x^2 + alpha*y^2)/(1 + alpha) - z^2) + 0.5*omega*(cos(theta)*x - sin(theta)*z)",
			"-0.5*(5*(x^2 + y^2 + z^2) - 3)*z - z*((x^2 + alpha*y^2)/(1 + alpha) - z^2) + 0.5*omega*sin(theta)*y", "",
		},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			a, o := float64(k[0]), float64(k[1])/2
			s, c := math.Sincos(float64(k[2]))
			f, e := (5*(x*x+y*y+z*z)-3)/2, (x*x+a*y*y)/(1+a)-z*z
			return f*x/(1+a) - x*e - o*c*y, f*a*y/(1+a) - y*e + o*(c*x-s*z), -f*z - z*e + o*s*y, 0
		},
		Start: [4]float32{0.2, 0.3, 0.1}, Step: 0.05, Pose: [3]float64{0, 69, 0},
		Source: "Stone, Nadim, Strogatz, J. Fluid Mech. 232 (1991) 629", Check: FlowCheckRead,
	},
	{
		Key: "stretchtwistfold", Label: "Stretch-Twist-Fold", Family: FamilyPhysics,
		Constants: []FlowConstant{{"alpha", "α", 0.2, 0, 2, 0.01}, {"beta", "β", 2, 0, 4, 0.01}},
		Equations: [4]string{"alpha*z - 8*x*y", "11*x^2 + 3*y^2 + z^2 + beta*x*z - 3", "-alpha*x + 2*y*z - beta*x*y", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			a, b := float64(k[0]), float64(k[1])
			return a*z - 8*x*y, 11*x*x + 3*y*y + z*z + b*x*z - 3, -a*x + 2*y*z - b*x*y, 0
		},
		Start: [4]float32{0.1, 0.2, 0.3}, Step: 0.01, Pose: [3]float64{-29, 34, 0},
		Source: "Bajer, Moffatt, J. Fluid Mech. 212 (1990) 337; as in Nonlinear Anal. Model. Control 28 (2023) 1020", Check: FlowCheckSecond,
	},
	{
		Key: "gissinger", Label: "Field Reversals", Family: FamilyPhysics,
		Constants: []FlowConstant{{"mu", "μ", 0.119, 0.05, 0.2, 0.0005}, {"nu", "ν", 0.1, 0.05, 0.15, 0.0005}, {"g", "g", 0.9, 0.5, 1.3, 0.005}},
		Equations: [4]string{"mu*x - z*y", "-nu*y + z*x", "g - z + x*y", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return float64(k[0])*x - z*y, -float64(k[1])*y + z*x, float64(k[2]) - z + x*y, 0
		},
		Start: [4]float32{1, -1, 0}, Step: 0.05, Pose: [3]float64{0, 0, 0},
		Source: "Gissinger, Eur. Phys. J. B 85 (2012) 137", Check: FlowCheckRead,
	},
	{
		Key: "gyro", Label: "Symmetric Gyro", Family: FamilyPhysics,
		Constants: []FlowConstant{{"a", "a", 100, 60, 140, 0.5}, {"beta", "β", 1, 0, 3, 0.02}, {"c1", "c1", 0.5, 0.2, 1, 0.005}, {"c2", "c2", 0.05, 0, 0.2, 0.001}, {"f", "f", 35.5, 28, 38, 0.02}, {"omega", "ω", 2, 1.5, 2.5, 0.005}},
		Equations: [4]string{"y", "-a*tan(x/2)/(2*cos(x/2)^2) - c1*y - c2*y^3 + (beta + f*w)*sin(x)", "omega", ""},
		Field: func(k []float32, x, y, _, s float64) (float64, float64, float64, float64) {
			h := math.Cos(x / 2)
			return y, -float64(k[0])*math.Tan(x/2)/(2*h*h) - float64(k[2])*y - float64(k[3])*y*y*y + (float64(k[1])+float64(k[4])*s)*math.Sin(x), float64(k[5]), 0
		},
		Start: [4]float32{-0.5, 1, 0, 0}, Step: 0.01, RingRadius: 3, Pose: [3]float64{-29, 34, 0},
		Source: "Chen, J. Sound Vib. 255 (2002) 719; as in Loembe Souamy and others, IJMNTA 14 (2025) 43", Check: FlowCheckSecond,
	},
	{
		Key: "blochfeedback", Label: "Spin Feedback", Family: FamilyPhysics,
		Constants: []FlowConstant{{"gamma", "γ", 35, 25, 40, 0.05}, {"delta", "δ", -1.26, -2, 0, 0.01}, {"c", "c", 0.173, 0.05, 0.4, 0.001}, {"T1", "T1", 5, 2, 10, 0.05}, {"T2", "T2", 2.5, 1, 5, 0.02}},
		Equations: [4]string{"delta*y + gamma*z*(x*sin(c) - y*cos(c)) - x/T2", "-delta*x - z + gamma*z*(x*cos(c) + y*sin(c)) - y/T2", "y - gamma*sin(c)*(x^2 + y^2) - (z - 1)/T1", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			g, d, t1, t2 := float64(k[0]), float64(k[1]), float64(k[3]), float64(k[4])
			s, c := math.Sincos(float64(k[2]))
			return d*y + g*z*(x*s-y*c) - x/t2, -d*x - z + g*z*(x*c+y*s) - y/t2, y - g*s*(x*x+y*y) - (z-1)/t1, 0
		},
		Start: [4]float32{0.1, 0.1, 0.1}, Step: 0.01, Pose: [3]float64{-29, 34, 0},
		Source: "Abergel, Phys. Lett. A 302 (2002) 17; as in arXiv nlin/0501004", Check: FlowCheckSecond,
	},

	{
		Key: "injectedlaser", Label: "Injected Laser", Family: FamilyLaser,
		Constants: []FlowConstant{{"K", "K", 0.6, 0.1, 1.2, 0.005}, {"omega", "ω", 1.1, 0, 2, 0.01}, {"alpha", "α", 2, 1, 4, 0.01}, {"B", "B", 0.015, 0, 0.05, 0.0005}, {"g", "g", 0.035, 0.01, 0.1, 0.0005}},
		Equations: [4]string{"K + z*x/2 - (alpha*z/2 - omega)*y", "z*y/2 + (alpha*z/2 - omega)*x", "-2*g*z - (1 + 2*B*z)*(x^2 + y^2 - 1)", ""},
		Field: func(k []float32, x, y, n, _ float64) (float64, float64, float64, float64) {
			turn := float64(k[2])*n/2 - float64(k[1])
			return float64(k[0]) + n*x/2 - turn*y, n*y/2 + turn*x, -2*float64(k[4])*n - (1+2*float64(k[3])*n)*(x*x+y*y-1), 0
		},
		Start: [4]float32{0.5, -0.5, 0}, Step: 0.04, Pose: [3]float64{-29, 34, 0},
		Source: "Krauskopf, Wieczorek, Lenstra, Appl. Phys. Lett. 77 (2000) 1611", Check: FlowCheckRead,
	},
	{
		Key: "laserfeedback", Label: "Laser with Feedback", Family: FamilyLaser,
		Constants: []FlowConstant{{"r1", "r1", 200, 100, 300, 1}, {"r2", "r2", 6, 4, 8, 0.02}, {"k1", "k1", 12, 9, 15, 0.02}, {"p0", "p0", 1.208, 1.15, 1.25, 0.0005}, {"B0", "B0", 0.1246, 0.12, 0.13, 0.00005}, {"B1", "B1", 0.555, 0.5, 0.6, 0.0005}},
		Equations: [4]string{"-r1*x*(1 + k1*z^2/25 - p0*y)", "-y - x*y + 1", "-r2*(z - 5*B0 + 5*B1*x)", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			return -float64(k[0]) * x * (1 + float64(k[2])*z*z/25 - float64(k[3])*y), -y - x*y + 1, -float64(k[1]) * (z - 5*float64(k[4]) + 5*float64(k[5])*x), 0
		},
		Start: [4]float32{0.05, 0.95, 0.5}, Step: 0.004, Pose: [3]float64{-69, 0, 0},
		Source: "Meucci, Euzzor, Arecchi, Ginoux, IJBC 31 (2021) 2130013", Check: FlowCheckRead,
		Corrected: "z is five times the paper's, or the figure would be flat.",
	},

	{
		Key: "calcium", Label: "Calcium Waves", Family: FamilyLife,
		Constants: []FlowConstant{{"r", "r", 0.626, 0.4, 0.8, 0.0005}, {"kc", "kc", 3000, 2000, 4000, 5}, {"kp", "kp", 50, 40, 60, 0.1}, {"ko", "ko", 10, 8, 12, 0.02}},
		Equations: [4]string{
			"kc*z^4/(z^4 + 0.0016)*(0.69*x/(x + 0.69)^2)^3*y + y - kp*x^2/(x^2 + 0.04) + 4*r + 1 - ko*x",
			"kp*x^2/(x^2 + 0.04) - kc*z^4/(z^4 + 0.0016)*(0.69*x/(x + 0.69)^2)^3*y - y",
			"4*r*x/(x + 1) - 2*z", "",
		},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			r, i := float64(k[0]), z*z*z*z
			gate := 0.69 * x / ((x + 0.69) * (x + 0.69))
			out := float64(k[1])*i/(i+0.0016)*gate*gate*gate*y + y
			in := float64(k[2]) * x * x / (x*x + 0.04)
			return out - in + 4*r + 1 - float64(k[3])*x, in - out, 4*r*x/(x+1) - 2*z, 0
		},
		Start: [4]float32{0.2, 3, 0.2}, Step: 0.004, Pose: [3]float64{0, 0, 0},
		Source: "Shen, Larter, Cell Calcium 17 (1995) 225; as in Perc, Marhl, Biophys. Chem. 104 (2003) 509", Check: FlowCheckRead,
	},
	{
		Key: "neuronsadapting", Label: "Adapting Neurons", Family: FamilyLife,
		Constants: []FlowConstant{{"I", "I", 3.2, 2.5, 4, 0.005}, {"J", "J", 20, 15, 25, 0.05}, {"beta", "β", 1, 0.6, 1.4, 0.005}, {"D", "D", 1, 0.5, 1.5, 0.005}, {"T", "T", 10, 6, 15, 0.05}},
		Equations: [4]string{"D/(pi*(1 + beta)) + 2*x*y", "y^2 - (pi*x)^2 + I + J*x - z", "(-(1 + beta)*z + beta*(I + J*x))/T", ""},
		Field: func(k []float32, x, y, z, _ float64) (float64, float64, float64, float64) {
			in, b := float64(k[0])+float64(k[1])*x, float64(k[2])
			return float64(k[3])/(math.Pi*(1+b)) + 2*x*y, y*y - math.Pi*math.Pi*x*x + in - z, (-(1+b)*z + b*in) / float64(k[4]), 0
		},
		Start: [4]float32{0.2, -0.5, 6}, Step: 0.005, Pose: [3]float64{0, 69, 0},
		Source: "Pietras, Clusella, Montbrio, Phys. Rev. E 111 (2025) 014422", Check: FlowCheckRead,
	},

	{
		Key: "hyperxu", Label: "Hyper-Xu (4D)", Family: FamilyFour,
		Constants: []FlowConstant{{"a", "a", 10, 8, 12, 0.02}, {"b", "b", 40, 35, 45, 0.05}, {"c", "c", 2.5, 2, 3, 0.005}, {"r", "r", 16, 12, 20, 0.02}, {"d", "d", 2, 1, 3, 0.01}},
		Equations: [4]string{"a*(y - x) + w", "b*x + r*x*z", "-c*z - x*y", "x*z - d*y"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			return float64(k[0])*(y-x) + w, float64(k[1])*x + float64(k[3])*x*z, -float64(k[2])*z - x*y, x*z - float64(k[4])*y
		},
		Start: [4]float32{0.5, -0.5, -0.5, 0}, Step: 0.004, Pose: [3]float64{0, 0, 0},
		Source: "Xu and others 2009; as in Vaidyanathan, IJAIT 3 (2013) 23", Check: FlowCheckSecond,
	},
	{
		Key: "hyperlu", Label: "Hyper-Lü (4D)", Family: FamilyFour,
		Constants: []FlowConstant{{"a", "a", 36, 33, 39, 0.05}, {"b", "b", 3, 2.5, 3.5, 0.005}, {"c", "c", 20, 18, 22, 0.02}, {"d", "d", 1, -0.3, 1.15, 0.01}},
		Equations: [4]string{"a*(y - x) + w", "-x*z + c*y", "x*y - b*z", "x*z + d*w"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			return float64(k[0])*(y-x) + w, -x*z + float64(k[2])*y, x*y - float64(k[1])*z, x*z + float64(k[3])*w
		},
		Start: [4]float32{5, 8, 12, 0}, Step: 0.003, Pose: [3]float64{0, 69, 0},
		Source: "Chen, Lu, Lu, Yu, Physica A 364 (2006) 103; as in Vaidyanathan, IJCSES 3 (2012)", Check: FlowCheckSecond,
	},
	{
		Key: "hyperjerk", Label: "Hyperjerk (4D)", Family: FamilyFour,
		Constants: []FlowConstant{{"a", "a", 1, 0.95, 1.7, 0.005}, {"b", "b", 3, 2.5, 3.5, 0.005}, {"c", "c", 1, 0.7, 1.3, 0.005}},
		Equations: [4]string{"y", "z", "w", "-a*w - exp(z) - b*y - c*x"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			return y, z, w, -float64(k[0])*w - math.Exp(z) - float64(k[1])*y - float64(k[2])*x
		},
		Start: [4]float32{-7.4, 0, 0, 0.1}, Step: 0.02, Pose: [3]float64{0, 0, 0},
		Source: "Dalkiran, Sprott, IJBC 26 (2016) 1650189", Check: FlowCheckRead,
	},
	{
		Key: "matsumoto", Label: "Hyperchaos Circuit (4D)", Family: FamilyFour,
		Constants: []FlowConstant{{"a", "a", 2, 1.5, 2.5, 0.005}, {"b", "b", 20, 16, 24, 0.05}, {"c", "c", 1, 0.8, 1.2, 0.002}, {"d", "d", 1.5, 1.2, 1.8, 0.005}},
		Equations: [4]string{
			"a*(3*(y - x) - 1.6*(abs(y - x + 1) - abs(y - x - 1)) - z)",
			"-b*(3*(y - x) - 1.6*(abs(y - x + 1) - abs(y - x - 1)) + w)", "c*(x + z)", "d*y",
		},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			v := y - x
			g := 3*v - 1.6*(math.Abs(v+1)-math.Abs(v-1))
			return float64(k[0]) * (g - z), -float64(k[1]) * (g + w), float64(k[2]) * (x + z), float64(k[3]) * y
		},
		Start: [4]float32{0.1, 0.1, 0.1, 0.1}, Step: 0.01, Pose: [3]float64{-69, 0, 0},
		Source: "Matsumoto, Chua, Kobayashi, IEEE Trans. Circuits Syst. 33 (1986) 1143; as in Meier", Check: FlowCheckSecond,
	},
	{
		Key: "lorenz96", Label: "Lorenz-96 (4D)", Family: FamilyFour,
		Constants: []FlowConstant{{"F", "F", 20, 13, 30, 0.05}},
		Equations: [4]string{"(y - z)*w - x + F", "(z - w)*x - y + F", "(w - x)*y - z + F", "(x - y)*z - w + F"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			f := float64(k[0])
			return (y-z)*w - x + f, (z-w)*x - y + f, (w-x)*y - z + f, (x-y)*z - w + f
		},
		Start: [4]float32{1, 2, 3, 4}, Step: 0.005, Pose: [3]float64{0, 0, 0},
		Source: "Lorenz, ECMWF Seminar on Predictability I (1996); as in Wikipedia", Check: FlowCheckSecond,
	},
	{
		Key: "henonheiles", Label: "Hénon-Heiles (4D)", Family: FamilyFour,
		Constants: []FlowConstant{{"lambda", "λ", 1, 0, 1, 0.005}},
		Equations: [4]string{"z", "w", "-x - 2*lambda*x*y", "-y - lambda*(x^2 - y^2)"},
		Field: func(k []float32, x, y, z, w float64) (float64, float64, float64, float64) {
			a := float64(k[0])
			return z, w, -x - 2*a*x*y, -y - a*(x*x-y*y)
		},
		Start: [4]float32{0, 0.1, 0.5, 0.24}, Step: 0.05, Pose: [3]float64{0, 0, 0},
		Source: "Henon, Heiles, Astron. J. 69 (1964) 73; as in Wikipedia", Check: FlowCheckSecond,
	},
}
