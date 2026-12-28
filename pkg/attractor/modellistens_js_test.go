//go:build js && wasm && !canvasonly

package attractor

import "testing"

// The page opens the rack's capture for a model that listens: a Rutt-Etra
// set to the sound by a link lay flat, as nothing else had opened it.
func TestAModelSetToTheSoundListens(t *testing.T) {
	defer func(v float32) { rutt.srcF = v }(rutt.srcF)
	for _, c := range []struct {
		mode string
		src  float32
		want bool
	}{{"ruttetra", 0, false}, {"ruttetra", 1, true}, {"takens", 0, true}, {"lorenz", 1, false}} {
		rutt.srcF = c.src
		if got := modelListens(c.mode); got != c.want {
			t.Errorf("%s with the Rutt-Etra's src at %v listens: %v", c.mode, c.src, got)
		}
	}
}
