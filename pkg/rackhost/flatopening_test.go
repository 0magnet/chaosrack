package rackhost

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// The Number Tree opens turned in space and face-on flat, laid flat before it
// is first drawn or after, and is turned again when it is taken back.
func TestAFlatFigureOpensFaceOn(t *testing.T) {
	o, err := NewOffline(30)
	if err != nil {
		t.Fatal(err)
	}
	o.OpeningSet()
	step := func(id, v string) {
		if id != "" {
			if err := o.Set(id, v); err != nil {
				t.Fatal(err)
			}
		}
		n := o.Samples(0)
		if _, _, _, err := o.Frame(160, 90, make([]float32, n), make([]float32, n)); err != nil {
			t.Fatal(err)
		}
	}
	pose, _ := attractor.OpeningPose("padic", false)
	near := func(when string, want [3]float64) {
		t.Helper()
		for i := range want {
			if d := o.r.viewAngle[i] - want[i]; d > 0.03 || d < -0.03 {
				t.Errorf("%s it is seen from %v, want %v", when, o.r.viewAngle, want)
				return
			}
		}
	}
	if err := o.SelectModel("padic"); err != nil {
		t.Fatal(err)
	}
	step("padic-dim", "0")
	near("flat", [3]float64{})
	step("padic-dim", "1")
	near("in space", pose)
	step("padic-dim", "0")
	near("flat again", [3]float64{})
}
