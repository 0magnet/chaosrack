package rackhost

import (
	"math"
	"testing"
)

func TestAHandOnTheShaderIsItsMouseAndBehindTurnsTheModel(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Set("mode-select", "shader"); err != nil { // the page's id, as --set and ctl give it
		t.Fatal(err)
	}
	before := r.scene.angle
	for _, a := range []struct {
		kind string
		x    float64
	}{{"down", 100}, {"move", 300}} {
		if err := r.SceneAct(400, 200, 1, a.x, 50, a.kind, 0); err != nil {
			t.Fatal(err)
		}
	}
	r.mu.Lock()
	shd, err := r.shaderFrame("shader", true)
	r.mu.Unlock()
	if err != nil || shd == nil || shd.Frame.Mouse != [4]float64{300, 150, 100, 150} {
		t.Errorf("the shader's mouse %v, %v", shd, err)
	}
	if err := r.SceneAct(400, 200, 1, 300, 50, "up", 0); err != nil {
		t.Fatal(err)
	}
	if r.scene.angle != before {
		t.Errorf("a drag on the Shader model turned the scene from %v to %v", before, r.scene.angle)
	}

	if err := r.Set(r.selector, "lorenz"); err != nil {
		t.Fatal(err)
	}
	if err := r.Set("bg-visual", "shader"); err != nil {
		t.Fatal(err)
	}
	for _, a := range []struct {
		kind string
		x    float64
	}{{"down", 180}, {"move", 210}, {"move", 240}, {"up", 240}} {
		if err := r.SceneAct(400, 200, 1, a.x, 100, a.kind, 0); err != nil {
			t.Fatal(err)
		}
	}
	turn := 0.0
	for i := range 3 {
		turn += math.Abs(math.Remainder(r.scene.angle[i]-before[i], 2*math.Pi))
	}
	if turn < 0.3 {
		t.Errorf("with the shader behind, a drag did not turn the model: %v to %v", before, r.scene.angle)
	}
}
