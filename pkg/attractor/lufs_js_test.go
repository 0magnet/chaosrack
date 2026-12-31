//go:build js && wasm && !canvasonly

package attractor

import "testing"

// Before the meter has heard anything its displays have dashes, and not the 0 of a sound as
// loud as there can be.
func TestTheLoudnessMeterStartsSilent(t *testing.T) {
	for _, r := range LoudnessReadouts(lufs.res, lufs.target) {
		if r.Text != "  --.-" {
			t.Errorf("%s starts at %q", r.ID, r.Text)
		}
	}
}
