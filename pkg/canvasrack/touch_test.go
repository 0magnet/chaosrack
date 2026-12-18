package canvasrack

import (
	"testing"

	"github.com/0magnet/progterm/glterm"
)

// touchKind names an event for a test's comparison.
func touchKind(e glterm.TabSurfaceEvent) string {
	if e.Kind == glterm.TabSurfacePinch {
		return [...]string{"pinch-start", "pinch-move", "pinch-end"}[e.Pinch.Phase]
	}
	return [...]string{"press", "release", "move"}[e.Mouse.Action]
}

// One finger is the pointer; a second makes a pinch of the two, after
// which neither is the pointer until it lifts.
func TestTwoFingersMakeAPinch(t *testing.T) {
	var tc touches
	var got []string
	step := func(id int, phase TouchPhase, x, y float32) []glterm.TabSurfaceEvent {
		es := tc.step(id, phase, x, y)
		for _, e := range es {
			got = append(got, touchKind(e))
		}
		return es
	}
	step(1, TouchDown, 100, 100)
	step(1, TouchMove, 110, 100)
	start := step(2, TouchDown, 210, 100)
	if len(start) != 1 || start[0].Pinch.Dist != 100 || start[0].Pinch.X != 160 {
		t.Fatalf("the second finger began %+v, want a pinch 100 apart about x 160", start)
	}
	move := step(2, TouchMove, 310, 100)
	if len(move) != 1 || move[0].Pinch.Dist != 200 {
		t.Fatalf("spreading sent %+v, want the fingers 200 apart", move)
	}
	step(2, TouchUp, 310, 100)
	step(1, TouchMove, 120, 100)
	step(1, TouchUp, 120, 100)
	step(3, TouchDown, 50, 50)
	want := []string{"press", "move", "pinch-start", "pinch-move", "pinch-end", "press"}
	if len(got) != len(want) {
		t.Fatalf("sent %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("sent %v, want %v", got, want)
		}
	}
}
