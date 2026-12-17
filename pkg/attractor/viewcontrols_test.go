package attractor

import (
	"math"
	"testing"
)

func TestViewAnglesReadInDegreesAndWrap(t *testing.T) {
	for _, c := range []struct {
		rad  float64
		want string
	}{
		{0, "0"}, {math.Pi / 2, "90"}, {-math.Pi / 2, "270"}, {2 * math.Pi, "0"}, {1, "57.3"},
	} {
		if got := ViewAngleText(c.rad); got != c.want {
			t.Errorf("ViewAngleText(%v) = %q, want %q", c.rad, got, c.want)
		}
	}
	if r, err := ViewAngleParse("450"); err != nil || ViewAngleText(r) != "90" {
		t.Errorf("450° reads %q (%v), want 90", ViewAngleText(r), err)
	}
	if _, err := ViewAngleParse("left"); err == nil {
		t.Error("a word was taken as an angle")
	}
	ids := map[string]bool{}
	for _, c := range ViewControlsOf("View") {
		ids[c.ID] = true
	}
	for i, id := range ViewAngleIDs {
		if !ids[id] || ViewAngleAxis(id) != i {
			t.Errorf("%s is not axis %d among the view controls", id, i)
		}
	}
	if !ids[ViewFaceOnID] || ViewAngleAxis(ViewFaceOnID) != -1 {
		t.Error("the face-on switch is missing or reads as an angle")
	}
}
