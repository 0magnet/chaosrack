package hullcost

import (
	"math"
	"math/rand"
	"testing"
)

func near(t *testing.T, name string, got, want, by float64) {
	t.Helper()
	if math.Abs(got-want) > by {
		t.Errorf("%s costs %.6f, want %.6f", name, got, want)
	}
}

// The papers' own cases, and polytopes worked out by hand from their edges'
// lengths and dihedral angles.
func TestKnownCosts(t *testing.T) {
	root3 := math.Sqrt(3)
	triangle := []Point{{0, 0, 0}, {1, 0, 0}, {0.5, root3 / 2, 0}}
	near(t, "one place", Cost([]Point{{1, 2, 3}}, 2), 0, 0)
	near(t, "three in one place", Cost([]Point{{1, 2, 3}, {1, 2, 3}, {1, 2, 3}}, 2), 0, 0)
	near(t, "a wire", Cost([]Point{{0, 0, 0}, {3, 4, 0}}, 2), 5, 1e-12)
	near(t, "a wire in space", Cost([]Point{{0, 0, 0}, {1, 2, 2}}, 2), 3, 1e-12)
	near(t, "a unit triangle", Cost(triangle, 2), 1.5, 1e-12)
	near(t, "a unit triangle of 8 values", Cost(triangle, 8), 4.5, 1e-12)
	near(t, "a unit triangle on its side", Cost([]Point{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}, 2), 1.5*math.Sqrt2, 1e-12)
	near(t, "a unit square", Cost([]Point{{0, 0, 0}, {1, 1, 0}, {1, 0, 0}, {0, 1, 0}}, 2), 2, 1e-12)
	near(t, "a square with a place inside and on an edge",
		Cost([]Point{{0.5, 0.5, 0}, {0, 0, 0}, {1, 1, 0}, {0.5, 0, 0}, {1, 0, 0}, {0, 1, 0}}, 2), 2, 1e-12)
	near(t, "a copy between two", Cost([]Point{{0, 0, 0}, {0.3, 0, 0}, {1, 0, 0}}, 2), 1, 1e-12)
	near(t, "a unit tetrahedron", Cost([]Point{{0, 0, 0}, {1, 0, 0}, {0.5, root3 / 2, 0}, {0.5, root3 / 6, math.Sqrt(2.0 / 3)}}, 2),
		6*(math.Pi-math.Acos(1.0/3))/(2*math.Pi), 1e-12)
	var cube, box []Point
	for i := range 8 {
		p := Point{float64(i & 1), float64(i >> 1 & 1), float64(i >> 2)}
		cube, box = append(cube, p), append(box, Point{2 * p[0], 3 * p[1], 5 * p[2]})
	}
	near(t, "a unit cube", Cost(cube, 2), 3, 1e-12)
	near(t, "a box", Cost(box, 2), 10, 1e-12)
	r := 1 / math.Sqrt2
	near(t, "a unit octahedron", Cost([]Point{{r, 0, 0}, {-r, 0, 0}, {0, r, 0}, {0, -r, 0}, {0, 0, r}, {0, 0, -r}}, 2),
		12*math.Acos(1.0/3)/(2*math.Pi), 1e-12)
}

// widthAveraged is the definition itself: twice the mean of how long the
// points' shadow is along a direction, over directions spread evenly.
func widthAveraged(points []Point, directions int) float64 {
	sum := 0.0
	golden := math.Pi * (3 - math.Sqrt(5))
	for i := range directions {
		z := 1 - (2*float64(i)+1)/float64(directions)
		r := math.Sqrt(1 - z*z)
		sin, cos := math.Sincos(golden * float64(i))
		low, high := math.Inf(1), math.Inf(-1)
		for _, p := range points {
			h := p[0]*r*cos + p[1]*r*sin + p[2]*z
			low, high = min(low, h), max(high, h)
		}
		sum += high - low
	}
	return 2 * sum / float64(directions)
}

func TestWidthIsTheMeanShadow(t *testing.T) {
	r := rand.New(rand.NewSource(1)) //nolint:gosec // the same places every time
	for n := 2; n <= 12; n++ {
		for _, deep := range []float64{0, 1} {
			points := make([]Point, n)
			for i := range points {
				points[i] = Point{r.Float64(), r.Float64(), deep * r.Float64()}
			}
			got, want := Width(points), widthAveraged(points, 200000)
			if math.Abs(got-want) > 2e-4*want {
				t.Errorf("%d points, depth %v: %v, and by its definition %v", n, deep, got, want)
			}
		}
	}
}

// Moving, turning, copying and shuffling the places changes nothing, and one
// more place never costs less.
func TestWidthKeeps(t *testing.T) {
	r := rand.New(rand.NewSource(2)) //nolint:gosec // the same places every time
	for range 300 {
		n := 2 + r.Intn(9)
		points := make([]Point, n)
		for i := range points {
			points[i] = Point{r.Float64(), r.Float64(), r.Float64()}
		}
		was := Width(points)
		sin, cos := math.Sincos(r.Float64() * 6)
		moved := make([]Point, n)
		for i, p := range r.Perm(n) {
			q := points[p]
			moved[i] = Point{q[0]*cos - q[1]*sin + 3, q[0]*sin + q[1]*cos - 1, q[2] + 2}
		}
		near(t, "moved", Width(append(moved, moved[0])), was, 1e-9)
		if more := Width(append(points, Point{r.Float64(), r.Float64(), 2 * r.Float64()})); more < was-1e-9 {
			t.Fatalf("a place more costs %v after %v", more, was)
		}
	}
}
