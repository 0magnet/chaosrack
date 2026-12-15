package linedraw

import "testing"

func TestStripSegmentsAreConsecutive(t *testing.T) {
	m := &Mesh{Vertices: []float32{0, 0, 0, 1, 0, 0, 2, 0, 0, 3, 0, 0}, Points: [2]int{0, 4}, Strip: true}
	v, next := SegmentsAppend(nil, m, Identity(), 0, 0, 2)
	if len(v) != 4*MeshVertex || next != 2 {
		t.Fatalf("%d floats, next %d", len(v), next)
	}
	if v[0] != 0 || v[MeshVertex] != 1 || v[2*MeshVertex] != 1 || v[3*MeshVertex] != 2 {
		t.Fatalf("lines not a vertex and the next: %v", v)
	}
	// The last line, then it wraps to the first without joining 3 to 0.
	v, next = SegmentsAppend(nil, m, Identity(), 0, next, 2)
	if len(v) != 2*MeshVertex || v[0] != 2 || v[MeshVertex] != 3 || next != 0 {
		t.Fatalf("after the wrap: %v next %d", v, next)
	}
}

// A still model under a still sweep is pushed once; a new sweep or a new
// figure pushes again, within the budget.
func TestPersistencePushesWhatIsNew(t *testing.T) {
	var p Persistence
	m := &Mesh{Vertices: make([]float32, 3*400), Indices: make([]uint16, 2*399)}
	for i := range 399 {
		m.Indices[2*i], m.Indices[2*i+1] = uint16(i), uint16(i+1)
	}
	for i := range m.Vertices {
		m.Vertices[i] = float32(i % 7)
	}
	const ringCap = 64 * 1024
	v, mode := p.Next(m, Identity(), 0, ringCap, 10, 1.0/60)
	if mode != Lines || len(v) != 2*min(399, PushBudget(ringCap, 10, 1.0/60))*MeshVertex {
		t.Fatalf("first push: %d floats in mode %v", len(v), mode)
	}
	if v, _ := p.Next(m, Identity(), 0.016, ringCap, 10, 1.0/60); v != nil {
		t.Fatal("pushed a still model again")
	}
	if v, _ := p.Next(m, Rotation(0, 0.1, 0), 0.032, ringCap, 10, 1.0/60); v == nil {
		t.Fatal("the sweep moved and nothing was pushed")
	}
	m.Vertices[0] = 42
	if v, _ := p.Next(m, Rotation(0, 0.1, 0), 0.048, ringCap, 10, 1.0/60); v == nil {
		t.Fatal("a new figure was not pushed")
	}
	pts := &Mesh{Vertices: make([]float32, 30), Points: [2]int{0, 10}}
	if _, mode := p.Next(pts, Identity(), 1, ringCap, 10, 1.0/60); mode != Points {
		t.Fatal("points pushed as lines")
	}
}
