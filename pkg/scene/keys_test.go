//go:build !js

package scene

import (
	"context"
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/notesched"
	"github.com/0magnet/chaosrack/pkg/scenekit"
)

func TestLayerNotesAreTheLayersOwn(t *testing.T) {
	keys := []scenekit.KeyNote{
		{Midi: 60, At: 0.01, Len: 0.1},
		{Midi: 62, Vel: 64, Len: 0.2, Layer: 1},
		{Midi: 200, Len: 1}, // no such key
	}
	got := layerNotes(keys, 0)
	want := []notesched.Note{{Start: 0.01, Dur: 0.1, Key: 60, Velocity: 127}}
	if len(got) != 1 || got[0] != want[0] {
		t.Fatalf("layer 0 plays %+v, want %+v", got, want)
	}
	if got := layerNotes(keys, 1); len(got) != 1 || got[0].Velocity != 64 {
		t.Fatalf("layer 1 plays %+v", got)
	}
}

// TestKeySlidesPlaysTheKeys draws the first slide of scenes/keyslides: the
// rack's Keys sound, under full scale, and the rack's base controls are
// turned before the scene turns its own.
func TestKeySlidesPlaysTheKeys(t *testing.T) {
	mod := sceneBuilt(t, "../../scenes/keyslides")
	ctx := context.Background()
	p, err := NewPlayer(ctx, mod, Options{FPS: 30, Width: 64, Height: 36, Seconds: 2,
		RackSet: [][2]string{{"keys-lvl", "80"}, {"syn-preset", "noise"}}})
	if err != nil {
		t.Fatal(err)
	}
	var all []float32
	for range 60 {
		_, sl, _, err := p.Frame(ctx, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, sl...)
	}
	peak := 0.0
	for _, x := range all {
		peak = math.Max(peak, math.Abs(float64(x)))
	}
	if rms := loudness(all); rms < 0.01 || peak > 0.89 {
		t.Errorf("two seconds of slides are %.3f rms, peaking at %.3f", rms, peak)
	}
	if got := p.layers[0].set["syn-preset"]; got != "piano" {
		t.Errorf("the first section plays %q, want piano", got)
	}
	if _, err := NewPlayer(ctx, mod, Options{FPS: 30, Width: 64, Height: 36, RackSet: [][2]string{{"no-such-knob", "1"}}}); err == nil {
		t.Error("a control the rack has not got was turned")
	}
}
