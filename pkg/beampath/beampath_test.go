package beampath

import "testing"

// The jump to a new line is blanked at both its ends, and a line is not.
func TestJumpsAreBlanked(t *testing.T) {
	var p Path
	p.Line(Point{0, 0}, Point{1, 0}, 0, 1)
	p.Line(Point{0, 1}, Point{1, 1}, 0.5, 0.7)
	drawn, n := 0.0, p.Len()
	if len(p.Vertices) != 4*n || len(p.Lights) != n {
		t.Fatalf("%d numbers and %d lights for %d vertices", len(p.Vertices), len(p.Lights), n)
	}
	for i := 1; i < n; i++ {
		if p.Lights[i-1] <= 0 && p.Lights[i] <= 0 {
			continue
		}
		dx, dy := float64(p.Vertices[4*i]-p.Vertices[4*i-4]), float64(p.Vertices[4*i+1]-p.Vertices[4*i-3])
		if dy != 0 {
			t.Errorf("the beam is on from %v to %v", p.Vertices[4*i-4:4*i], p.Vertices[4*i:4*i+4])
		}
		drawn += dx
	}
	if drawn != 2 {
		t.Errorf("%v drawn of two lines 1 long", drawn)
	}
}
