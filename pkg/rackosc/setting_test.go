package rackosc

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// What a selector cannot do is an error to the sender: with no options (the
// bifurcation's SWEEP before its model is shown), or a place that is no
// number. Both ended the program.
func TestASelectorRefusesWhatHasNoPlace(t *testing.T) {
	empty := racktui.Control{ControlInfo: controlspec.ControlInfo{ID: "bif-sweep", IsSelect: true}}
	two := racktui.Control{ControlInfo: controlspec.ControlInfo{ID: "two", IsSelect: true}, Options: []string{"a", "b"}, Value: "a"}
	dial := racktui.Control{ControlInfo: controlspec.ControlInfo{ID: "dial", Max: 10, Step: 1}, Value: "1"}
	nan := []any{float32(math.NaN())}
	for _, c := range []struct {
		name string
		ctl  racktui.Control
		op   string
		args []any
	}{
		{"next of none", empty, opNext, nil},
		{"prev of none", empty, opPrev, nil},
		{"a select at NaN", two, opNorm, nan},
		{"a dial at NaN", dial, opNorm, nan},
	} {
		t.Run(c.name, func(t *testing.T) {
			defer func() {
				if p := recover(); p != nil {
					t.Errorf("panicked: %v", p)
				}
			}()
			if v, err := settingOf(c.ctl, c.op, c.args); err == nil {
				t.Errorf("was set to %q", v)
			}
		})
	}
	if v, err := settingOf(two, opNext, nil); err != nil || v != "b" {
		t.Errorf("next of a is %q, %v", v, err)
	}
}
