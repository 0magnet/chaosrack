//go:build !js

package subcmds

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestRenderSceneRecordsOnlyIntoAVideo: what is playing is drawn as it
// plays, which only a video can hold.
func TestRenderSceneRecordsOnlyIntoAVideo(t *testing.T) {
	out := filepath.Join(t.TempDir(), "still.png")
	err := renderArgs(t, "--scene", "none.wasm", "--audio", "2", "-o", out)
	if err == nil || !strings.Contains(err.Error(), "only into a video") {
		t.Errorf("--scene --audio into a .png: %v", err)
	}
}
