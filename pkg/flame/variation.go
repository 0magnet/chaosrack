package flame

import "math"

// Variation is one of the paper's nonlinear functions of the plane (Appendix,
// "Catalog of Variations"), which a map ends in a blend of (section 3).
type Variation int

// The variations a flame here is made of, each with its number in the paper.
const (
	Linear       Variation = iota // 0
	Sinusoidal                    // 1
	Spherical                     // 2
	Swirl                         // 3
	Horseshoe                     // 4
	Handkerchief                  // 6
	Heart                         // 7
	Disc                          // 8
	Spiral                        // 9
	Diamond                       // 11
	Julia                         // 13
	Bubble                        // 28
	variationCount
)

// VariationNames are their names in the paper.
var VariationNames = []string{
	"linear", "sinusoidal", "spherical", "swirl", "horseshoe", "handkerchief",
	"heart", "disc", "spiral", "diamond", "julia", "bubble",
}

// VariationShort are the names short enough for a dial.
var VariationShort = []string{"lin", "sin", "sph", "swrl", "hors", "hank", "hrt", "disc", "spir", "diam", "jul", "bub"}

// variationNear keeps 1/r finite at the middle of the plane.
const variationNear = 1e-12

// at is the variation at x, y. The paper's theta is arctan(x/y), so that its sine
// is x/r and its cosine y/r. coin picks julia's half turn, its Omega.
func (v Variation) at(x, y float64, coin bool) (float64, float64) {
	switch v {
	case Sinusoidal:
		s, _ := sinCos(x)
		t, _ := sinCos(y)
		return s, t
	case Spherical:
		k := 1 / (x*x + y*y + variationNear)
		return k * x, k * y
	case Swirl:
		s, c := sinCos(x*x + y*y)
		return x*s - y*c, x*c + y*s
	case Bubble:
		k := 4 / (x*x + y*y + 4)
		return k * x, k * y
	case Linear:
		return x, y
	}
	r := math.Sqrt(x*x + y*y + variationNear)
	sine, cosine := x/r, y/r
	switch v {
	case Horseshoe:
		return (x - y) * (x + y) / r, 2 * x * y / r
	case Handkerchief:
		s, c := sinCos(r)
		return r * (sine*c + cosine*s), r * (cosine*c + sine*s)
	case Heart:
		s, c := sinCos(arcTan(x, y) * r)
		return r * s, -r * c
	case Disc:
		s, c := sinCos(math.Pi * r)
		k := arcTan(x, y) / math.Pi
		return k * s, k * c
	case Spiral:
		s, c := sinCos(r)
		return (cosine + s) / r, (sine - c) / r
	case Diamond:
		s, c := sinCos(r)
		return sine * c, cosine * s
	case Julia:
		// The root of r at half the angle, by the half angle's formulas.
		c, s := math.Sqrt((r+y)/2), math.Copysign(math.Sqrt(max(r-y, 0)/2), x)
		if coin {
			return -c, -s
		}
		return c, s
	}
	return x, y
}

// circleSteps is how many parts the table of the circle has. Between two of them
// a straight line is off by less than a millionth.
const circleSteps = 4096

var circle = func() (t [circleSteps + 1][2]float64) {
	for i := range t {
		t[i][0], t[i][1] = math.Sincos(2 * math.Pi * float64(i) / circleSteps)
	}
	return t
}()

// sinCos is the sine and the cosine of x, near enough for a picture: Go's own
// are the most of a step where they are software, as under js/wasm.
func sinCos(x float64) (float64, float64) {
	turns := x * (circleSteps / (2 * math.Pi))
	whole := math.Floor(turns)
	part := turns - whole
	i := int(int64(whole)) & (circleSteps - 1)
	a, b := &circle[i], &circle[i+1]
	return a[0] + (b[0]-a[0])*part, a[1] + (b[1]-a[1])*part
}

// arcTan is the angle whose sine goes as x and whose cosine as y, to within a
// hundred thousandth: a polynomial in the smaller over the larger.
func arcTan(x, y float64) float64 {
	ax, ay := math.Abs(x), math.Abs(y)
	low, high := min(ax, ay), max(ax, ay)
	if high == 0 {
		return 0
	}
	t := low / high
	s := t * t
	// Abramowitz and Stegun, Handbook of Mathematical Functions, 4.4.49.
	a := t * (1 + s*(-0.3333314528+s*(0.1999355085+s*(-0.1420889944+s*(0.1065626393+s*(-0.0752896400+s*(0.0429096138+s*(-0.0161657367+s*0.0028662257))))))))
	if ax > ay {
		a = math.Pi/2 - a
	}
	if y < 0 {
		a = math.Pi - a
	}
	return math.Copysign(a, x)
}
