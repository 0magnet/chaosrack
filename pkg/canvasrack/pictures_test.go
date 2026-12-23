package canvasrack

import (
	"errors"
	"image"
	"testing"
)

// A model that is a picture on a plane reaches the canvas as a CPU picture,
// since framegl draws no planes.
func TestPictureModelShown(t *testing.T) {
	r, err := New(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	r.size = image.Pt(400, 300)
	r.pane = image.Rect(0, 0, 400, 200)
	for _, model := range []string{"recurrence", "spectrogram", "termanim"} {
		if err := r.rack.Set(r.rack.ModelControl(), model); err != nil {
			t.Fatal(model, err)
		}
		if _, err := r.sceneDraw(0, 0); err != nil {
			t.Fatal(model, err)
		}
		if r.scene == nil || r.scene.Image == nil {
			t.Errorf("%s: no picture", model)
		}
	}
	if err := r.rack.Set(r.rack.ModelControl(), "lorenz"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.sceneDraw(0, 0); err != nil {
		t.Fatal(err)
	}
	if r.scene.Image != nil {
		t.Error("lorenz: drawn on the CPU")
	}
}

// The Shader model, which this rack does not draw, says so and is not black.
func TestTheShaderModelSaysItIsLeftOut(t *testing.T) {
	r, err := New(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	r.size, r.pane = image.Pt(320, 200), image.Rect(0, 0, 320, 200)
	if err := r.rack.Set(r.rack.ModelControl(), "shader"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.sceneDraw(320, 200); !errors.Is(err, errShaderLeftOut) {
		t.Errorf("the Shader model says %v", err)
	}
	if err := r.rack.Set(r.rack.ModelControl(), "lorenz"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.sceneDraw(320, 200); err != nil {
		t.Errorf("lorenz says %v", err)
	}
}
