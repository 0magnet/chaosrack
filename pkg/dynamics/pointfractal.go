package dynamics

import (
	"math"
	"math/bits"
	"math/cmplx"
	"sync"
)

// The Chaos Game: a point goes to one of a figure's smaller copies of itself
// over and over, taken by dice (M. F. Barnsley, Fractals Everywhere, 1988). The
// dice are the point's own last digits, so that a step is of its place alone.

// PointFractalKey is the Chaos Game's key.
const PointFractalKey = "pointfractal"

// fractalPiece is where one of the copies lies: x' = a x + b y + e,
// y' = c x + d y + f and z' = deep z + g.
type fractalPiece struct{ a, b, c, d, e, f, deep, g float64 }

// PointFractal is one of the figures.
type PointFractal struct {
	Name, Ring string

	pieces func() []fractalPiece
	once   sync.Once
	ready  []fractalPiece // about its own fixed point, which e, f and g are
	odds   []float64      // of each piece and those before it
}

// polar is a copy r as large, turned by so many degrees, and with mirror taken
// from the mirror image, moved by e and f.
func polar(r, degrees float64, mirror bool, e, f float64) fractalPiece {
	sin, cos := math.Sincos(degrees * math.Pi / 180)
	p := fractalPiece{a: r * cos, b: -r * sin, c: r * sin, d: r * cos, e: e, f: f}
	if mirror {
		p.b, p.d = -p.b, -p.d
	}
	return p
}

// corners are copies r as large, each drawn in to one of places.
func corners(r float64, places ...[3]float64) (out []fractalPiece) {
	for _, p := range places {
		out = append(out, fractalPiece{a: r, d: r, deep: r, e: (1 - r) * p[0], f: (1 - r) * p[1], g: (1 - r) * p[2]})
	}
	return out
}

// ringPlaces is n places on a circle, the first at the top.
func ringPlaces(n int) (out [][3]float64) {
	for i := range n {
		sin, cos := math.Sincos(2 * math.Pi * (0.25 + float64(i)/float64(n)))
		out = append(out, [3]float64{cos, sin})
	}
	return out
}

// solidSeen turns places of a solid by two angles, to be seen in the round.
func solidSeen(y, x float64, places [][3]float64) [][3]float64 {
	s1, c1 := math.Sincos(y)
	s2, c2 := math.Sincos(x)
	for i, p := range places {
		px, z := p[0]*c1+p[2]*s1, p[2]*c1-p[0]*s1
		places[i] = [3]float64{px, p[1]*c2 - z*s2, p[1]*s2 + z*c2}
	}
	return places
}

// gridPlaces are the places of a cube, or with flat of a square, cut in three
// each way, that have at most off middles.
func gridPlaces(flat bool, off int) (out [][3]float64) {
	for i := range 27 {
		p := [3]float64{float64(i%3 - 1), float64(i/3%3 - 1), float64(i/9 - 1)}
		if flat && i >= 9 {
			break
		}
		middles := 0
		for a := range 3 {
			if p[a] == 0 && !(flat && a == 2) {
				middles++
			}
		}
		if flat {
			p[2] = 0
		}
		if middles <= off {
			out = append(out, p)
		}
	}
	return out
}

// goldenPlaces are the places (a, ±b, ±c) and the two turns of each: a solid of
// the golden ratio.
func goldenPlaces(a, b, c float64) (out [][3]float64) {
	for i := range 4 {
		p := [3]float64{a, b * float64(1-i&1*2), c * float64(1-i&2)}
		out = append(out, p, [3]float64{p[1], p[2], p[0]}, [3]float64{p[2], p[0], p[1]})
	}
	return out
}

// spiralArms are a copy r as large turned about the middle, and four small ones
// about it, the first at (x, y).
func spiralArms(r, degrees, small, x, y float64) []fractalPiece {
	out := []fractalPiece{polar(r, degrees, false, 0, 0)}
	for range 4 {
		out = append(out, polar(small, 0, false, x, y))
		x, y = -y, x
	}
	return out
}

const (
	rootThird   = 0.5773502691896258
	rootHalf    = math.Sqrt2 / 2
	halfRoot3   = 0.8660254037844386
	pentaRatio  = 2 - math.Phi
	quintetTurn = 26.56505117707799
	tameTurn    = 69.29518894536457 // of (1 + √7 i)/4
)

// PointFractals are the figures, in the order of the TYPE knob.
var PointFractals = []*PointFractal{
	{Name: "Sierpiński triangle", Ring: "tri", pieces: func() []fractalPiece { return corners(0.5, ringPlaces(3)...) }},
	{Name: "Sierpiński pentagon", Ring: "pent", pieces: func() []fractalPiece { return corners(pentaRatio, ringPlaces(5)...) }},
	{Name: "Dürer's pentagon", Ring: "dür", pieces: func() []fractalPiece {
		return append(corners(pentaRatio, ringPlaces(5)...), polar(pentaRatio, 180, false, 0, 0))
	}},
	{Name: "Vicsek cross", Ring: "vics", pieces: func() []fractalPiece {
		return corners(1.0/3, append(ringPlaces(4), [3]float64{})...)
	}},
	{Name: "Sierpiński carpet", Ring: "carp", pieces: func() []fractalPiece { return corners(1.0/3, gridPlaces(true, 1)...) }},
	{Name: "Sierpiński pyramid", Ring: "pyr", pieces: func() []fractalPiece {
		return corners(0.5, solidSeen(0.6, 0.45, [][3]float64{{0, 1, 0}, {1, -0.6, 1}, {-1, -0.6, 1}, {1, -0.6, -1}, {-1, -0.6, -1}})...)
	}},
	{Name: "Menger sponge", Ring: "meng", pieces: func() []fractalPiece { return corners(1.0/3, solidSeen(0.16, 0.12, gridPlaces(false, 1))...) }},
	{Name: "Barnsley's fern", Ring: "fern", pieces: func() []fractalPiece {
		return []fractalPiece{{d: 0.16}, {a: 0.85, b: 0.04, c: -0.04, d: 0.85, f: 1.6}, {a: 0.2, b: -0.26, c: 0.23, d: 0.22, f: 1.6}, {a: -0.15, b: 0.28, c: 0.26, d: 0.24, f: 0.44}}
	}},
	{Name: "maple leaf", Ring: "mapl", pieces: func() []fractalPiece {
		return []fractalPiece{{a: 0.14, b: 0.01, d: 0.51, e: -0.08, f: -1.31}, {a: 0.43, b: 0.52, c: -0.45, d: 0.5, e: 1.49, f: -0.75}, {a: 0.45, b: -0.49, c: 0.47, d: 0.47, e: -1.62, f: -0.74}, {a: 0.49, d: 0.51, e: 0.02, f: 1.62}}
	}},
	{Name: "Hata's tree", Ring: "hata", pieces: func() []fractalPiece {
		return []fractalPiece{polar(rootHalf, 45, true, 0, 0), polar(0.5, 0, true, 0.5, 0)}
	}},
	{Name: "fudgeflake", Ring: "fudg", pieces: func() []fractalPiece {
		return []fractalPiece{polar(rootThird, -30, false, 0, 0), polar(rootThird, -30, false, 1, 0), polar(rootThird, -30, false, 0.5, halfRoot3)}
	}},
	{Name: "quintet", Ring: "quin", pieces: func() (out []fractalPiece) {
		for _, p := range [][2]float64{{0, 0}, {1, 0}, {1, 1}, {0, 1}, {0.5, 0.5}} {
			out = append(out, polar(1/math.Sqrt(5), quintetTurn, false, p[0], p[1]))
		}
		return out
	}},
	{Name: "trimer", Ring: "trim", pieces: func() (out []fractalPiece) {
		for _, p := range [][2]float64{{0, 0}, {1, 0}, {0.5, -halfRoot3}, {0.5, -halfRoot3 / 3}} {
			out = append(out, polar(0.5, 60, false, p[0], p[1]))
		}
		return out
	}},
	{Name: "Akiyama's tile", Ring: "akiy", pieces: func() []fractalPiece {
		const r, turn = 0.8688369618, 220.328077
		return []fractalPiece{polar(r, turn, false, 0, 0), polar(math.Pow(r, 5), 5*turn, false, 1, 0)}
	}},
	{Name: "tame twindragon", Ring: "tame", pieces: func() []fractalPiece {
		return []fractalPiece{polar(rootHalf, tameTurn, false, -1, 0), polar(rootHalf, tameTurn, false, 1, 0)}
	}},
	{Name: "tame twindragon's mirror pair", Ring: "pair", pieces: func() []fractalPiece {
		return []fractalPiece{polar(rootHalf, tameTurn, false, -1, 0), polar(rootHalf, -tameTurn, false, 1, 0)}
	}},
	{Name: "trisquare", Ring: "tris", pieces: func() []fractalPiece {
		return []fractalPiece{polar(rootThird, -90, false, 0, rootThird), polar(rootThird, 90, false, 1, 0), polar(rootThird, 90, false, 1, rootThird)}
	}},
	{Name: "terlock", Ring: "terl", pieces: func() []fractalPiece {
		return []fractalPiece{polar(rootThird, 30, false, 0, 0), polar(rootThird, 150, true, 1, 0), polar(rootThird, 30, false, 1, 0)}
	}},
	{Name: "arachnodragon", Ring: "arac", pieces: func() []fractalPiece {
		return []fractalPiece{polar(rootHalf, 135, true, -1, 0), polar(rootHalf, 225, false, 1, 0)}
	}},
	{Name: "scorpion", Ring: "scor", pieces: func() []fractalPiece {
		return []fractalPiece{polar(rootHalf, 45, true, -1, 0), polar(rootHalf, -45, false, 1, 0)}
	}},
	{Name: "dibolt", Ring: "dib", pieces: func() []fractalPiece {
		return []fractalPiece{polar(rootHalf, 45, true, -1, 0), polar(rootHalf, 135, true, 1, 0)}
	}},
	{Name: "short terbolt", Ring: "terb", pieces: func() []fractalPiece {
		return []fractalPiece{polar(rootThird, 30, true, 0, 0), polar(rootThird, 90, false, 1.25, -halfRoot3/2), polar(rootThird, 30, true, 1, 0)}
	}},
	{Name: "Cantor's labyrinth", Ring: "laby", pieces: func() []fractalPiece {
		return []fractalPiece{{a: 1.0 / 3, d: 1.0 / 3, e: 1.0 / 3, f: 2.0 / 3}, {b: 1.0 / 3, c: 1, e: 2.0 / 3}, {b: -1.0 / 3, c: 1, e: 1.0 / 3}}
	}},
	{Name: "Sierpiński hexagon", Ring: "hex", pieces: func() []fractalPiece { return corners(1.0/3, ringPlaces(6)...) }},
	{Name: "hexaflake", Ring: "flak", pieces: func() []fractalPiece {
		return corners(1.0/3, append(ringPlaces(6), [3]float64{})...)
	}},
	{Name: "Sierpiński tetrahedron", Ring: "tetr", pieces: func() []fractalPiece {
		return corners(0.5, solidSeen(0.3, 0.2, [][3]float64{{1, 1, 1}, {1, -1, -1}, {-1, 1, -1}, {-1, -1, 1}})...)
	}},
	{Name: "Sierpiński octahedron", Ring: "octa", pieces: func() []fractalPiece {
		return corners(0.5, solidSeen(0.5, 0.35, [][3]float64{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}})...)
	}},
	{Name: "Sierpiński icosahedron", Ring: "icos", pieces: func() []fractalPiece {
		return corners(pentaRatio, solidSeen(0.2, 0.15, goldenPlaces(0, 1, math.Phi))...)
	}},
	{Name: "Sierpiński dodecahedron", Ring: "dode", pieces: func() []fractalPiece {
		places := goldenPlaces(0, math.Phi-1, math.Phi)
		for i := range 8 {
			places = append(places, [3]float64{float64(i&1*2 - 1), float64(i&2 - 1), float64(i&4/2 - 1)})
		}
		return corners(1/(2+math.Phi), solidSeen(0.2, 0.15, places)...)
	}},
	{Name: "Vicsek cross in space", Ring: "vic3", pieces: func() []fractalPiece {
		return corners(1.0/3, solidSeen(0.5, 0.35, [][3]float64{{}, {1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}})...)
	}},
	{Name: "dendrite", Ring: "dend", pieces: func() []fractalPiece {
		return []fractalPiece{polar(0.5, 0, false, 0, 0), polar(rootHalf, 90, false, 1, 0)}
	}},
	{Name: "feathered dendrite", Ring: "feat", pieces: func() []fractalPiece {
		return []fractalPiece{polar(math.Sqrt(0.3125), quintetTurn, true, 0, 0), polar(0.6875, 0, true, 0.3125, 0)}
	}},
	{Name: "twig dendrite", Ring: "twig", pieces: func() []fractalPiece {
		return []fractalPiece{{a: -0.5, d: 0.5, e: 0.5}, {a: 0.5, d: -0.5, e: 0.5}, {b: 0.43, c: 0.43, e: 0.5}}
	}},
	{Name: "leaf", Ring: "leaf", pieces: func() []fractalPiece {
		return []fractalPiece{
			polar(0.5, 180, true, 1, 0), polar(0.5, 0, false, 0.5, 0), polar(rootHalf/2, 45, false, 0.5, 0),
			polar(rootHalf/2, -45, false, 0.5, 0), polar(rootHalf/2, 135, true, 0.75, -0.25), polar(rootHalf/2, 225, true, 0.75, 0.25),
		}
	}},
	{Name: "triangle's flake", Ring: "tfla", pieces: func() []fractalPiece {
		return []fractalPiece{polar(0.5, 0, true, 0, 0), polar(0.5, 0, true, 1, 0), polar(0.5, 0, true, 0.5, halfRoot3)}
	}},
	{Name: "spiral of flowers", Ring: "spfl", pieces: func() []fractalPiece {
		return []fractalPiece{polar(0.25, 0, false, -0.75, 0.3), polar(0.95, -40, false, 0, 0)}
	}},
	{Name: "spiral of four arms", Ring: "sp4", pieces: func() []fractalPiece { return spiralArms(0.85, -20, 0.2, 0.8, 0) }},
	{Name: "wound spiral", Ring: "spwd", pieces: func() []fractalPiece { return spiralArms(0.95, -10, 0.1, 0.75, 0.75) }},
	{Name: "bare tree", Ring: "tree", pieces: func() []fractalPiece {
		return []fractalPiece{{a: 0.01, d: 0.45}, {a: -0.01, d: -0.45, f: 0.4}, {a: 0.42, b: -0.42, c: 0.42, d: 0.42, f: 0.4}, {a: 0.42, b: 0.42, c: -0.42, d: 0.42, f: 0.4}}
	}},
	{Name: "tree in leaf", Ring: "oak", pieces: func() (out []fractalPiece) {
		for _, p := range [][4]float64{{0.05, 0.6, 0, 0}, {0.05, -0.5, 0, 1}, {0.6, 0.5, 0.698, 0.6}, {0.5, 0.45, 0.349, 1.1}, {0.5, 0.55, -0.524, 1}, {0.55, 0.4, -0.698, 0.7}} {
			sin, cos := math.Sincos(p[2])
			out = append(out, fractalPiece{a: p[0] * cos, b: -p[1] * sin, c: p[0] * sin, d: p[1] * cos, f: p[3]})
		}
		return out
	}},
	{Name: "fern on its stalk", Ring: "fern2", pieces: func() []fractalPiece {
		return []fractalPiece{{b: 0.2439, d: 0.3053}, {a: 0.7248, b: 0.0337, c: -0.0253, d: 0.7426, e: 0.206, f: 0.2538}, {a: 0.1583, b: -0.1297, c: 0.355, d: 0.3676, e: 0.1383, f: 0.175}, {a: 0.3386, b: 0.3694, c: 0.2227, d: -0.0756, e: 0.0679, f: 0.0826}}
	}},
	{Name: "twelve circles", Ring: "12", pieces: func() (out []fractalPiece) {
		for _, p := range ringPlaces(12) {
			out = append(out, fractalPiece{a: -0.2 * p[1], b: -0.1 * p[0], c: 0.2 * p[0], d: -0.1 * p[1], e: p[0], f: p[1]})
		}
		return out
	}},
	{Name: "de Rham's rough curve", Ring: "rham", pieces: func() []fractalPiece {
		r, turn := cmplx.Polar(complex(0.6, 0.37))
		s, back := cmplx.Polar(complex(0.4, -0.37))
		return []fractalPiece{polar(r, turn*180/math.Pi, true, 0, 0), polar(s, back*180/math.Pi, true, 0.6, 0.37)}
	}},
	{Name: "de Rham's mesh", Ring: "mesh", pieces: func() []fractalPiece {
		return []fractalPiece{{a: 0.5, b: 0.25, c: 1, d: -0.47}, {a: 0.5, b: -0.25, c: -1, d: -0.47, e: 0.5, f: 1}}
	}},
}

// oddsLeast is the least a piece is taken, for one with no width.
const oddsLeast = 0.02

// prepare finds each piece's fixed point and odds, and moves and scales the
// figure to fill a square 2 wide about 0.
func (f *PointFractal) prepare() {
	f.ready = f.pieces()
	all := 0.0
	for i := range f.ready {
		p := &f.ready[i]
		det := (1-p.a)*(1-p.d) - p.b*p.c
		p.e, p.f = ((1-p.d)*p.e+p.b*p.f)/det, (p.c*p.e+(1-p.a)*p.f)/det
		p.g /= 1 - p.deep
		all += max(math.Abs(p.a*p.d-p.b*p.c), oddsLeast)
		f.odds = append(f.odds, all)
	}
	for i := range f.odds {
		f.odds[i] /= all
	}
	at := [3]float64{f.ready[0].e + 0.1, f.ready[0].f + 0.1, f.ready[0].g + 0.1}
	for range 100 {
		at = f.step(at, 1, 0, 1)
	}
	lo, hi := at, at
	for range 40000 {
		at = f.step(at, 1, 0, 1)
		for a := range at {
			lo[a], hi[a] = min(lo[a], at[a]), max(hi[a], at[a])
		}
	}
	half := max(hi[0]-lo[0], hi[1]-lo[1], hi[2]-lo[2]) / 2
	for i := range f.ready {
		p := &f.ready[i]
		p.e, p.f, p.g = (p.e-(lo[0]+hi[0])/2)/half, (p.f-(lo[1]+hi[1])/2)/half, (p.g-(lo[2]+hi[2])/2)/half
	}
}

// step takes a place to its copy in one of the pieces, each of them size as
// large and turned by the angle of sin and cos about the place it leaves alone.
func (f *PointFractal) step(at [3]float64, size, sin, cos float64) [3]float64 {
	dice, i := placeDice(at), 0
	for i < len(f.odds)-1 && dice >= f.odds[i] {
		i++
	}
	p := &f.ready[i]
	x, y := at[0]-p.e, at[1]-p.f
	x, y = p.a*x+p.b*y, p.c*x+p.d*y
	return [3]float64{p.e + size*(x*cos-y*sin), p.f + size*(x*sin+y*cos), p.g + size*p.deep*(at[2]-p.g)}
}

// placeDice is a number from 0 to 1 made of a place's digits.
func placeDice(at [3]float64) float64 {
	h := uint64(0x9e3779b97f4a7c15)
	for _, v := range at {
		h = bits.RotateLeft64((h^math.Float64bits(v))*0xbf58476d1ce4e5b9, 29)
	}
	h = (h ^ h>>31) * 0x94d049bb133111eb
	return float64((h^h>>29)>>11) / (1 << 53)
}

// pointFractalFar is how far a point goes at most.
const pointFractalFar = 8

var pointFractalKnobs = [3]float32{0, 1, 0}

func pointFractalStep(x, y, z float64) (float64, float64, float64) {
	f := PointFractals[min(max(int(pointFractalKnobs[0]+0.5), 0), len(PointFractals)-1)]
	f.once.Do(f.prepare)
	sin, cos := math.Sincos(float64(pointFractalKnobs[2]) * math.Pi / 180)
	at := f.step([3]float64{x, y, z}, float64(pointFractalKnobs[1]), sin, cos)
	// The labyrinth turned and enlarged grows without end. What gets far comes back.
	if far := max(math.Abs(at[0]), math.Abs(at[1])); far > pointFractalFar {
		at[0], at[1] = at[0]/far, at[1]/far
	}
	return at[0], at[1], at[2]
}

func pointFractalRegister() {
	mapSystems[PointFractalKey] = MapSys{Step: pointFractalStep, IC: [3]float64{0.1, 0.1, 0.1}, Orbits: 1, Diced: true}
	params[PointFractalKey] = []Param{
		{"pointfractal-type", "type", &pointFractalKnobs[0], 0, 0, float32(len(PointFractals) - 1), 1},
		{"pointfractal-size", "size", &pointFractalKnobs[1], 1, 0.5, 1.1, 0.005},
		{"pointfractal-turn", "turn", &pointFractalKnobs[2], 0, -180, 180, 0.5},
	}
	for _, f := range PointFractals {
		names := paramNames["pointfractal-type"]
		paramNames["pointfractal-type"] = [2][]string{append(names[0], f.Name), append(names[1], f.Ring)}
	}
}

// paramNames are the names of the positions of a Param that is a dial, and what
// stands round it.
var paramNames = map[string][2][]string{}

// ParamNames are the names of a dial's positions and what stands round it, or
// nil for a Param that is a number.
func ParamNames(id string) (names, ring []string) { return paramNames[id][0], paramNames[id][1] }
