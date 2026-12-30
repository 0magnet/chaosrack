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

// The scope's drawings and games turn when they are turned, as the
// page's do.
func TestTheScopesDrawingsTurn(t *testing.T) {
	for _, model := range []string{"bounceball", "pong", "lissajou", "graphicartist", "scopeclock", "scopetext"} {
		r := presetRack(t, mapStore{})
		set(t, r, "auto-rotate", "0", r.selector, model)
		var was [16]float32
		for _, turn := range []string{"", "30"} {
			if turn != "" {
				set(t, r, "view-angle-y", turn)
			}
			f, err := r.SceneFrame(400, 300)
			if err != nil || len(f.Cells) == 0 || len(f.Cells[0].Lines.Models) == 0 {
				t.Fatalf("%s: nothing is drawn: %v", model, err)
			}
			models := f.Cells[0].Lines.Models // the graticule, on the glass, before the figure
			m := models[len(models)-1].Uniforms.M
			if turn != "" && m == was {
				t.Errorf("%s does not turn", model)
			}
			was = m
		}
	}
}
