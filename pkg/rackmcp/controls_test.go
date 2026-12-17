package rackmcp

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// The view's angles are controls: set one and it reads back, and face-on
// puts every angle at 0.
func TestTheViewAnglesAreControls(t *testing.T) {
	cs, _ := connect(t)
	if got := structured(t, call(t, cs, "control_set", map[string]any{"id": "view-angle-x", "value": 30}))["value"]; got != "30" {
		t.Errorf("view-angle-x set to 30 reads %v", got)
	}
	call(t, cs, "control_set", map[string]any{"id": "view-face-on", "value": 1})
	for _, id := range []string{"view-angle-x", "view-angle-y", "view-angle-z"} {
		if got := structured(t, call(t, cs, "control_get", map[string]any{"id": id}))["value"]; got != "0" {
			t.Errorf("after face-on %s reads %v", id, got)
		}
	}
	if got := structured(t, call(t, cs, "control_get", map[string]any{"id": "auto-rotate"}))["value"]; got != "0" {
		t.Errorf("after face-on auto-rotate reads %v", got)
	}
}

// A dial reads to its step's decimals, without the float noise it was
// written with.
func TestADialReadsToItsStep(t *testing.T) {
	for _, c := range []struct {
		value string
		step  float64
		want  string
	}{
		{"0.999999999999996", 0.01, "1"},
		{"0.30000000000000004", 0.1, "0.3"},
		{"12.5", 0.5, "12.5"},
		{"7.0000001", 1, "7"},
		{"-0.0000001", 0.001, "0"},
		{"0.0025", 0.0005, "0.0025"},
		{"abc", 0.1, "abc"},
	} {
		got := valueAtStep(racktui.Control{ControlInfo: controlspec.ControlInfo{Step: c.step}, Value: c.value})
		if got != c.want {
			t.Errorf("%s at step %g reads %q, want %q", c.value, c.step, got, c.want)
		}
	}
	sel := racktui.Control{ControlInfo: controlspec.ControlInfo{IsSelect: true, Step: 1}, Value: "0.50"}
	if got := valueAtStep(sel); got != "0.50" {
		t.Errorf("a select's value was rounded to %q", got)
	}
}
