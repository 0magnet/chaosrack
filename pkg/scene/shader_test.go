//go:build !js

package scene

import (
	"context"
	"image"
	"testing"

	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

// TestPlayerDrawsTheScenesShader checks that a render draws the shader a scene
// carries, at the controls the scene gives it, and then a carried one.
func TestPlayerDrawsTheScenesShader(t *testing.T) {
	mod := sceneBuilt(t, "../../scenes/glowfield")
	var name string
	var values map[string]float32
	paint := func(s *sceneframe.Shader, w, h int) (*image.RGBA, error) { //nolint:unparam // the signature Options.ShaderPaint wants
		name, values = s.Program.Name, map[string]float32{}
		for i, c := range s.Program.Controls {
			values[c.Name] = s.Frame.Values[i].F[0]
		}
		return image.NewRGBA(image.Rect(0, 0, w, h)), nil
	}
	ctx := context.Background()
	const fps = 1
	p, err := NewPlayer(ctx, mod, Options{FPS: fps, Width: 64, Height: 36, ShaderPaint: func() func(*sceneframe.Shader, int, int) (*image.RGBA, error) { return paint }})
	if err != nil {
		t.Fatal(err)
	}
	for i := range 31 * fps {
		if _, _, _, err := p.Frame(ctx, nil, nil); err != nil {
			t.Fatal(err)
		}
		if i == 1 && (name != "rings" || values["rings"] != 6) {
			t.Errorf("behind Lorenz is shader %q with rings %v, want the scene's own with 6", name, values["rings"])
		}
	}
	if name != "Plasma" {
		t.Errorf("the second half draws shader %q, want Plasma", name)
	}
}
