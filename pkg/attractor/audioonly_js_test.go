//go:build js && wasm && !canvasonly

package attractor

import (
	"slices"
	"testing"
)

func TestTheAudioRackKeepsThePictureAndItsMeters(t *testing.T) {
	want := []string{"visual", "visual · model", "monitor", "view", "grid", "display", "layers · colors", "console", "record", "presets", "loudness", "features", "radio", "video"}
	for _, k := range append(declaredModuleKeys(t), "visual", "visual · model", "mixer", "synth", "wander") {
		if got := audioRackModule(k); got != slices.Contains(want, k) {
			t.Errorf("the audio rack keeping %q is %v", k, got)
		}
	}
}
