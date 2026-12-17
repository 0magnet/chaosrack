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

// controlIDs are the ids controls_list answers with args.
func controlIDs(t *testing.T, args map[string]any) map[string]string {
	t.Helper()
	cs, _ := connect(t)
	call(t, cs, "model_set", map[string]any{"model": "lorenz"})
	out := map[string]string{}
	for _, c := range structured(t, call(t, cs, "controls_list", args))["controls"].([]any) {
		m := c.(map[string]any)
		out[m["id"].(string)] = m["value"].(string)
	}
	return out
}

// The model bank holds every model's knobs, and only the chosen model's
// mean anything: the others are left out unless all of them are asked for.
func TestControlsListIsTheChosenModelsKnobs(t *testing.T) {
	ids := controlIDs(t, nil)
	if _, ok := ids["lorenz-s"]; !ok {
		t.Error("the Lorenz model's own σ is not listed")
	}
	if _, ok := ids["rossler-intg"]; ok {
		t.Error("the Rössler's integrator is listed under the Lorenz model")
	}
	if _, ok := ids["rossler-dt"]; ok {
		t.Error("the Rössler's dt is listed under the Lorenz model")
	}
	if _, ok := ids["rotation-controls-x"]; !ok {
		t.Error("a control that is no model's is left out")
	}
	all := controlIDs(t, map[string]any{"all": true})
	if _, ok := all["rossler-dt"]; !ok {
		t.Error("all does not list the Rössler's dt")
	}
}

// A filter on a model's name lists its knobs, whatever their ids begin with.
func TestControlsListFiltersByTheModelsName(t *testing.T) {
	ids := controlIDs(t, map[string]any{"filter": "rabinovich", "all": true})
	for _, id := range []string{"rab-alpha", "rab-gamma"} {
		if _, ok := ids[id]; !ok {
			t.Errorf("filter rabinovich leaves out %s", id)
		}
	}
}
