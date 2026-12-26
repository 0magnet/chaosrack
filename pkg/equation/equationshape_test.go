package equation

import (
	"math"
	"slices"
	"testing"
)

func TestParseShape(t *testing.T) {
	e, err := ParseShape("(R + r*cos(v))*cos(u) + u2")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(e.Params, []string{"R", "r", "u2"}) || !e.ShapeUsesV() {
		t.Fatalf("parameters %v, uses v %v", e.Params, e.ShapeUsesV())
	}
	stack := make([]float64, e.StackNeed())
	got := e.EvalShape([2]float64{0.3, 0.8}, []float64{2, 0.5, 7}, stack)
	if want := (2+0.5*math.Cos(0.8))*math.Cos(0.3) + 7; math.Abs(got-want) > 1e-12 {
		t.Errorf("%g, want %g", got, want)
	}
	if e, err := ParseShape("cos(3u)"); err != nil || e.ShapeUsesV() || len(e.Params) != 0 {
		t.Errorf("a curve: %v, parameters %v", err, e.Params)
	}
	for _, bad := range []string{"x + u", "u*t", "w", "cos(u", "u +"} {
		if _, err := ParseShape(bad); err == nil {
			t.Errorf("%q is taken", bad)
		}
	}
}

// u and v are free parameters everywhere else, as they were before there were
// shapes.
func TestUAndVStayParameters(t *testing.T) {
	e, err := ParseExpr("u*x + v")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(e.Params, []string{"u", "v"}) {
		t.Fatalf("parameters %v", e.Params)
	}
	if got := e.Eval([5]float64{3}, []float64{2, 5}, make([]float64, len(e.rpn)+1)); got != 11 {
		t.Errorf("%g, want 11", got)
	}
}
