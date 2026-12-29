package dynamics

import (
	"math"
	"math/cmplx"
)

// Maps that treat turns and mirrors alike, so that their chaos has the symmetry of
// a flower or a tiling (M. Field and M. Golubitsky, Symmetry in Chaos, 1992).

const (
	// SymmetricIconKey is the key of the maps with the symmetry of a flower.
	SymmetricIconKey = "symmetricicon"
	// SymmetricQuiltKey is the key of the maps with the symmetry of a tiling.
	SymmetricQuiltKey = "symmetricquilt"
)

// SymmetricIcon is one of the book's settings of the map
// z' = (λ + α|z|² + β Re zⁿ + δ cos(np arg z)|z| + iω) z + γ conj(z)ⁿ⁻¹.
type SymmetricIcon struct {
	Name, Ring                               string
	Lambda, Alpha, Beta, Gamma, Delta, Omega float64
	N, P                                     int
	// Size is how far out its figure goes, by our count.
	Size float64
	// Part is that one orbit keeps to a part of the symmetric figure, the rest
	// of which other orbits draw.
	Part bool
}

// SymmetricIcons are the settings, in the order of the book's figures.
var SymmetricIcons = []SymmetricIcon{
	{Name: "Halloween", Ring: "hal", Size: 0.78, Lambda: -2.7, Alpha: 5, Beta: 1.5, Gamma: 1, N: 6},
	{Name: "Mayan Bracelet", Ring: "maya", Size: 1.19, Lambda: -2.08, Alpha: 1, Beta: -0.1, Gamma: 0.167, N: 7},
	{Name: "Wild Chaos", Ring: "wild", Size: 1.31, Lambda: 1.5, Alpha: -1, Beta: -0.02, Gamma: -0.75, Delta: 0.04, N: 3, P: 24},
	{Name: "Clam Triple", Ring: "clam", Size: 1.30, Lambda: 1.56, Alpha: -1, Beta: 0.1, Gamma: -0.82, Omega: 0.12, N: 3},
	{Name: "Emperor's Cloak", Ring: "cloak", Size: 0.83, Lambda: -1.806, Alpha: 1.806, Gamma: 1, N: 5},
	{Name: "The Trampoline", Ring: "tramp", Size: 1.28, Lambda: 1.56, Alpha: -1, Beta: 0.1, Gamma: -0.82, N: 3},
	{Name: "Fish and Eye", Ring: "eye", Size: 0.40, Lambda: -2.18, Alpha: 10, Beta: -12, Gamma: 1, N: 3, Part: true},
	{Name: "Fish", Ring: "fish", Size: 0.41, Lambda: -2.195, Alpha: 10, Beta: -12, Gamma: 1, N: 3},
	{Name: "Swirling Streamers", Ring: "swirl", Size: 0.98, Lambda: -1.86, Alpha: 2, Gamma: 1, Omega: 0.1, N: 4},
	{Name: "Lace by Nine", Ring: "lace", Size: 0.64, Lambda: -2.5, Alpha: 8, Beta: -0.7, Gamma: 1, Delta: -0.9, N: 9},
	{Name: "Gothic Medallion", Ring: "goth", Size: 0.45, Lambda: -2.38, Alpha: 10, Beta: -12.3, Gamma: 0.75, Delta: 0.02, N: 5, P: 1},
	{Name: "The Sand Dollar", Ring: "sand", Size: 1.00, Lambda: -2.34, Alpha: 2, Beta: 0.2, Gamma: 0.1, N: 5},
	{Name: "Pentagon Attractor", Ring: "penta", Size: 1.26, Lambda: 2.6, Alpha: -2, Gamma: -0.5, N: 5},
	{Name: "Chaotic Flower", Ring: "flowr", Size: 0.71, Lambda: -2.5, Alpha: 5, Beta: -1.9, Gamma: 1, Omega: 0.188, N: 5},
	{Name: "Mercedes-Benz", Ring: "merc", Size: 1.01, Lambda: 1, Alpha: -2.1, Gamma: 1, Delta: 1, N: 3, P: 1},
	{Name: "Kachina Dolls", Ring: "kach", Size: 0.91, Lambda: 2.409, Alpha: -2.5, Gamma: 0.9, N: 23},
	{Name: "Sunflower", Ring: "sun", Size: 1.05, Lambda: -2.225, Alpha: 1.5, Beta: -0.014, Gamma: 0.002, Delta: -0.02, N: 57},
	{Name: "Santa Chiara", Ring: "chiar", Size: 0.91, Lambda: 2.409, Alpha: -2.5, Beta: -0.2, Gamma: 0.81, N: 24},
	{Name: "French Glass", Ring: "glass", Size: 0.70, Lambda: -2.05, Alpha: 3, Beta: -16.79, Gamma: 1, N: 9},
	{Name: "The Pentacle", Ring: "pcle", Size: 1.01, Lambda: -2.32, Alpha: 2.32, Gamma: 0.75, N: 5},
	{Name: "Star of David", Ring: "star", Size: 1.44, Lambda: -2.42, Alpha: 1, Beta: -0.04, Gamma: 0.14, Delta: 0.088, N: 6},
	{Name: "Golden Flintstone", Ring: "flint", Size: 1.33, Lambda: 2.5, Alpha: -2.5, Gamma: 0.9, N: 3},
	{Name: "IMA Logo", Ring: "ima", Size: 1.23, Lambda: 1.455, Alpha: -1, Beta: 0.03, Gamma: -0.8, N: 3},
	{Name: "Conjugate Attractor", Ring: "conj", Size: 1.21, Lambda: 1.5, Alpha: -1, Beta: 0.1, Gamma: -0.8, N: 3, Part: true},
	{Name: "Trinity in Red", Ring: "trin", Size: 1.21, Lambda: 1.5, Alpha: -1, Beta: 0.1, Gamma: -0.805, N: 3},
}

// symmetricIconStart is off every mirror line, which an orbit never leaves.
var symmetricIconStart = complex(0.01, 0.02)

const (
	symmetricIconOpens = 9 // Lace by Nine
	// symmetricIconFar is farther than any of the figures goes. An orbit past
	// it is on its way out, and starts again.
	symmetricIconFar   = 6
	symmetricIconTurns = 60
)

// The knobs are what is added to the setting: λ α β γ δ ω n p.
var symmetricIconKnobs = [9]float32{symmetricIconOpens}

// complexPower is z to the n.
func complexPower(z complex128, n int) complex128 {
	out := complex(1, 0)
	for ; n > 0; n >>= 1 {
		if n&1 != 0 {
			out *= z
		}
		z *= z
	}
	return out
}

// Next is where the map takes z.
func (s SymmetricIcon) Next(z complex128) complex128 {
	r := cmplx.Abs(z)
	before := complexPower(z, s.N-1)
	size := s.Lambda + s.Alpha*r*r + s.Beta*real(before*z)
	if s.Delta != 0 && r > 0 {
		size += s.Delta * r * real(complexPower(z/complex(r, 0), s.N*s.P))
	}
	return complex(size, s.Omega)*z + complex(s.Gamma, 0)*cmplx.Conj(before)
}

func symmetricIconAt(k [9]float32) SymmetricIcon {
	s := SymmetricIcons[min(max(int(k[0]+0.5), 0), len(SymmetricIcons)-1)]
	s.Lambda += float64(k[1])
	s.Alpha += float64(k[2])
	s.Beta += float64(k[3])
	s.Gamma += float64(k[4])
	s.Delta += float64(k[5])
	s.Omega += float64(k[6])
	s.N = min(max(s.N+int(math.Round(float64(k[7]))), 2), symmetricIconTurns)
	s.P = max(s.P+int(math.Round(float64(k[8]))), 0)
	return s
}

// symmetricIconStep draws each figure to reach 1. Its third value is how far
// out the point it came from was, which no turn or mirror changes.
func symmetricIconStep(x, y, _ float64) (float64, float64, float64) {
	s := symmetricIconAt(symmetricIconKnobs)
	size := complex(s.Size, 0)
	z := s.Next(complex(x, y) * size)
	if !(cmplx.Abs(z) < symmetricIconFar) {
		z = symmetricIconStart
	}
	z /= size
	return real(z), imag(z), math.Hypot(x, y)
}

// SymmetricQuilt is one of the book's settings of the map of a square tile, which
// Next has.
type SymmetricQuilt struct {
	Name, Ring                               string
	Lambda, Alpha, Beta, Gamma, Omega, Shift float64
	M                                        int
}

// SymmetricQuilts are the settings, in the order of the book's figures.
var SymmetricQuilts = []SymmetricQuilt{
	{"Emerald Mosaic", "emer", -0.59, 0.2, 0.1, -0.33, 0, 0, 2},
	{"Sugar and Spice", "sugar", -0.59, 0.2, 0.1, -0.27, 0, 0.5, 0},
	{"Sicilian Tile", "sicil", -0.2, -0.1, 0.1, -0.25, 0, 0, 0},
	{"Roses", "roses", 0.25, -0.3, 0.2, 0.3, 0, 0, 1},
	{"Wagonwheels", "wheel", -0.28, 0.25, 0.05, -0.24, 0, 0, -1},
	{"Victorian Tiles", "vict", -0.12, -0.36, 0.18, -0.14, 0, 0.5, 1},
	{"Mosque", "mosq", 0.1, 0.2, 0.1, 0.39, 0, 0, -1},
	{"Brown Tiles", "brown", -0.589, 0.2, 0.04, -0.2, 0, 0.5, 0},
	{"Cathedral Attractor", "cath", -0.28, 0.08, 0.45, -0.05, 0, 0.5, 0},
	{"Gyroscopes", "gyro", -0.59, 0.2, 0.2, 0.3, 0, 0, 2},
	{"Cats' Eyes", "cats", -0.28, 0.25, 0.05, -0.24, 0, 0.5, -1},
	{"Flowers with Ribbons", "ribbn", -0.11, -0.26, 0.19, -0.059, 0.07, 0.5, 2},
}

const (
	// symmetricQuiltSide is how many tiles are laid each way.
	symmetricQuiltSide  = 3
	symmetricQuiltOpens = 0
)

// The knobs are what is added to the setting: λ α β γ ω s m.
var symmetricQuiltKnobs = [8]float32{symmetricQuiltOpens}

// Next is where the map takes a place of the tile, whose sides are 1.
func (q SymmetricQuilt) Next(x, y float64) (float64, float64) {
	sx, cx := math.Sincos(2 * math.Pi * x)
	sy, cy := math.Sincos(2 * math.Pi * y)
	s2x, c2x := 2*sx*cx, 1-2*sx*sx
	s2y, c2y := 2*sy*cy, 1-2*sy*sy
	s3x, s3y := s2x*cx+c2x*sx, s2y*cy+c2y*sy
	m := float64(q.M)
	return tilePlace(m*x + q.Shift + q.Lambda*sx - q.Omega*sy + q.Alpha*sx*cy + q.Beta*s2x + q.Gamma*s3x*c2y),
		tilePlace(m*y + q.Shift + q.Lambda*sy + q.Omega*sx + q.Alpha*sy*cx + q.Beta*s2y + q.Gamma*s3y*c2x)
}

// tilePlace is v on a tile, from 0 up to but not 1.
func tilePlace(v float64) float64 {
	if v -= math.Floor(v); v < 1 {
		return v
	}
	return 0
}

func symmetricQuiltAt(k [8]float32) SymmetricQuilt {
	q := SymmetricQuilts[min(max(int(k[0]+0.5), 0), len(SymmetricQuilts)-1)]
	q.Lambda += float64(k[1])
	q.Alpha += float64(k[2])
	q.Beta += float64(k[3])
	q.Gamma += float64(k[4])
	q.Omega += float64(k[5])
	q.Shift += float64(k[6])
	q.M += int(math.Round(float64(k[7])))
	return q
}

// symmetricQuiltTile is the corner of the tile v lies on.
func symmetricQuiltTile(v float64) float64 {
	return min(max(math.Floor(v+symmetricQuiltSide/2.0), 0), symmetricQuiltSide-1) - symmetricQuiltSide/2.0
}

// symmetricQuiltStep keeps an orbit on its tile, and the tiles from -1 to 1.
// Its third value is how far from its tile's middle the point came from.
func symmetricQuiltStep(x, y, _ float64) (float64, float64, float64) {
	const half = symmetricQuiltSide / 2.0
	x, y = x*half, y*half
	left, low := symmetricQuiltTile(x), symmetricQuiltTile(y)
	u, v := tilePlace(x-left), tilePlace(y-low)
	nx, ny := symmetricQuiltAt(symmetricQuiltKnobs).Next(u, v)
	// Off the edge itself, where rounding would put it on the next tile.
	nx, ny = min(max(nx, 1e-9), 1-1e-9), min(max(ny, 1e-9), 1-1e-9)
	return (left + nx) / half, (low + ny) / half, math.Hypot(u-0.5, v-0.5) / half
}

// symmetricQuiltStart is the same place on each tile.
func symmetricQuiltStart(i, _ int) [3]float64 {
	const half = symmetricQuiltSide / 2.0
	return [3]float64{(float64(i%symmetricQuiltSide) - half + 0.173) / half, (float64(i/symmetricQuiltSide%symmetricQuiltSide) - half + 0.419) / half}
}

func symmetricChaosRegister() {
	at := symmetricIconStart
	mapSystems[SymmetricIconKey] = MapSys{Step: symmetricIconStep, IC: [3]float64{real(at), imag(at)}, Orbits: 1}
	k := &symmetricIconKnobs
	params[SymmetricIconKey] = []Param{
		{"symmetricicon-type", "type", &k[0], symmetricIconOpens, 0, float32(len(SymmetricIcons) - 1), 1},
		{"symmetricicon-lambda", "λ", &k[1], 0, -0.5, 0.5, 0.001},
		{"symmetricicon-alpha", "α", &k[2], 0, -1, 1, 0.005},
		{"symmetricicon-beta", "β", &k[3], 0, -1, 1, 0.005},
		{"symmetricicon-gamma", "γ", &k[4], 0, -0.5, 0.5, 0.001},
		{"symmetricicon-delta", "δ", &k[5], 0, -0.5, 0.5, 0.001},
		{"symmetricicon-omega", "ω", &k[6], 0, -0.5, 0.5, 0.001},
		{"symmetricicon-n", "n", &k[7], 0, -20, 20, 1},
		{"symmetricicon-p", "p", &k[8], 0, -24, 24, 1},
	}
	mapSystems[SymmetricQuiltKey] = MapSys{
		Step: symmetricQuiltStep, IC: symmetricQuiltStart(4, 9), Seed: symmetricQuiltStart,
		Orbits: symmetricQuiltSide * symmetricQuiltSide, Settles: true,
	}
	q := &symmetricQuiltKnobs
	params[SymmetricQuiltKey] = []Param{
		{"symmetricquilt-type", "type", &q[0], symmetricQuiltOpens, 0, float32(len(SymmetricQuilts) - 1), 1},
		{"symmetricquilt-lambda", "λ", &q[1], 0, -0.5, 0.5, 0.001},
		{"symmetricquilt-alpha", "α", &q[2], 0, -0.5, 0.5, 0.001},
		{"symmetricquilt-beta", "β", &q[3], 0, -0.5, 0.5, 0.001},
		{"symmetricquilt-gamma", "γ", &q[4], 0, -0.5, 0.5, 0.001},
		{"symmetricquilt-omega", "ω", &q[5], 0, -0.5, 0.5, 0.001},
		{"symmetricquilt-shift", "shift", &q[6], 0, -0.5, 0.5, 0.005},
		{"symmetricquilt-m", "m", &q[7], 0, -4, 4, 1},
	}
	var names, ring []string
	for _, s := range SymmetricIcons {
		names, ring = append(names, s.Name), append(ring, s.Ring)
	}
	paramNames["symmetricicon-type"] = [2][]string{names, ring}
	names, ring = nil, nil
	for _, s := range SymmetricQuilts {
		names, ring = append(names, s.Name), append(ring, s.Ring)
	}
	paramNames["symmetricquilt-type"] = [2][]string{names, ring}
}
