package rackhost

import (
	"errors"
	"image"
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/sceneframe"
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

func TestSkinShaderGoesToTheGPUAndTheCPUSaysItCannot(t *testing.T) {
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	for id, v := range map[string]string{r.selector: "globe", "skin-visual": "shader"} {
		if err := r.Set(id, v); err != nil {
			t.Fatal(err)
		}
	}
	r.mu.Lock()
	shd, err := r.shaderFrame("globe", true)
	r.mu.Unlock()
	if err != nil || shd == nil || !shd.SkinOnly {
		t.Fatalf("SKIN's shader frame %+v, %v", shd, err)
	}
	if _, err := r.drawScene(64, 48, 1, nil); !errors.Is(err, errSkinShaderNeedsGPU) {
		t.Errorf("drawn on the CPU: %v", err)
	}
	f := &sceneframe.Frame{Size: image.Pt(64, 48)}
	if _, err := r.drawScene(64, 48, 1, &sceneRecord{frame: f}); err != nil {
		t.Fatal(err)
	}
	if f.Shader == nil || !f.Shader.SkinOnly || len(f.Cells) != 1 || len(f.Cells[0].Skin) < 12 {
		t.Fatalf("for the GPU: shader %+v, cells %d", f.Shader, len(f.Cells))
	}
	for i := 0; i+3 < len(f.Cells[0].Skin); i += 4 {
		if x, y := f.Cells[0].Skin[i], f.Cells[0].Skin[i+1]; x < 0 || x > 64 || y < 0 || y > 48 {
			t.Fatalf("a point of the globe's skin at %v, %v, off its 64 by 48 frame", x, y)
		}
	}
}
