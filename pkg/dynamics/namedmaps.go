package dynamics

import (
	"math"
	"strconv"
)

// NamedMap is a published map, described in one place as a NamedFlow is.
type NamedMap struct {
	Key   string
	Label string
	// Set is the key of the FlowSet of MapSets it stands in, and Ring its name
	// on that set's dial.
	Set, Ring string
	// Constants are its knobs, and what Step reads as k.
	Constants []FlowConstant
	// Equations are Step as text, in the names of Constants. A third left empty
	// is 0.
	Equations [3]string
	Step      func(k []float32, x, y, z float64) (float64, float64, float64)
	Start     [3]float64
	// Orbits are how many run at once, each from its place of Spread, when it is
	// more than one. Settles is that they have something to settle on.
	Orbits  int
	Spread  func(i, n int) [3]float64
	Settles bool
	// Wanders is MapSys's.
	Wanders bool
	// Regular says why its orbit from Start is no chaos, for one that is
	// drawn for something else.
	Regular string
	// Source, Check and Corrected are a NamedFlow's.
	Source    string
	Check     FlowCheck
	Corrected string

	values []float32
}

// MapSets are the sets, in the order of the table.
var MapSets = []FlowSet{
	{"onemap", "One-Dimensional Maps"},
	{"bend", "Hénon's Relatives"},
	{"sine", "Maps of Sines"},
	{"fold", "Folds and Drives"},
	{"keep", "Area-Keeping Maps"},
}

var namedMapByKey = map[string]*NamedMap{}

// NamedMapFor is the table's map of that key, or nil.
func NamedMapFor(key string) *NamedMap { return namedMapByKey[key] }

// namedMapsRegister puts the table's maps in the registries the rest reads.
func namedMapsRegister() {
	for _, m := range NamedMaps {
		m.values = make([]float32, len(m.Constants))
		knobs := make([]Param, len(m.Constants))
		for i, c := range m.Constants {
			m.values[i] = c.Value
			knobs[i] = Param{m.Key + "-" + c.Name, c.Label, &m.values[i], c.Value, c.Least, c.Most, c.Per}
		}
		namedMapByKey[m.Key] = m
		params[m.Key] = knobs
		mapSystems[m.Key] = MapSys{
			Step:   func(x, y, z float64) (float64, float64, float64) { return m.Step(m.values, x, y, z) },
			IC:     m.Start,
			Orbits: max(m.Orbits, 1), Seed: m.Spread, Settles: m.Settles, Wanders: m.Wanders,
		}
	}
}

// lineOrbits are how many values of its constant a map of one variable is
// drawn at, side by side.
const lineOrbits = 400

// lineMap is a map of one variable, y, drawn at every value of its constant a
// from a-s on the left, where x is -1, to a+s on the right. A tall one is wider.
func lineMap(key, label, ring string, start float64, constants []FlowConstant, equation string, source string, step func(k []float32, a, y float64) float64) *NamedMap {
	wide := 1.0
	switch key {
	case "rickermap", "rickerschreiber":
		wide = 3
	case "glendinningmap":
		wide = 0.5
	case "vghmap", "waveletmap", "sinesquaremap":
		wide = 2
	case "bellowsmap":
		wide = 4
	case "rickerclark":
		wide = 5
	case "rationalline":
		wide = 8
	}
	return &NamedMap{
		Key: key, Label: label, Set: "onemap", Ring: ring,
		Constants: constants, Equations: [3]string{"x", equation},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			return x, step(k, float64(k[0])+float64(k[1])*x/wide, y), 0
		},
		Start: [3]float64{0, start}, Orbits: lineOrbits, Settles: true,
		Spread: func(i, n int) [3]float64 {
			// Every other one from below, for a map alike on both sides of 0.
			return [3]float64{wide * (2*(float64(i)+0.5)/float64(n) - 1), start * float64(1-2*(i%2)*lineBelow(key))}
		},
		Source: source, Check: FlowCheckSecond,
	}
}

// lineBelow is 1 for a map that has a figure below 0 as above it.
func lineBelow(key string) int {
	if key == "cubicmap" || key == "wadamap" || key == "datmap" {
		return 1
	}
	return 0
}

// meierPage is the source of a map read on one page of Jürgen Meier's and
// nowhere else.
func meierPage(part string, page int) string {
	return "only on Jürgen Meier's page, http://www.3d-meier.de/" + part + "/Seite" + strconv.Itoa(page) + ".html"
}

// linePage is a lineMap that is only on that page.
func linePage(page int, m *NamedMap) *NamedMap {
	m.Source, m.Check = meierPage("tut19", page), FlowCheckPage
	return m
}

// turnsPart is what is left of v without its whole part.
func turnsPart(v float64) float64 { return v - math.Floor(v) }

// goldenTurn is the drive's part of a turn a step, the golden ratio's.
const goldenTurn = math.Phi - 1

// almostTwice doubles without the last digits of the number running out, as
// they do in some fifty steps at 2.
const almostTwice = 1.99999999

// around places orbits evenly on a line from (x, y) to there.
func around(x, y, toX, toY float64) func(i, n int) [3]float64 {
	return func(i, n int) [3]float64 {
		part := (float64(i) + 0.5) / float64(n)
		return [3]float64{x + (toX-x)*part, y + (toY-y)*part}
	}
}

// NamedMaps are the maps, a set's beside each other and in its dial's order.
var NamedMaps = []*NamedMap{
	lineMap("logisticmap", "Logistic Map", "logi", 0.51,
		[]FlowConstant{{"r", "r", 3.7, 0, 4, 0.001}, {"span", "span", 0.3, 0, 2, 0.001}}, "(r + span*x)*y*(1 - y)",
		"R. M. May, Nature 261 (1976), 459-467; as in Wikipedia and dysts",
		func(_ []float32, a, y float64) float64 { return a * y * (1 - y) }),
	lineMap("tentmap", "Tent Map", "tent", 0.51,
		[]FlowConstant{{"mu", "μ", 1.5, 0, 2, 0.001}, {"span", "span", 0.5, 0, 1, 0.001}}, "(mu + span*x)*min(y, 1 - y)",
		"Wikipedia, Tent map; as in dysts and Meier",
		func(_ []float32, a, y float64) float64 { return a * min(y, 1-y) }),
	lineMap("rickermap", "Ricker Map", "rick", 0.51,
		[]FlowConstant{{"r", "r", 2.8, 0, 5, 0.001}, {"span", "span", 0.9, 0, 2, 0.001}}, "y*exp(r + span*x/3 - y)",
		"W. E. Ricker, J. Fisheries Res. Board Can. 11 (1954), 559-623; as in dysts and Sprott's Chaos Data Generator",
		func(_ []float32, a, y float64) float64 { return y * math.Exp(a-y) }),
	lineMap("mousemap", "Mouse Map", "mous", 0.5,
		[]FlowConstant{{"beta", "β", -0.5, -1, 1, 0.001}, {"span", "span", 0.5, 0, 1, 0.001}, {"alpha", "α", 6.2, 1, 12, 0.01}}, "exp(-alpha*y^2) + beta + span*x",
		"Wikipedia, Gauss iterated map; as in dysts and Meier",
		func(k []float32, b, y float64) float64 { return math.Exp(-float64(k[2])*y*y) + b }),
	lineMap("chebyshevmap", "Chebyshev Map", "cheb", 0.51,
		[]FlowConstant{{"a", "a", 2, 0, 8, 0.001}, {"span", "span", 1, 0, 2, 0.001}}, "cos((a + span*x)*acos(max(-1, min(1, y))))",
		"T. Geisel and V. Fairen, Phys. Lett. A 105 (1984), 263-266; as in dysts and Meier",
		func(_ []float32, a, y float64) float64 { return math.Cos(a * math.Acos(max(-1, min(1, y)))) }),
	lineMap("circlemap", "Circle Map", "circ", 0.1,
		[]FlowConstant{{"K", "K", 5.7, 0, 12, 0.001}, {"span", "span", 3, 0, 6, 0.001}, {"omega", "Ω", 0.333, 0, 1, 0.001}},
		"y + omega + (K + span*x)/tau*sin(tau*y) - floor(y + omega + (K + span*x)/tau*sin(tau*y))",
		"V. I. Arnold's map, in Wikipedia, Arnold tongue; as in dysts",
		func(k []float32, a, y float64) float64 {
			return turnsPart(y + float64(k[2]) + a/(2*math.Pi)*math.Sin(2*math.Pi*y))
		}),
	lineMap("cubicmap", "Cubic Map", "cube", 0.1,
		[]FlowConstant{{"a", "a", 2.6, 0, 3, 0.001}, {"span", "span", 0.4, 0, 1.5, 0.001}}, "(a + span*x)*y*(1 - y^2)",
		"T. D. Rogers and D. C. Whitley, Math. Modelling 4 (1983), 9-25; as in Sprott's Chaos Data Generator and Meier", //nolint:misspell // the journal
		func(_ []float32, a, y float64) float64 { return a * y * (1 - y*y) }),
	lineMap("pinchersmap", "Pinchers Map", "pinc", 0.1,
		[]FlowConstant{{"s", "s", 2, 0.5, 5, 0.001}, {"span", "span", 1, 0, 2, 0.001}, {"c", "c", 0.5, 0, 1, 0.001}}, "abs(tanh((s + span*x)*(y - c)))",
		"A. B. Potapov and M. K. Ali, Phys. Lett. A 277 (2000), 310-322; as in Sprott's Chaos Data Generator and Meier",
		func(k []float32, a, y float64) float64 { return math.Abs(math.Tanh(a * (y - float64(k[2])))) }),
	lineMap("rationalline", "Rational Map (1D)", "rat", 0.5,
		[]FlowConstant{{"a", "a", 0.5, 0, 1, 0.001}, {"span", "span", 0.5, 0, 0.5, 0.001}}, "1/(0.1 + y^2) - (a + span*x/8)*y",
		"Lu and others 2004, as quoted by E. Zeraoulia and J. C. Sprott, Int. J. Bifurcation Chaos 21 (2011), https://doi.org/10.1142/S0218127411028325; as in Meier",
		func(_ []float32, a, y float64) float64 { return 1/(0.1+y*y) - a*y }),
	linePage(162, lineMap("intermittencymap", "Intermittency Map", "inter", 0.123,
		[]FlowConstant{{"a", "a", 0.6, 0.01, 0.99, 0.001}, {"span", "span", 0.35, 0, 0.5, 0.001}, {"epsilon", "ε", 0.01, 0, 0.5, 0.001}},
		"(1 + sign(a + span*x - y))/2*(epsilon + y + (1 - epsilon - a - span*x)*(y/(a + span*x))^2) + (1 + sign(y - a - span*x))/2*(y - a - span*x)/(1 - a - span*x)", "",
		func(k []float32, a, y float64) float64 {
			if y <= a {
				e := float64(k[2])
				return e + y + (1-e-a)*(y/a)*(y/a)
			}
			return (y - a) / (1 - a)
		})),
	linePage(163, lineMap("piecewisemap", "Piecewise Map", "piece", 0.123,
		[]FlowConstant{{"a", "a", 0.26, 0.01, 0.49, 0.001}, {"span", "span", 0.2, 0, 0.24, 0.001}},
		"(1 + sign(a + span*x - min(y, 1 - y)))/2*min(y, 1 - y)/(a + span*x) + (1 + sign(min(y, 1 - y) - a - span*x))/2*(min(y, 1 - y) - a - span*x)/(1/2 - a - span*x)", "",
		func(_ []float32, a, y float64) float64 {
			if y = min(y, 1-y); y < a {
				return y / a
			}
			return (y - a) / (0.5 - a)
		})),
	linePage(164, lineMap("iterativesine", "Iterative Sine Map", "isin", 0.123,
		[]FlowConstant{{"a", "a", 1.6, 0.1, 5, 0.001}, {"span", "span", 1.5, 0, 2, 0.001}}, "sin((a + span*x)*pi/y)", "",
		func(_ []float32, a, y float64) float64 { return math.Sin(a * math.Pi / y) })),
	linePage(172, lineMap("rickerclark", "Ricker-Clark Map", "clark", 0.51,
		[]FlowConstant{{"a", "a", 6, 0, 10, 0.001}, {"span", "span", 3.5, 0, 5, 0.001}, {"b", "b", 0.5, 0, 1, 0.001}}, "b*y + (1 - b)*y*exp((a + span*x/5)*(1 - y))", "",
		func(k []float32, a, y float64) float64 { b := float64(k[2]); return b*y + (1-b)*y*math.Exp(a*(1-y)) })),
	linePage(173, lineMap("rickerschreiber", "Ricker-Schreiber Map", "schr", 0.51,
		[]FlowConstant{{"a", "a", 4.4, 0, 6, 0.001}, {"span", "span", 0.55, 0, 3, 0.001}, {"b", "b", 0.9, 0, 2, 0.001}}, "b*y/(1 + b*y)*y*exp((a + span*x/3)*(1 - y))", "",
		func(k []float32, a, y float64) float64 {
			b := float64(k[2]) * y
			return b / (1 + b) * y * math.Exp(a*(1-y))
		})),
	linePage(174, lineMap("bellowsmap", "Bellows Map", "bell", 0.51,
		[]FlowConstant{{"a", "a", 6, 0, 40, 0.01}, {"span", "span", 5, 0, 10, 0.01}, {"b", "b", 6, 1, 12, 0.01}}, "(a + span*x/4)*y/(1 + y^b)", "",
		func(k []float32, a, y float64) float64 { return a * y / (1 + math.Pow(y, float64(k[2]))) })),
	linePage(175, lineMap("vghmap", "Varley-Gradwell-Hassell Map", "vgh", 0.51,
		[]FlowConstant{{"b", "b", 3, 0, 6, 0.001}, {"span", "span", 2, 0, 3, 0.001}, {"a", "a", 3, 0.1, 5, 0.001}, {"c", "c", 1, 0.1, 2, 0.001}},
		"a*y*((1 + sign(c - y))/2 + (1 + sign(y - c))/2*y^(-b - span*x/2))", "",
		func(k []float32, b, y float64) float64 {
			a := float64(k[2])
			if y <= float64(k[3]) {
				return a * y
			}
			return a * math.Pow(y, 1-b)
		})),
	linePage(177, lineMap("avrutinschanz", "Avrutin-Schanz Map", "avru", 0.1,
		[]FlowConstant{{"c", "c", 0.55, -1, 1.5, 0.001}, {"span", "span", 0.45, 0, 1, 0.001}, {"a", "a", 0.05, 0.01, 1, 0.001}, {"b", "b", 2.1, -2, 3, 0.001}},
		"(1 + sign(y))/2*(y - a) + (1 - sign(y))/2*(b*y + c + span*x)", "",
		func(k []float32, c, y float64) float64 {
			if y < 0 {
				return float64(k[3])*y + c
			}
			return y - float64(k[2])
		})),
	linePage(180, lineMap("sinelogistic", "Squared Sine Logistic Map", "sqlog", 0.123,
		[]FlowConstant{{"a", "a", 1.05, -0.5, 4, 0.001}, {"span", "span", 1.05, 0, 2, 0.001}, {"b", "b", 0.6, 0, 1, 0.001}}, "(a + span*x)*y*(1 - y) + b*sin(tau*y)^2", "",
		func(k []float32, a, y float64) float64 {
			s := math.Sin(2 * math.Pi * y)
			return a*y*(1-y) + float64(k[2])*s*s
		})),
	linePage(185, lineMap("schustermap", "Schuster Map", "schu", 0.123,
		[]FlowConstant{{"p", "p", 2, 0.5, 5, 0.001}, {"span", "span", 1, 0, 2, 0.001}, {"a", "a", 1, 0, 3, 0.001}}, "y + a*y^(p + span*x) - floor(y + a*y^(p + span*x))", "",
		func(k []float32, z, y float64) float64 { return turnsPart(y + float64(k[2])*math.Pow(y, z)) })),
	linePage(186, lineMap("glendinningmap", "Glendinning Map", "glen", 0.123,
		[]FlowConstant{{"c", "c", 0.1, -1, 3, 0.001}, {"span", "span", 0.2, 0, 2, 0.001}, {"a", "a", 0.5, 0, 1, 0.001}, {"b", "b", 2, 0, 3, 0.001}},
		"c + 2*span*x + a*min(y, 0) - b*sqrt(max(y, 0))", "",
		func(k []float32, c, y float64) float64 {
			return c + float64(k[2])*min(y, 0) - float64(k[3])*math.Sqrt(max(y, 0))
		})),
	linePage(195, lineMap("waveletmap", "Wavelet Map", "wave", 0.1,
		[]FlowConstant{{"a", "a", -0.25, -2, 2, 0.001}, {"span", "span", 1.75, 0, 2, 0.001}, {"b", "b", 2.1, 0, 3, 0.001}}, "b*(1 - y^2)*exp(-(y + a + span*x/2)^2/2)", "",
		func(k []float32, a, y float64) float64 { return float64(k[2]) * (1 - y*y) * math.Exp(-(y+a)*(y+a)/2) })),
	linePage(196, lineMap("wadamap", "Wada-Kitatsuji-Nishio Map", "wada", 0.1,
		[]FlowConstant{{"a", "a", 5.55, 4, 12, 0.001}, {"span", "span", 0.8, 0, 3, 0.001}, {"b", "b", 10, 9, 11, 0.001}, {"c", "c", 4.1, 3, 4.3, 0.001}}, "(a + span*x)*y^5 - b*y^3 + c*y", "",
		func(k []float32, a, y float64) float64 {
			s := y * y
			return y * (a*s*s - float64(k[2])*s + float64(k[3]))
		})),
	linePage(201, lineMap("datmap", "Double Tent Map", "dat", 0.123,
		[]FlowConstant{{"a", "a", 2.1, 0, 4, 0.001}, {"span", "span", 1.85, 0, 2, 0.001}}, "sign(y)*(1 - (a + span*x)*abs(abs(y) - 1/2))", "",
		func(_ []float32, a, y float64) float64 {
			return math.Copysign(1, y) * (1 - a*math.Abs(math.Abs(y)-0.5))
		})),
	linePage(203, lineMap("sinesquaremap", "Sine Square Map", "sinsq", 0.5,
		[]FlowConstant{{"a", "a", 2.9, 0, 5, 0.001}, {"span", "span", 1.1, 0, 2, 0.001}, {"b", "b", 1.8, 0, 3.14, 0.001}}, "(a + span*x/2)*sin(y - b)^2", "",
		func(k []float32, a, y float64) float64 { s := math.Sin(y - float64(k[2])); return a * s * s })),

	{
		Key: "lozi", Label: "Lozi Map", Set: "bend", Ring: "lozi",
		Constants: []FlowConstant{{"a", "a", 1.7, 1, 1.8, 0.001}, {"b", "b", 0.5, 0, 0.6, 0.001}},
		Equations: [3]string{"1 - a*abs(x) + y", "b*x"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			return 1 - float64(k[0])*math.Abs(x) + y, float64(k[1]) * x, 0
		},
		Start:  [3]float64{0.1, 0.1},
		Source: "R. Lozi, J. Phys. Colloques 39 C5 (1978), 9-10; as in Sprott's Chaos Data Generator", Check: FlowCheckSecond,
	},
	{
		Key: "multifold", Label: "Multifold Hénon Map", Set: "bend", Ring: "fold",
		Constants: []FlowConstant{{"a", "a", 4, 0, 6, 0.01}, {"b", "b", 0.9, -1, 1, 0.005}},
		Equations: [3]string{"1 - a*sin(x) + b*y", "x"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			return 1 - float64(k[0])*math.Sin(x) + float64(k[1])*y, x, 0
		},
		Start:  [3]float64{0.1, 0.1},
		Source: "E. Zeraoulia and J. C. Sprott, A two-dimensional discrete mapping with C-infinity multifold chaotic attractors, Electron. J. Theor. Phys. 5, No. 17 (2008), 111-124", Check: FlowCheckRead,
	},
	{
		Key: "minimalmap", Label: "Minimal Quadratic Map", Set: "bend", Ring: "min",
		Constants: []FlowConstant{{"a", "a", 0.7, 0, 1.6, 0.001}, {"b", "b", 0.9, -1, 1, 0.001}},
		Equations: [3]string{"1 - a*y^2 + b*x", "x"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			return 1 - float64(k[0])*y*y + float64(k[1])*x, x, 0
		},
		Start:  [3]float64{0.1, 0.1},
		Source: "E. Zeraoulia and J. C. Sprott, A minimal 2-D quadratic map with quasi-periodic route to chaos, Int. J. Bifurcation Chaos 18 (2008), 1567-1577", Check: FlowCheckRead,
	},
	{
		Key: "duffingmap", Label: "Duffing Map", Set: "bend", Ring: "duff",
		Constants: []FlowConstant{{"a", "a", 2.75, 2, 2.8, 0.001}, {"b", "b", 0.2, 0, 0.5, 0.001}},
		Equations: [3]string{"y", "-b*x + a*y - y^3"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			return y, -float64(k[1])*x + float64(k[0])*y - y*y*y, 0
		},
		Start:  [3]float64{0.51, 0.1},
		Source: "P. Holmes, Phil. Trans. R. Soc. A 292 (1979), 419-448; as in Wikipedia and dysts", Check: FlowCheckSecond,
	},
	{
		Key: "maynardsmith", Label: "Maynard Smith Map", Set: "bend", Ring: "smth",
		Constants: []FlowConstant{{"a", "a", 0.87, -0.5, 1, 0.001}, {"b", "b", 0.75, 0, 1.2, 0.001}},
		Equations: [3]string{"y", "a*y + b - x^2"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			return y, float64(k[0])*y + float64(k[1]) - x*x, 0
		},
		Start:  [3]float64{0, 0.1},
		Source: "J. Maynard Smith, Mathematical Ideas in Biology, Cambridge 1968; as in dysts and Meier", Check: FlowCheckSecond,
	},
	{
		Key: "forcedhenon", Label: "Forced Hénon Map", Set: "bend", Ring: "forc",
		Constants: []FlowConstant{{"a", "a", 1.15, 0, 1.3, 0.001}, {"b", "b", 0.05, 0, 0.3, 0.001}, {"epsilon", "ε", 0.3, 0, 0.5, 0.001}},
		Equations: [3]string{"a - x^2 + z + epsilon*cos(tau*y)", "y + (sqrt(5) - 1)/2 - floor(y + (sqrt(5) - 1)/2)", "b*x"},
		Step: func(k []float32, x, y, z float64) (float64, float64, float64) {
			return float64(k[0]) - x*x + z + float64(k[2])*math.Cos(2*math.Pi*y), turnsPart(y + goldenTurn), float64(k[1]) * x
		},
		Start:  [3]float64{0.1, 0.1},
		Source: "A. Yu. Jalnine, S. P. Kuznetsov and A. H. Osbaldestin, arXiv nlin/0506047", Check: FlowCheckRead,
	},
	{
		Key: "modifiedlozi", Label: "Modified Lozi Map", Set: "bend", Ring: "mlozi",
		Constants: []FlowConstant{{"a", "a", -1.8, -2, 1.5, 0.001}, {"b", "b", 0.3, -0.5, 0.5, 0.001}},
		Equations: [3]string{"1 + a*(abs(x) - y^2) + y", "b*x"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a, b := float64(k[0]), float64(k[1])
			return 1 + a*(math.Abs(x)-y*y) + y, b * x, 0
		},
		Start:  [3]float64{0.1, 0.1},
		Source: meierPage("tut19", 55), Check: FlowCheckPage,
	},
	{
		Key: "marottolorenz", Label: "Marotto-Lorenz Map", Set: "bend", Ring: "maro",
		Constants: []FlowConstant{{"a", "a", 2.5, 0, 3, 0.001}, {"b", "b", 2, 0, 3, 0.001}},
		Equations: [3]string{"(1 - a*x - b*y)*(a*x + b*y)", "x"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a, b := float64(k[0]), float64(k[1])
			return (1 - a*x - b*y) * (a*x + b*y), x, 0
		},
		Start:  [3]float64{0.1, 0.1},
		Source: meierPage("tut19", 129), Check: FlowCheckPage,
	},
	{
		Key: "businesscycle", Label: "Business Cycle Map", Set: "bend", Ring: "busi",
		Constants: []FlowConstant{{"a", "a", 1.15, 0, 1.5, 0.001}, {"b", "b", 0.6, 0, 1.6, 0.001}},
		Equations: [3]string{"x + y", "a*y - (a + 1)*y^3 - b*x"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a, b := float64(k[0]), float64(k[1])
			return x + y, a*y - (a+1)*y*y*y - b*x, 0
		},
		Start:  [3]float64{0.1, 0.1},
		Source: meierPage("tut19", 182), Check: FlowCheckPage,
	},
	{
		Key: "belykhline", Label: "Belykh Map (Signs)", Set: "bend", Ring: "bely",
		Constants: []FlowConstant{{"a", "a", 1.5, 0, 1.7, 0.001}, {"b", "b", 0.3, -0.5, 0.5, 0.001}},
		Equations: [3]string{"sign(x) - a*x + b*y", "x"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a, b := float64(k[0]), float64(k[1])
			return math.Copysign(1, x) - a*x + b*y, x, 0
		},
		Start:  [3]float64{0.1, 0.1},
		Source: meierPage("tut19", 200), Check: FlowCheckPage,
	},
	{
		Key: "kanekolozi", Label: "Kaneko's Map", Set: "bend", Ring: "kane",
		Constants: []FlowConstant{{"a", "a", 0.1, -0.5, 0.9, 0.001}, {"d", "d", 1.23, 0, 2, 0.001}},
		Equations: [3]string{"a*x + (1 - a)*(1 - d*abs(y))", "x"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a, d := float64(k[0]), float64(k[1])
			return a*x + (1-a)*(1-d*math.Abs(y)), x, 0
		},
		Start:  [3]float64{0.1, 0.1},
		Source: meierPage("tut5", 18), Check: FlowCheckPage,
	},

	{
		Key: "svensson", Label: "Svensson", Set: "sine", Ring: "sven",
		Constants: []FlowConstant{{"a", "a", 1.5, -3, 3, 0.001}, {"b", "b", -1.8, -3, 3, 0.001}, {"c", "c", 1.6, -3, 3, 0.001}, {"d", "d", 0.9, -3, 3, 0.001}},
		Equations: [3]string{"d*sin(a*x) - sin(b*y)", "c*cos(a*x) + cos(b*y)"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a, b := float64(k[0])*x, float64(k[1])*y
			return float64(k[3])*math.Sin(a) - math.Sin(b), float64(k[2])*math.Cos(a) + math.Cos(b), 0
		},
		Start:  [3]float64{0.5, 0.5},
		Source: "Johnny Svensson's variation of de Jong's map, on Paul Bourke's page of Peter de Jong attractors; as in dysts", Check: FlowCheckSecond,
	},
	{
		Key: "bedhead", Label: "Bedhead", Set: "sine", Ring: "bed",
		Constants: []FlowConstant{{"a", "a", -0.67, -1, 1, 0.001}, {"b", "b", 0.83, 0.3, 1, 0.001}},
		Equations: [3]string{"sin(x*y/b)*y + cos(a*x - y)", "x + sin(y)/b"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			b := float64(k[1])
			return math.Sin(x*y/b)*y + math.Cos(float64(k[0])*x-y), x + math.Sin(y)/b, 0
		},
		Start:  [3]float64{0.5, 0.5},
		Source: "Ivan Emrich's map, in JWildfire's source; as in dysts", Check: FlowCheckSecond,
	},
	{
		Key: "popcorn", Label: "Popcorn", Set: "sine", Ring: "popc",
		Constants: []FlowConstant{{"h", "h", 0.05, 0.005, 0.5, 0.001}, {"c", "c", 3, 0, 6, 0.001}},
		Equations: [3]string{"x - h*sin(y + tan(c*y))", "y - h*sin(x + tan(c*x))"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			h, c := float64(k[0]), float64(k[1])
			return x - h*math.Sin(y+math.Tan(c*y)), y - h*math.Sin(x+math.Tan(c*x)), 0
		},
		Start: [3]float64{0.1, 0}, Wanders: true,
		Source: "C. A. Pickover's popcorn, in Fractint's documentation; as in Meier", Check: FlowCheckSecond,
	},
	{
		Key: "martinmap", Label: "Martin's Sine Map", Set: "sine", Ring: "mart",
		Constants: []FlowConstant{{"a", "a", 3.4, 3, 3.5, 0.001}},
		Equations: [3]string{"y - sin(x)", "a - x"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			return y - math.Sin(x), float64(k[0]) - x, 0
		},
		Start: [3]float64{0.9, 0.8}, Wanders: true,
		Source: "Barry Martin's second map, in Fractint's documentation; as in Meier", Check: FlowCheckSecond,
	},
	{
		Key: "pickoverspace", Label: "Pickover (3D)", Set: "sine", Ring: "pick",
		Constants: []FlowConstant{{"a", "a", 2.24, -4, 4, 0.001}, {"b", "b", 0.43, -4, 4, 0.001}, {"c", "c", -0.65, -4, 4, 0.001}, {"d", "d", -2.43, -4, 4, 0.001}},
		Equations: [3]string{"sin(a*y) - z*cos(b*x)", "z*sin(c*x) - cos(d*y)", "sin(x)"},
		Step: func(k []float32, x, y, z float64) (float64, float64, float64) {
			return math.Sin(float64(k[0])*y) - z*math.Cos(float64(k[1])*x), z*math.Sin(float64(k[2])*x) - math.Cos(float64(k[3])*y), math.Sin(x)
		},
		Start:  [3]float64{0.1, 0.1, 0.1},
		Source: "C. A. Pickover, Computers, Pattern, Chaos and Beauty, 1990; as in Fractint's documentation", Check: FlowCheckSecond,
	},
	{
		Key: "kakadumap", Label: "Kakadu Map", Set: "sine", Ring: "kaka",
		Constants: []FlowConstant{{"a", "a", 0.7, -2, 2, 0.001}, {"b", "b", 1.2, 0, 2, 0.001}, {"c", "c", 0.21, -1, 1, 0.001}},
		Equations: [3]string{"y*(1 + sin(a*x)) - b*sqrt(abs(x))", "c - x"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a, b, c := float64(k[0]), float64(k[1]), float64(k[2])
			return y*(1+math.Sin(a*x)) - b*math.Sqrt(math.Abs(x)), c - x, 0
		},
		Start:  [3]float64{0.1, 0.1},
		Source: meierPage("tut5", 14), Check: FlowCheckPage,
	},
	{
		Key: "popcornsquare", Label: "Popcorn (Square)", Set: "sine", Ring: "popq",
		Constants: []FlowConstant{{"a", "a", 0.5, 0, 3, 0.001}, {"b", "b", 3, 0, 6, 0.001}},
		Equations: [3]string{"a*sin(y + tan(b*y))", "a*sin(x + tan(b*x))"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a, b := float64(k[0]), float64(k[1])
			return a * math.Sin(y+math.Tan(b*y)), a * math.Sin(x+math.Tan(b*x)), 0
		},
		Start:  [3]float64{0.1, 0.2},
		Source: meierPage("tut19", 61), Check: FlowCheckPage,
	},
	{
		Key: "sinedelay", Label: "Sine Map (2D)", Set: "sine", Ring: "sin2",
		Constants: []FlowConstant{{"a", "a", 2.25, 0, 3, 0.001}, {"b", "b", 0.3, -0.9, 0.9, 0.001}},
		Equations: [3]string{"y", "a*sin(x) + b*y"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a, b := float64(k[0]), float64(k[1])
			return y, a*math.Sin(x) + b*y, 0
		},
		Start:  [3]float64{0.1, 0.1},
		Source: meierPage("tut19", 114), Check: FlowCheckPage,
	},
	{
		Key: "caolai", Label: "Cao-Lai Map", Set: "sine", Ring: "caol",
		Constants: []FlowConstant{{"a", "a", 3.7, 0, 4, 0.001}, {"b", "b", 5, 0, 8, 0.001}},
		Equations: [3]string{"a*x*(1 - x)", "b/tau*x*sin(tau*y)"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a, b := float64(k[0]), float64(k[1])
			return a * x * (1 - x), b / (2 * math.Pi) * x * math.Sin(2*math.Pi*y), 0
		},
		Start:  [3]float64{0.3, 0.3},
		Source: meierPage("tut19", 120), Check: FlowCheckPage,
	},
	{
		Key: "nishikawakaneko", Label: "Nishikawa-Kaneko Map", Set: "sine", Ring: "nish",
		Constants: []FlowConstant{{"a", "a", 3, 0, 4, 0.001}, {"b", "b", 0.157, 0, 0.3, 0.001}},
		Equations: [3]string{"a*x*(1 - x) + b*sin(tau*y)", "y + (sqrt(5) - 1)/2 - floor(y + (sqrt(5) - 1)/2)"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a, b := float64(k[0]), float64(k[1])
			return a*x*(1-x) + b*math.Sin(2*math.Pi*y), turnsPart(y + goldenTurn), 0
		},
		Start:   [3]float64{0.5, 0.1},
		Regular: "its attractor is a fractal without chaos, as the forced logistic map's is",
		Source:  meierPage("tut19", 122), Check: FlowCheckPage,
	},
	{
		Key: "sinesine", Label: "Sine Sine Map", Set: "sine", Ring: "sins",
		Constants: []FlowConstant{{"a", "a", 2.5, -6, 6, 0.001}},
		Equations: [3]string{"sin(x) - sin(a*y)", "x"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a := float64(k[0])
			return math.Sin(x) - math.Sin(a*y), x, 0
		},
		Start:  [3]float64{0.1, 0.1},
		Source: meierPage("tut19", 187), Check: FlowCheckPage,
	},
	{
		Key: "serpentinemap", Label: "Serpentine Map", Set: "sine", Ring: "serp",
		Constants: []FlowConstant{{"a", "a", 4, 0, 14, 0.001}},
		Equations: [3]string{"atan(1/tan(2^a*x))", "sin(2^(a + 1)*y)/2"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a := float64(k[0])
			return math.Atan(1 / math.Tan(math.Exp2(a)*x)), math.Sin(2*math.Exp2(a)*y) / 2, 0
		},
		Start:  [3]float64{0.1, 0.1},
		Source: meierPage("tut19", 188), Check: FlowCheckPage,
	},
	{
		Key: "crosschaotic", Label: "Cross Chaotic Map", Set: "sine", Ring: "cros",
		Constants: []FlowConstant{{"a", "a", 2, 0, 2, 0.001}, {"b", "b", 4, 1, 8, 0.001}},
		Equations: [3]string{"1 - a*y^2", "cos(b*acos(max(-1, min(1, x))))"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a, b := float64(k[0]), float64(k[1])
			return 1 - a*y*y, math.Cos(b * math.Acos(max(-1, min(1, x)))), 0
		},
		Start:  [3]float64{0.15, 0.2},
		Source: meierPage("tut19", 189), Check: FlowCheckPage,
	},

	{
		Key: "burgersmap", Label: "Burgers Map", Set: "fold", Ring: "burg",
		Constants: []FlowConstant{{"a", "a", 0.75, 0, 1, 0.001}, {"b", "b", 1.75, 1, 2, 0.001}},
		Equations: [3]string{"a*x - y^2", "b*y + x*y"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			return float64(k[0])*x - y*y, float64(k[1])*y + x*y, 0
		},
		Start:  [3]float64{-0.1, 0.1},
		Source: "R. R. Whitehead and N. Macdonald, Physica D 13 (1984), 401-407; as in Sprott's Chaos Data Generator and Meier", Check: FlowCheckSecond,
	},
	{
		Key: "rationalplane", Label: "Rational Map (2D)", Set: "fold", Ring: "rat",
		Constants: []FlowConstant{{"a", "a", 3.7, 0, 6, 0.001}, {"b", "b", 0.6, -0.9, 0.9, 0.001}},
		Equations: [3]string{"-a*x/(1 + y^2)", "x + b*y"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			return -float64(k[0]) * x / (1 + y*y), x + float64(k[1])*y, 0
		},
		Start:  [3]float64{0.1, 0.1},
		Source: "E. Zeraoulia and J. C. Sprott, On the dynamics of a new simple 2-D rational discrete mapping, Int. J. Bifurcation Chaos 21 (2011), https://doi.org/10.1142/S0218127411028325", Check: FlowCheckRead,
	},
	{
		Key: "sinaimap", Label: "Sinai Map", Set: "fold", Ring: "sina",
		Constants: []FlowConstant{{"delta", "δ", 0.3, 0, 1, 0.001}},
		Equations: [3]string{"x + y + delta*cos(tau*y) - floor(x + y + delta*cos(tau*y))", "x + 2*y - floor(x + 2*y)"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			return turnsPart(x + y + float64(k[0])*math.Cos(2*math.Pi*y)), turnsPart(x + 2*y), 0
		},
		Start:  [3]float64{0.5, 0.5},
		Source: "Ya. G. Sinai, Russ. Math. Surv. 27 (1972), 21-69; as in Sprott's Chaos Data Generator and Meier", Check: FlowCheckSecond,
	},
	{
		Key: "joshiblackmore", Label: "Joshi-Blackmore Map", Set: "fold", Ring: "josh",
		Constants: []FlowConstant{{"a", "a", 4.1, 0, 8, 0.001}, {"turn", "turn", 0.618, 0, 1, 0.001}},
		Equations: [3]string{"a*exp(-x^2 - y^2)*(x*cos(tau*turn) - y*sin(tau*turn))", "a*exp(-x^2 - y^2)*(x*sin(tau*turn) + y*cos(tau*turn))"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			sin, cos := math.Sincos(2 * math.Pi * float64(k[1]))
			r := float64(k[0]) * math.Exp(-x*x-y*y)
			return r * (x*cos - y*sin), r * (x*sin + y*cos), 0
		},
		Start:  [3]float64{0.1, 0.1},
		Source: "Y. Joshi and D. Blackmore, arXiv 1310.5417, equation 10; as in Meier", Check: FlowCheckRead,
		Corrected: "The paper's line for y repeats the signs of its line for x, which is no turn. Here it is the turn that the text describes.",
	},
	{
		Key: "kaplanyorke", Label: "Kaplan-Yorke Map", Set: "fold", Ring: "kapl",
		Constants: []FlowConstant{{"alpha", "α", 0.2, 0, 0.95, 0.001}},
		Equations: [3]string{"1.99999999*x - floor(1.99999999*x)", "alpha*y + cos(2*tau*x)"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			return turnsPart(almostTwice * x), float64(k[0])*y + math.Cos(4*math.Pi*x), 0
		},
		Start:  [3]float64{0.123456789, 0.2},
		Source: "J. L. Kaplan and J. A. Yorke, Lect. Notes Math. 730 (1979), 204-227; as in Wikipedia and dysts", Check: FlowCheckSecond,
	},
	{
		Key: "bakermap", Label: "Baker's Map", Set: "fold", Ring: "bake",
		Constants: []FlowConstant{{"a", "a", 0.8, 0, 1, 0.001}},
		Equations: [3]string{"1.99999999*x - floor(1.99999999*x)", "(a*y + floor(1.99999999*x))/2"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			return turnsPart(almostTwice * x), (float64(k[0])*y + math.Floor(almostTwice*x)) / 2, 0
		},
		Start:  [3]float64{0.1234, 0.3},
		Source: "Wikipedia, Baker's map; as in dysts", Check: FlowCheckSecond,
	},
	{
		Key: "zaslavskii", Label: "Zaslavskii Map", Set: "fold", Ring: "zasl",
		Constants: []FlowConstant{{"epsilon", "ε", 5, 0, 10, 0.01}, {"nu", "ν", 0.2, 0, 1, 0.001}, {"r", "r", 0.6, 0.1, 4, 0.001}},
		Equations: [3]string{
			"x + 8*nu*(1 + (1 - exp(-r))/r*(y + epsilon*cos(tau*x/8))) - 8*floor(x/8 + nu*(1 + (1 - exp(-r))/r*(y + epsilon*cos(tau*x/8))))",
			"exp(-r)*(y + epsilon*cos(tau*x/8))",
		},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			v, r := float64(k[1]), float64(k[2])
			kicked := y + float64(k[0])*math.Cos(2*math.Pi*x/8)
			return 8 * turnsPart(x/8+v*(1+(1-math.Exp(-r))/r*kicked)), math.Exp(-r) * kicked, 0
		},
		Start:  [3]float64{4.1, 0.1},
		Source: "G. M. Zaslavskii, Phys. Lett. A 69 (1978), 145-147; as in Wikipedia and dysts", Check: FlowCheckSecond,
	},
	{
		Key: "forcedlogistic", Label: "Forced Logistic Map", Set: "fold", Ring: "forc",
		Constants: []FlowConstant{{"alpha", "α", 3.277, 0, 4, 0.001}, {"epsilon", "ε", 0.1, 0, 0.3, 0.001}},
		Equations: [3]string{"alpha*(1 - epsilon*cos(tau*y))*x*(1 - x)", "y + (sqrt(5) - 1)/2 - floor(y + (sqrt(5) - 1)/2)"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			return float64(k[0]) * (1 - float64(k[1])*math.Cos(2*math.Pi*y)) * x * (1 - x), turnsPart(y + goldenTurn), 0
		},
		Start:   [3]float64{0.5, 0.1},
		Regular: "its attractor is a fractal without chaos, which is what it is known for",
		Source:  "J. F. Heagy and S. M. Hammel, Physica D 70 (1994), 140-153; as in arXiv nlin/0208028", Check: FlowCheckSecond,
	},
	{
		Key: "coupledlogistic", Label: "Coupled Logistic Maps", Set: "fold", Ring: "coup",
		Constants: []FlowConstant{{"r", "r", 3.7, 0, 4, 0.001}, {"epsilon", "ε", 0.02, 0, 1, 0.001}},
		Equations: [3]string{"(1 - epsilon)*r*x*(1 - x) + epsilon*r*y*(1 - y)", "(1 - epsilon)*r*y*(1 - y) + epsilon*r*x*(1 - x)"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			r, e := float64(k[0]), float64(k[1])
			a, b := r*x*(1-x), r*y*(1-y)
			return (1-e)*a + e*b, (1-e)*b + e*a, 0
		},
		Start:  [3]float64{0.1, 0.2},
		Source: "K. Kaneko, Prog. Theor. Phys. 69 (1983), 1427-1442; as in arXiv 1512.08947", Check: FlowCheckSecond,
	},
	{
		Key: "metzlermap", Label: "Metzler Map", Set: "fold", Ring: "metzl",
		Constants: []FlowConstant{{"h", "h", 0.684, 0, 0.7, 0.001}},
		Equations: [3]string{"x + h*(x - x^2 + y)", "y + h*(y - y^2 + x)"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			h := float64(k[0])
			return x + h*(x-x*x+y), y + h*(y-y*y+x), 0
		},
		Start:  [3]float64{0.1, 0.2},
		Source: meierPage("tut5", 12), Check: FlowCheckPage,
	},
	{
		Key: "lauweriermap", Label: "Lauwerier Map", Set: "fold", Ring: "lauw",
		Constants: []FlowConstant{{"a", "a", 3, 0, 3.2, 0.001}, {"b", "b", 2, 0, 3, 0.001}},
		Equations: [3]string{"y", "x - y + a*x*y - b*y^2"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a, b := float64(k[0]), float64(k[1])
			return y, x - y + a*x*y - b*y*y, 0
		},
		Start:  [3]float64{0.5, 0.5},
		Source: meierPage("tut5", 15), Check: FlowCheckPage,
	},
	{
		Key: "knitmap", Label: "Knitting Map", Set: "fold", Ring: "knit",
		Constants: []FlowConstant{{"a", "a", 0.5, 0, 1, 0.001}, {"b", "b", 1.1, 0, 1.3, 0.001}},
		Equations: [3]string{"a*x - b*y + (1 - a)*max(-1, min(1, 2*x))", "b*x + a*y - b*max(-1, min(1, 2*x))"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a, b := float64(k[0]), float64(k[1])
			return a*x - b*y + (1-a)*max(-1, min(1, 2*x)), b*x + a*y - b*max(-1, min(1, 2*x)), 0
		},
		Start:  [3]float64{0.1, 0.1},
		Source: meierPage("tut5", 24), Check: FlowCheckPage,
	},
	{
		Key: "hourglassmap", Label: "Hourglass Map", Set: "fold", Ring: "hour",
		Constants: []FlowConstant{{"a", "a", 1.85, 0, 2, 0.001}},
		Equations: [3]string{"x*(a - y^2)", "x"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a := float64(k[0])
			return x * (a - y*y), x, 0
		},
		Start:  [3]float64{0.1, 0.1},
		Source: meierPage("tut19", 71), Check: FlowCheckPage,
	},
	{
		Key: "sunflowermap", Label: "Sunflower Map", Set: "fold", Ring: "sunf",
		Constants: []FlowConstant{{"a", "a", -1.76, -2, 0, 0.001}, {"b", "b", 2, 0, 3, 0.001}, {"c", "c", 0.1, 0, 1, 0.001}, {"d", "d", 0.75, 0.1, 2, 0.001}},
		Equations: [3]string{"(a + b*x)*(x + y)/(1 + c*x^2 + d*y^2)", "x"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a, b, c, d := float64(k[0]), float64(k[1]), float64(k[2]), float64(k[3])
			return (a + b*x) * (x + y) / (1 + c*x*x + d*y*y), x, 0
		},
		Start:  [3]float64{0.1, 0.1},
		Source: meierPage("tut19", 72), Check: FlowCheckPage,
	},
	{
		Key: "flamesmap", Label: "Flames Map", Set: "fold", Ring: "flam",
		Constants: []FlowConstant{{"a", "a", 2.5, 0, 4, 0.001}},
		Equations: [3]string{"a*x/(1 + y^2) - y/(1 + x^2)", "x"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a := float64(k[0])
			return a*x/(1+y*y) - y/(1+x*x), x, 0
		},
		Start:  [3]float64{0.1, 0.1},
		Source: meierPage("tut19", 73), Check: FlowCheckPage,
	},
	{
		Key: "ushikimap", Label: "Ushiki Map", Set: "fold", Ring: "ushi",
		Constants: []FlowConstant{{"a", "a", 3.7, 0, 4, 0.001}, {"b", "b", 0.1, 0, 0.4, 0.001}, {"c", "c", 3.7, 0, 4, 0.001}, {"d", "d", 0.15, 0, 0.4, 0.001}},
		Equations: [3]string{"(a - x - b*y)*x", "(c - y - d*x)*y"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a, b, c, d := float64(k[0]), float64(k[1]), float64(k[2]), float64(k[3])
			return (a - x - b*y) * x, (c - y - d*x) * y, 0
		},
		Start:  [3]float64{0.5, 0.4},
		Source: meierPage("tut19", 74), Check: FlowCheckPage,
	},
	{
		Key: "wuyangmap", Label: "Wu-Yang Map", Set: "fold", Ring: "wuya",
		Constants: []FlowConstant{{"r", "r", 1.18, 0, 1.2, 0.001}},
		Equations: [3]string{"r*(3*y + 1)*x*(1 - x)", "r*(3*r*(3*y + 1)*x*(1 - x) + 1)*y*(1 - y)"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			r := float64(k[0])
			next := r * (3*y + 1) * x * (1 - x)
			return next, r * (3*next + 1) * y * (1 - y), 0
		},
		Start:  [3]float64{0.3, 0.4},
		Source: meierPage("tut19", 152), Check: FlowCheckPage,
	},
	{
		Key: "provenzale", Label: "Provenzale-Balmforth Map", Set: "fold", Ring: "prov",
		Constants: []FlowConstant{{"a", "a", 3.9, 0, 4, 0.001}, {"b", "b", 0.1, 0, 2.5, 0.001}},
		Equations: [3]string{"3.99999999*x*(1 - x)", "(a*x + b)*y*(1 - y)"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a, b := float64(k[0]), float64(k[1])
			return 3.99999999 * x * (1 - x), (a*x + b) * y * (1 - y), 0
		},
		Start:  [3]float64{0.3, 0.3},
		Source: meierPage("tut19", 194), Check: FlowCheckPage,
	},
	{
		Key: "belykhmap", Label: "Belykh Map", Set: "fold", Ring: "bely",
		Constants: []FlowConstant{{"a", "a", 0.8, 0, 0.9, 0.001}, {"b", "b", 1.3, 1, 2, 0.001}, {"k", "k", 0.5, -1, 1, 0.001}},
		Equations: [3]string{"a*x + (1 - a)*(1 + sign(k*(2*x - 1) + 2*y - 1))/2", "b*y + (1 - b)*(1 + sign(k*(2*x - 1) + 2*y - 1))/2"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a, b, slant := float64(k[0]), float64(k[1]), float64(k[2])
			return a*x + (1-a)*(1+math.Copysign(1, slant*(2*x-1)+2*y-1))/2, b*y + (1-b)*(1+math.Copysign(1, slant*(2*x-1)+2*y-1))/2, 0
		},
		Start:  [3]float64{0.3, 0.4},
		Source: meierPage("tut19", 199), Check: FlowCheckPage,
	},
	{
		Key: "rulkovmap", Label: "Rulkov Map", Set: "fold", Ring: "rulk",
		Constants: []FlowConstant{{"a", "a", 4.1, 0, 6, 0.001}, {"b", "b", 0.004, 0, 0.02, 0.0001}, {"c", "c", 0.004, -0.02, 0.02, 0.0001}},
		Equations: [3]string{"a/(1 + x^2) + y", "y - b*x - c"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a, b, c := float64(k[0]), float64(k[1]), float64(k[2])
			return a/(1+x*x) + y, y - b*x - c, 0
		},
		Start:  [3]float64{-1, -3},
		Source: meierPage("tut19", 207), Check: FlowCheckPage,
	},
	{
		Key: "strelkovamap", Label: "Strelkova-Anishchenko Map", Set: "fold", Ring: "stre",
		Constants: []FlowConstant{{"a", "a", 0.9, 0, 1.1, 0.001}, {"b", "b", 0.285, 0, 0.35, 0.001}},
		Equations: [3]string{"1 - a*x^2 + b*(y - x)", "1 - a*y^2 + b*(x - y)"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a, b := float64(k[0]), float64(k[1])
			return 1 - a*x*x + b*(y-x), 1 - a*y*y + b*(x-y), 0
		},
		Start:  [3]float64{0.1, 0.3},
		Source: "Anishchenko, Strelkova, Discrete Dyn. Nat. Soc. 2 (1998) 53, https://doi.org/10.1155/s1026022698000041; as in Meier", Check: FlowCheckSecond,
	},

	{
		Key: "gingerbread", Label: "Gingerbreadman", Set: "keep", Ring: "ging",
		Constants: []FlowConstant{{"a", "a", 1, 0.8, 1.2, 0.001}},
		Equations: [3]string{"1 - y + a*abs(x)", "x"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			return 1 - y + float64(k[0])*math.Abs(x), x, 0
		},
		Start:  [3]float64{-0.1, 0.1},
		Source: "R. L. Devaney, Physica D 10 (1984), 387-393; as in Wikipedia and dysts", Check: FlowCheckSecond,
	},
	{
		Key: "henonarea", Label: "Hénon's Area-Preserving Map", Set: "keep", Ring: "hén",
		Constants: []FlowConstant{{"a", "a", 1.3284, 0, 3.141, 0.001}},
		Equations: [3]string{"x*cos(a) - (y - x^2)*sin(a)", "x*sin(a) + (y - x^2)*cos(a)"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			sin, cos := math.Sincos(float64(k[0]))
			return x*cos - (y-x*x)*sin, x*sin + (y-x*x)*cos, 0
		},
		Start: [3]float64{0.2, 0.1}, Orbits: 48, Spread: around(0, 0, 0.62, 0.36),
		Regular: "nearly all its orbits go round on closed curves and islands",
		Source:  "M. Hénon, Q. Appl. Math. 27 (1969), 291-312; as in Fractint's documentation (kamtorus)", Check: FlowCheckSecond,
	},
	{
		Key: "mcmillan", Label: "McMillan Map", Set: "keep", Ring: "mcm",
		Constants: []FlowConstant{{"mu", "μ", 1.6, 0, 3, 0.001}, {"epsilon", "ε", 0.4, 0, 1, 0.001}},
		Equations: [3]string{"y", "-x + 2*mu*y/(1 + y^2) + epsilon*y"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			return y, -x + 2*float64(k[0])*y/(1+y*y) + float64(k[1])*y, 0
		},
		Start: [3]float64{0.1, 0.1}, Orbits: 48, Spread: around(0, 0, 2.2, 2.2),
		Source: "JWildfire's source, mcmillan; as in Meier", Check: FlowCheckSecond,
	},
	{
		Key: "bogdanov", Label: "Bogdanov Map", Set: "keep", Ring: "bogd",
		Constants: []FlowConstant{{"epsilon", "ε", 0, -0.1, 0.1, 0.001}, {"k", "k", 1.2, 0, 2, 0.001}, {"mu", "μ", 0, -0.2, 0.2, 0.001}},
		Equations: [3]string{"x + (1 + epsilon)*y + k*x*(x - 1) + mu*x*y", "(1 + epsilon)*y + k*x*(x - 1) + mu*x*y"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			v := (1+float64(k[0]))*y + float64(k[1])*x*(x-1) + float64(k[2])*x*y
			return x + v, v, 0
		},
		Start: [3]float64{0.51, 0.2}, Orbits: 48, Spread: around(0, 0, 0.44, 0.44),
		Regular: "nearly all its orbits go round on closed curves and islands",
		Source:  "R. I. Bogdanov, Selecta Math. Soviet. (1981); as in Wikipedia and dysts", Check: FlowCheckSecond,
	},
	{
		Key: "elhadjsprott", Label: "Elhadj-Sprott Map", Set: "keep", Ring: "elha",
		Constants: []FlowConstant{{"a", "a", 3.5, 0, 5, 0.001}, {"b", "b", 0.3, 0, 0.5, 0.001}},
		Equations: [3]string{"y - a*x^2", "b - abs(x)"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a, b := float64(k[0]), float64(k[1])
			return y - a*x*x, b - math.Abs(x), 0
		},
		Start: [3]float64{0.1, 0.1}, Orbits: 24, Spread: around(0.1, 0.1, 0.123, 0.176),
		Source: meierPage("tut19", 184), Check: FlowCheckPage,
	},
	{
		Key: "cubichenon", Label: "Cubic Hénon Map", Set: "keep", Ring: "cube",
		Constants: []FlowConstant{{"a", "a", 1.5, -1, 2.8, 0.001}},
		Equations: [3]string{"a*x - x^3 - y", "x"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a := float64(k[0])
			return a*x - x*x*x - y, x, 0
		},
		Start: [3]float64{0.5, 0.5}, Orbits: 48, Spread: around(0, 0, 0.77, 0.77),
		Regular: "nearly all its orbits go round on closed curves and islands",
		Source:  meierPage("tut19", 154), Check: FlowCheckPage,
	},
	{
		Key: "separatrixmap", Label: "Separatrix Map", Set: "keep", Ring: "sepa",
		Constants: []FlowConstant{{"a", "a", 1.2, 0, 3, 0.001}},
		Equations: [3]string{"x + sin(tau*y/4)", "y + 4*a/tau*log(abs(x + sin(tau*y/4))) - 4*floor(y/4 + a/tau*log(abs(x + sin(tau*y/4))))"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a := float64(k[0])
			next := x + math.Sin(math.Pi*y/2)
			return next, 4 * turnsPart(y/4+a/(2*math.Pi)*math.Log(math.Abs(next))), 0
		},
		Start: [3]float64{0.1, 1.2}, Orbits: 48, Spread: around(0, 0, 1, 4),
		Source: meierPage("tut19", 160), Check: FlowCheckPage,
		Corrected: "The page prints the line for y with the x before the step. With that one it keeps no area and has none of the islands of its picture, which come with the x after it. A turn of y is 4 here, for the picture.",
	},
	{
		Key: "modifiedmira", Label: "Modified Mira Map", Set: "keep", Ring: "mira",
		Constants: []FlowConstant{{"a", "a", 0.15, -0.1, 0.3, 0.001}, {"b", "b", 1, 0.9, 1, 0.001}},
		Equations: [3]string{"b*y + a*x - (3 - a)/(a + exp(b*x))", "a*(b*y + a*x - (3 - a)/(a + exp(b*x))) - (3 - a)/(a + exp(b*(b*y + a*x - (3 - a)/(a + exp(b*x))))) - x"},
		Step: func(k []float32, x, y, _ float64) (float64, float64, float64) {
			a, b := float64(k[0]), float64(k[1])
			f := func(x float64) float64 { return a*x - (3-a)/(a+math.Exp(b*x)) }
			next := b*y + f(x)
			return next, f(next) - x, 0
		},
		Start: [3]float64{-1, 8}, Orbits: 24, Spread: around(-1, 1, -1, 11), Wanders: true,
		Source: meierPage("tut19", 176), Check: FlowCheckPage,
	},
}
