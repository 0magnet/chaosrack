package rackhost

import "testing"

// A drag on the scene moves the paddle on that side.
func TestADragMovesAPaddle(t *testing.T) {
	r := presetRack(t, mapStore{})
	set(t, r, r.selector, "pong")
	for _, kind := range []string{"down", "move"} {
		if err := r.SceneAct(400, 200, 1, 40, 50, kind, 0); err != nil {
			t.Fatal(err)
		}
	}
	angle := r.scene.angle
	if got := r.sound.games.pong.PadL; got < 0.5 {
		t.Errorf("the left paddle is at %v", got)
	}
	if err := r.SceneAct(400, 200, 1, 300, 150, "up", 0); err != nil || r.scene.angle != angle || r.sound.games.held {
		t.Errorf("letting go turns the view, or keeps the paddle: %v", err)
	}
}
