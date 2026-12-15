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

// Kept is what the pushes held, sweep and positions, newest last, no more
// than a ring of the cap holds.
func TestPersistenceKeepsWhatItPushed(t *testing.T) {
	var p Persistence
	m := &Mesh{Vertices: []float32{1, 0, 0, 0, 1, 0, 0, 0, 1}, Indices: []uint16{0, 1, 1, 2}}
	for k := range 5 {
		p.Next(m, Rotation(0, float64(k)*0.1, 0), float32(k), 8, 10, 1.0/60)
	}
	mode, kept := p.Kept(-1)
	if mode != Lines {
		t.Fatalf("mode %v, want lines", mode)
	}
	if len(kept) != 2 {
		t.Fatalf("%d pushes kept, want the 2 a ring of 8 holds", len(kept))
	}
	last := kept[len(kept)-1]
	if last.Birth != 4 || last.Sweep != Rotation(0, 0.4, 0) || len(last.Positions) != 12 {
		t.Fatalf("last push %+v", last)
	}
	x, y, z := Apply(last.Sweep, 1, 0, 0)
	if last.Positions[0] != x || last.Positions[1] != y || last.Positions[2] != z {
		t.Errorf("first vertex %v, want the sweep's %v %v %v", last.Positions[:3], x, y, z)
	}
	if _, since := p.Kept(3.5); len(since) != 1 {
		t.Errorf("%d pushes after 3.5, want 1", len(since))
	}
	p.Reset()
	if _, kept := p.Kept(-1); len(kept) != 0 {
		t.Error("Reset kept pushes")
	}
}
