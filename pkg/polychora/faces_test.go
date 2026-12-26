package polychora

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/geom"
)

func TestEveryFaceIsFoundBetweenTwoCells(t *testing.T) {
	for form := range NumForms {
		faces := facesMade[form]()
		if len(faces) != solids[form].faces || len(cellsOf(form)) != solids[form].cells {
			t.Errorf("%s: %d faces and %d cells", FormNames[form], len(faces), len(cellsOf(form)))
		}
		of, count := Of(form), map[Point]int{}
		for _, f := range faces {
			for _, cell := range f.cells {
				count[cell]++
				for _, n := range f.corners {
					if d := dot(cell, of.Corners[n]) - dot(cell, of.Corners[f.corners[0]]); math.Abs(d) > 1e-9 {
						t.Fatalf("%s: a face is not in its cell", FormNames[form])
					}
				}
			}
		}
		for _, n := range count {
			if n != 2*solids[form].faces/solids[form].cells {
				t.Fatalf("%s: a cell has %d faces", FormNames[form], n)
			}
		}
	}
}

// turnedShapes are a solid at rest and turned.
func turnedShapes(form int) (out []Shape) {
	for i := range 12 {
		a := float64(i)
		out = append(out, Shape{Form: form, View: 0.6, Turn: [3]float64{37 * a, 11 * a * a, 0}}, Shape{Form: form, View: a / 12, Turn: [3]float64{0, 0, 30 * a}})
	}
	return out
}

func corner(s geom.Skin, n uint16) (p [3]float64, u, v float64) {
	c := s.Vertices[5*int(n):]
	return [3]float64{float64(c[0]), float64(c[1]), float64(c[2])}, float64(c[3]), float64(c[4])
}

// Turned any way, a solid of hundreds of faces is covered once all round, and by
// the part of the picture that belongs there.
func TestTheRoundPictureIsWhole(t *testing.T) {
	for _, form := range []int{Cells120, Cells600} {
		for _, shape := range turnedShapes(form) {
			s := Skin(shape)
			if len(s.Vertices)/5 > geom.MaxVertices {
				t.Fatalf("%s: %d corners", FormNames[form], len(s.Vertices)/5)
			}
			for i := range 200 {
				y := 1 - (2*float64(i)+1)/200
				sin, cos := math.Sincos(float64(i)*2.39996 + 0.01)
				to := [3]float64{sin * math.Sqrt(1-y*y), y, cos * math.Sqrt(1-y*y)}
				hits := 0
				for k := 0; k < len(s.Triangles); k += 3 {
					a, ua, va := corner(s, s.Triangles[k])
					b, ub, vb := corner(s, s.Triangles[k+1])
					c, uc, vc := corner(s, s.Triangles[k+2])
					wa, wb, wc := triple(to, b, c), triple(a, to, c), triple(a, b, to)
					all := triple(a, b, c)
					if all < 0 {
						wa, wb, wc, all = -wa, -wb, -wc, -all
					}
					if all < 1e-12 || wa < 0 || wb < 0 || wc < 0 {
						continue
					}
					hits++
					sum := wa + wb + wc
					u, v := (wa*ua+wb*ub+wc*uc)/sum, (wa*va+wb*vb+wc*vc)/sum
					wantU, wantV := 0.5+math.Atan2(to[0], to[2])/(2*math.Pi), 0.5+math.Asin(y)/math.Pi
					off := math.Abs(math.Remainder(u-wantU, 1)) * math.Sqrt(1-y*y)
					if off > 0.03 || math.Abs(v-wantV) > 0.03 {
						t.Fatalf("%s %v: at %.3f, %.3f of the picture it has %.3f, %.3f", FormNames[form], shape, wantU, wantV, u, v)
					}
				}
				if hits != 1 {
					t.Fatalf("%s %v: covered %d times at %.3f", FormNames[form], shape, hits, to)
				}
			}
		}
	}
}

func triple(a, b, c [3]float64) float64 {
	return a[0]*(b[1]*c[2]-b[2]*c[1]) + a[1]*(b[2]*c[0]-b[0]*c[2]) + a[2]*(b[0]*c[1]-b[1]*c[0])
}

// The panes of a solid are whole pictures inside its reach, and none of a 16-cell
// or a 24-cell cuts through another.
func TestPanesDoNotCutThroughEachOther(t *testing.T) {
	for form := range Cells120 {
		for _, shape := range turnedShapes(form) {
			s := Skin(shape)
			for v := s.Vertices; len(v) > 0; v = v[5:] {
				if d := v[0]*v[0] + v[1]*v[1] + v[2]*v[2]; d > 1.0001 || v[3] < 0 || v[3] > 1 || v[4] < 0 || v[4] > 1 {
					t.Fatalf("%s: a corner is at %v", FormNames[form], v[:5])
				}
			}
			if form < Cells16 {
				continue
			}
			for i := 0; i < len(s.Triangles); i += 3 {
				for j := 0; j < len(s.Triangles); j += 3 {
					if i != j && cuts(s, s.Triangles[i:], s.Triangles[j:]) {
						t.Fatalf("%s %v: pane %d cuts through %d", FormNames[form], shape, i/3, j/3)
					}
				}
			}
		}
	}
}

// cuts reports whether a side of triangle a goes through triangle b.
func cuts(s geom.Skin, a, b []uint16) bool {
	p, _, _ := corner(s, b[0])
	q, _, _ := corner(s, b[1])
	r, _, _ := corner(s, b[2])
	less := func(x, y [3]float64) [3]float64 { return [3]float64{x[0] - y[0], x[1] - y[1], x[2] - y[2]} }
	for i := range 3 {
		from, _, _ := corner(s, a[i])
		to, _, _ := corner(s, a[(i+1)%3])
		d, e := triple(less(from, p), less(q, p), less(r, p)), triple(less(to, p), less(q, p), less(r, p))
		if math.Abs(d) < 1e-6 || math.Abs(e) < 1e-6 || d*e > 0 {
			continue
		}
		var at [3]float64
		for k := range at {
			at[k] = from[k] + d/(d-e)*(to[k]-from[k])
		}
		n := [3]float64{}
		x, y := less(q, p), less(r, p)
		for k := range n {
			n[k] = x[(k+1)%3]*y[(k+2)%3] - x[(k+2)%3]*y[(k+1)%3]
		}
		long := dot3(n, n)
		wa, wb := triple(n, less(at, p), y)/long, triple(n, x, less(at, p))/long
		if wa > 1e-3 && wb > 1e-3 && wa+wb < 1-1e-3 {
			return true
		}
	}
	return false
}

func BenchmarkSkin(b *testing.B) {
	for b.Loop() {
		Skin(Shape{Form: Cells600, View: 0.6, Turn: [3]float64{20, 0, 0}})
	}
}
