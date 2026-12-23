package beadmesh

import (
	"math"
	"testing"
)

func TestParts(t *testing.T) {
	var m Mesh
	m.Rod(Point{}, Point{3, 0, 4}, [2]float64{0.5, 0.5}, [2]float64{0, 1}, [2]float64{1, 1}, 6)
	m.Bead(Point{1, 2, 3}, 0.5, White, 1, true)
	m.Lettering("√65", Point{}, 1, White, 1)
	s := m.Surface()
	for i := 0; i < len(s.Verts); i += 5 {
		if u, v := s.Verts[i+3], s.Verts[i+4]; !(u > 0 && u < 1 && v > 0 && v < 1) {
			t.Fatalf("vertex %d is painted from %v, %v", i/5, u, v)
		}
	}
	// A rod's rim is its radius from its axis, and a bead's all of it.
	for i := range 6 {
		a := Point{float64(s.Verts[10*i]), float64(s.Verts[10*i+1]), float64(s.Verts[10*i+2])}
		if math.Abs(length(a)-0.5) > 1e-6 || math.Abs(dot(a, Point{3, 0, 4})) > 1e-6 {
			t.Errorf("rim point %d is at %v", i, a)
		}
	}
	for _, f := range s.Faces {
		if int(f) >= m.Vertices() {
			t.Fatalf("a face of vertex %d of %d", f, m.Vertices())
		}
	}
}

func TestFullMeshLeavesPartsOut(t *testing.T) {
	var m Mesh
	for range 2000 {
		m.Bead(Point{}, 1, 0, 1, true)
	}
	if n := m.Vertices(); n > VerticesMax || n < VerticesMax-100 {
		t.Errorf("%d vertices", n)
	}
}

func TestTurning(t *testing.T) {
	p := Point{1, 2, 3}
	if q := Unturned(Turned(p, 0.7, -0.4), 0.7, -0.4); length(sub(p, q)) > 1e-12 {
		t.Errorf("%v came back as %v", p, q)
	}
	if q := Turned(Point{0, 1, 0}, 0, 0.3); q[2] <= 0 {
		t.Errorf("tipping takes the top away from the viewer: %v", q)
	}
}
