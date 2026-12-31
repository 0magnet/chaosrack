package rackhost

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// With MOUSE on inner a drag, the wheel and two fingers are the model inside's, and on
// outer the view's.
func TestTheHandHasTheModelThatMouseSays(t *testing.T) {
	r := sourcedRack(t, "video", "globe")
	act := func(kind string, x, y, delta float64) {
		t.Helper()
		if err := r.SceneAct(400, 300, 1, x, y, kind, delta); err != nil {
			t.Fatal(err)
		}
	}
	hand := func() {
		act("down", 200, 150, 0)
		act("move", 240, 150, 0)
		act("up", 240, 150, 0)
		act("wheel", 200, 150, -200)
		act("pan-begin", 200, 150, 0)
		act("pan", 230, 120, 0)
		act("up", 230, 120, 0)
	}
	view := func() [4]float64 {
		return [4]float64{r.scene.angle[0], r.scene.angle[1], r.scene.angle[2], r.knob("camera-zoom")}
	}
	inner := func() [4]float64 {
		return [4]float64{r.knob(attractor.InsideY), r.knob(attractor.InsideSize), r.knob(attractor.InsidePosX), r.knob(attractor.InsidePosY)}
	}
	outer, was := view(), inner()
	hand()
	if view() == outer || inner() != was {
		t.Errorf("on outer the view went from %v to %v and the model inside from %v to %v", outer, view(), was, inner())
	}
	set(t, r, attractor.InsideMouse, attractor.InsideMouseInner)
	outer = view()
	hand()
	if now := inner(); view() != outer || now[0] == was[0] || now[1] <= was[1] || now[2] <= 0 || now[3] <= 0 {
		t.Errorf("on inner the view went from %v to %v and the model inside from %v to %v", outer, view(), was, now)
	}
}
