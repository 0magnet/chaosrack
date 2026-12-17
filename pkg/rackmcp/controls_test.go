package rackmcp

import "testing"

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
