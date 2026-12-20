//go:build !js

package scene

import (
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
