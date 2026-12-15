package rackhost

import (
	"math"
	"testing"
)

func poseNear(a, b mat3) bool {
	for r := range 3 {
		for c := range 3 {
			if math.Abs(a[r][c]-b[r][c]) > 1e-9 {
				return false
			}
		}
	}
	return true
}

// With the sweep on a drag turns the view and leaves the knobs' pose; the
// model is drawn at view·pose. Switching the sweep off keeps it where it
// was seen, with the view folded into the angles.
func TestSweepTurnsTheViewNotTheKnobs(t *testing.T) {
	var s scene
	s.angle = [3]float64{0.3, 0.5, 0.1}
	knobs := s.angle
	if got := s.drawnAngle(true); got != knobs {
		t.Fatalf("no drag yet, drawn at %v, not %v", got, knobs)
	}
	s.persist.viewTurn(rotX(0.4).mul(rotY(-0.2)))
	drawn := s.drawnAngle(true)
	if s.angle != knobs {
		t.Fatalf("a drag with the sweep on moved the knobs to %v", s.angle)
	}
	want := rotX(0.4).mul(rotY(-0.2)).mul(poseOf(knobs))
	if !poseNear(poseOf(drawn), want) {
		t.Fatal("not drawn at view times pose")
	}
	off := s.drawnAngle(false)
	if !poseNear(poseOf(off), want) || s.persist.viewSet {
		t.Fatal("switching the sweep off moved the model or kept the view")
	}
}

// mat4Of hands linedraw the pose column-major, as GL reads it.
func TestMat4OfIsColumnMajor(t *testing.T) {
	m := rotZ(math.Pi / 2)
	g := mat4Of(m)
	// Column 0 is where x goes: to y under a quarter turn about z.
	if math.Abs(float64(g[0])) > 1e-6 || math.Abs(float64(g[1])-m[1][0]) > 1e-6 {
		t.Fatalf("column 0 %v, want x to %v", g[:3], [3]float64{m[0][0], m[1][0], m[2][0]})
	}
}
