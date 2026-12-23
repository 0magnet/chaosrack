package unitdistance

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/beadmesh"
	"github.com/0magnet/chaosrack/pkg/beampath"
)

// Counts worked out by hand, from the literature, or known by formula.
func TestKnownPairs(t *testing.T) {
	for _, c := range []struct {
		name        string
		set         *Set
		step        Number
		dots, pairs int
	}{
		{"a 14 by 14 grid at 1", Square(14), Number{A: 1}, 196, 2 * 14 * 13},
		{"at root 5", Square(14), Number{A: 5}, 196, 4 * 13 * 12},
		{"at 5", Square(14), Number{A: 25}, 196, 2*14*9 + 4*11*10},
		{"at root 65", Square(14), Number{A: 65}, 196, 4*13*6 + 4*10*7},
		{"at root 3, which no two are", Square(14), Number{A: 3}, 196, 0},
		{"cubes at 1", Cube(4), Number{A: 1}, 64, 3 * 16 * 3},
		{"seven dots, the most pairs they can have", Triangular(1), Number{A: 4}, 7, 12},
		{"a hexagon of side 3", Triangular(3), Number{A: 4}, 37, 90},
		{"balls about one", Stacked(2), Number{A: 2}, 13, 36},
		// u(9) = 18 and 81 is the most known for 27: B. Alexeev, D. G. Mixon
		// and H. Parshall, arXiv:2412.11914, Table 1 and Theorem 1.
		{"two triangles added", Triangles(2), ThirdsStep, 9, 18},
		{"three", Triangles(3), ThirdsStep, 27, 81},
		{"four", Triangles(4), ThirdsStep, 81, 324},
		{"five", Triangles(5), ThirdsStep, 243, 1215},
		{"one tetrahedron", Tetrahedra(1), TetrahedraStep, 4, 6},
		{"two", Tetrahedra(2), TetrahedraStep, 16, 48},
		{"the twelve roots of one about 0", Twelvefold(4), Number{A: 4}, 13, 24},
		{"an icosahedron", Icosahedral(15, 15), Number{A: 16}, 13, 30},
	} {
		if len(c.set.Spots) != c.dots {
			t.Errorf("%s: %d dots, want %d", c.name, len(c.set.Spots), c.dots)
		}
		if got := len(c.set.Pairs(c.step)); got != c.pairs {
			t.Errorf("%s: %d pairs, want %d", c.name, got, c.pairs)
		}
	}
}

// Every pattern at every size: dots all apart, and the exact count the same
// as brute force in decimals, no pair being near a step without being on it.
func TestPairsAgainstDecimals(t *testing.T) {
	for _, solid := range []bool{false, true} {
		for p := PatternSquare; p <= PatternSums; p++ {
			for size := 1; size <= SizeMax; size++ {
				s := SetOf(p, solid, size)
				seen := map[Spot]bool{}
				for _, spot := range s.Spots {
					seen[spot] = true
				}
				if len(seen) != len(s.Spots) || len(seen) < 3 || len(seen) > 400 {
					t.Errorf("pattern %d solid %v size %d: %d dots, %d places", p, solid, size, len(s.Spots), len(seen))
				}
				for k := 1; k <= StepCount; k++ {
					step := StepOf(p, solid, k)
					want := math.Sqrt(s.Value(step)) / float64(s.Divisor)
					brute := 0
					for i := range s.Spots {
						a := s.Place(i)
						for j := range i {
							b := s.Place(j)
							if math.Abs(math.Hypot(math.Hypot(a[0]-b[0], a[1]-b[1]), a[2]-b[2])/want-1) < 1e-10 {
								brute++
							}
						}
					}
					got := len(s.Pairs(step))
					if got != brute {
						t.Errorf("pattern %d solid %v size %d step %d: %d pairs, by decimals %d", p, solid, size, k, got, brute)
					}
					if size == 8 {
						t.Logf("pattern %d solid %v step %s: %d dots, %d pairs", p, solid, s.StepName(p, step), len(s.Spots), got)
						if got == 0 {
							t.Error("none")
						}
					}
				}
			}
		}
	}
}

// Every pair a step apart is drawn, by the beam as by the rods.
func TestNetDrawsEveryPair(t *testing.T) {
	n := NewNet()
	n.Names = false
	var beam beampath.Path
	for p := PatternSquare; p <= PatternSums; p++ {
		for _, n.Solid = range []bool{false, true} {
			for n.Size = 1; n.Size <= SizeMax; n.Size++ {
				for n.Step = 1; n.Step <= StepCount; n.Step++ {
					n.Pattern = p
					n.Advance(1)
					dots, pairs := n.Counts()
					n.Surface()
					n.Beam(&beam)
					drawn := map[[2]int]bool{}
					for _, c := range n.chains {
						for k, d := range c.dots[1:] {
							drawn[[2]int{min(d, c.dots[k]), max(d, c.dots[k])}] = true
						}
					}
					if len(drawn) != pairs {
						t.Fatalf("pattern %d solid %v size %d step %d: the beam draws %d pairs of %d", p, n.Solid, n.Size, n.Step, len(drawn), pairs)
					}
					if beam.Len() > 65535 {
						t.Fatalf("pattern %d solid %v size %d step %d: a path of %d places", p, n.Solid, n.Size, n.Step, beam.Len())
					}
					bead := 16
					if dots < 100 {
						bead = 86
					}
					if got, want := n.mesh.Vertices(), pairs*6+dots*bead; got != want {
						t.Fatalf("pattern %d solid %v size %d step %d: %d vertices, want %d, of %d", p, n.Solid, n.Size, n.Step, got, want, beadmesh.VerticesMax)
					}
				}
			}
		}
	}
}

func BenchmarkNet(b *testing.B) {
	n := NewNet()
	for b.Loop() {
		n.Advance(1e-3)
		n.Surface()
	}
}

// Everything the caption says is drawn: a step of √5 does not read as 5.
func TestCaptionIsWhole(t *testing.T) {
	var whole, bare beampath.Path
	for p := PatternSquare; p <= PatternSums; p++ {
		for _, solid := range []bool{false, true} {
			n := NewNet()
			n.Pattern, n.Solid = p, solid
			for n.Step = 1; n.Step <= StepCount; n.Step++ {
				n.Advance(0)
				for _, r := range n.stepName() {
					bare.Reset()
					whole.Reset()
					bare.Text("1", beampath.Point{}, beampath.Point{1}, beampath.Point{0, 1}, 1, 0, 1)
					whole.Text("1"+string(r), beampath.Point{}, beampath.Point{1}, beampath.Point{0, 1}, 1, 0, 1)
					if whole.Len() == bare.Len() {
						t.Errorf("%q in %q is not drawn", r, n.stepName())
					}
				}
			}
		}
	}
}
