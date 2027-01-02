package rackhost

import "testing"

// Auto-rotate turned off leaves the model still, whatever turned it; a link may still
// have it off and a rate knob turning.
func TestAutoRotateOffStandsStill(t *testing.T) {
	r := newRack(t)
	for _, id := range rotationKnobs {
		set(t, r, id, "0.3")
	}
	set(t, r, "auto-rotate", "0")
	for _, id := range rotationKnobs {
		if v := r.value(id); v != "0" {
			t.Errorf("%s is %s with auto-rotate off, want 0", id, v)
		}
	}
	if _, _, _, err := r.LinkLoad("#lorenz&ry=0.12&ar=0", false); err != nil {
		t.Fatal(err)
	}
	if v, auto := r.value(rotationKnobs[1]), r.value("auto-rotate"); v != "0.12" || auto != "0" {
		t.Errorf("the link gives a rate of %s and auto-rotate %s, want 0.12 and 0", v, auto)
	}
}
