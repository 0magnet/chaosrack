package linedraw

import "testing"

// A figure that stands still is pushed again when its light changes, and a
// blanked jump of its beam is not kept for an export.
func TestPersistenceSeesTheBeamsLight(t *testing.T) {
	m := &Mesh{
		Vertices: []float32{0, 0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 1, 1, 0, 0},
		Lights:   []float32{1, 1, 0, 0, 1, 1}, Stride: 4, Points: [2]int{0, 6}, Strip: true,
	}
	var p Persistence
	next := func(now float32) int {
		v, _ := p.Next(m, Identity(), now, 1000, 10, 1.0/60)
		return len(v)
	}
	if next(1) == 0 {
		t.Fatal("nothing pushed")
	}
	if next(2) != 0 {
		t.Error("the same figure is pushed again")
	}
	m.Lights = []float32{1, 1, 0, 0, 1, 2}
	if next(3) == 0 {
		t.Error("a brighter line is not pushed")
	}
	_, kept := p.Kept(0)
	for _, push := range kept {
		x := push.Positions
		for i := 0; i+5 < len(x); i += 6 {
			if x[i] == 1 && x[i+1] == 0 && x[i+3] == 0 && x[i+4] == 1 {
				t.Error("the jump between the lines is kept")
			}
		}
	}
}
