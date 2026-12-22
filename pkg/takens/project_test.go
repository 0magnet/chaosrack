package takens

import (
	"math"
	"testing"
)

// At its defaults the projection is the first three delays, exactly.
func TestTheDefaultProjectionIsTheFirstThreeDelays(t *testing.T) {
	p := Project(3, 0, 0)
	if p.Lags() != 2 || p.Turned() {
		t.Fatalf("%+v reaches %d back, turned %v", p, p.Lags(), p.Turned())
	}
	m := p.Matrix()
	v := [DimMax]float32{0.3, -0.7, 0.2, 9, 9}
	if got := p.Point(&m, &v); got != [3]float32{0.3, -0.7, 0.2} {
		t.Errorf("drawn at %v", got)
	}
	// Three delays have nowhere to turn.
	if Project(3, 0, 1).Turned() {
		t.Error("three delays turned")
	}
}

// Every choice of axes draws the delays it names, whatever dim says.
func TestEveryChoiceOfAxes(t *testing.T) {
	v := [DimMax]float32{0, 1, 2, 3, 4}
	for i, a := range Axes {
		p := Project(3, float32(i), 0)
		m := p.Matrix()
		got := p.Point(&m, &v)
		if got != [3]float32{float32(a[0]), float32(a[1]), float32(a[2])} {
			t.Errorf("%s draws %v", AxesNames[i], got)
		}
		if p.Lags() < a[2] {
			t.Errorf("%s reaches only %d back", AxesNames[i], p.Lags())
		}
	}
	for _, v := range []float32{float32(math.NaN()), float32(math.Inf(1)), -5, 1e9} {
		if p := Project(v, v, 0); p.Dim < 3 || p.Dim > DimMax {
			t.Errorf("a knob at %v gives %d dimensions", v, p.Dim)
		}
	}
}

// Turning is a rotation: the drawn axes stay at right angles and of length
// one, so nothing is drawn larger than it is, and every delay comes into it.
func TestTurningIsARotation(t *testing.T) {
	for dim := 4; dim <= DimMax; dim++ {
		seen := [DimMax]float64{}
		for step := range 200 {
			m := Project(float32(dim), 0, float64(step)*0.1).Matrix()
			for i := range 3 {
				for j := range 3 {
					s := 0.0
					for k := range DimMax {
						s += float64(m[i][k]) * float64(m[j][k])
						seen[k] = max(seen[k], math.Abs(float64(m[i][k])))
					}
					want := 0.0
					if i == j {
						want = 1
					}
					if math.Abs(s-want) > 1e-5 {
						t.Fatalf("dim %d: axes %d and %d have product %f", dim, i, j, s)
					}
				}
			}
		}
		for d := range DimMax {
			if in := seen[d] > 0.9; in != (d < dim) {
				t.Errorf("dim %d: delay %d comes in at most %.2f", dim, d, seen[d])
			}
		}
	}
}

// The angle follows the clock, and stops at the three delays themselves.
func TestTurningFollowsTheClock(t *testing.T) {
	var s Turning
	s.Step(90, 1000)
	a := s.Step(90, 1050)
	if d := s.Step(90, 1150) - a; math.Abs(d-math.Pi/20) > 1e-9 {
		t.Errorf("turned %f in a tenth of a second at 90 degrees a second", d)
	}
	if s.Step(0, 1200) != 0 {
		t.Error("still turned with the rate at 0")
	}
}
