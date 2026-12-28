package transition

import (
	"bytes"
	"testing"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// Every kind begins on the old picture and ends exactly on the new one.
func TestACanvasEndsOnTheNewPicture(t *testing.T) {
	const w, h = 48, 32
	old, now := make([]byte, 3*w*h), make([]byte, 3*w*h)
	for i := range old {
		old[i], now[i] = byte(i), byte(255-i/7)
	}
	for _, kind := range Kinds {
		full, err := Of(&scenekit.Transition{Kind: kind, Seconds: 1})
		if err != nil {
			t.Fatal(err)
		}
		step, err := StepOf(full)
		if err != nil {
			t.Fatal(err)
		}
		var c Canvas
		px := make([]byte, len(old))
		step.Progress = 0
		c.Blend(px, old, w, h, step)
		for _, at := range []float64{0.25, 0.5, 0.75, 1} {
			copy(px, now)
			step.Progress = at
			c.Blend(px, old, w, h, step)
		}
		if !bytes.Equal(px, now) {
			t.Errorf("%s does not end on the new picture", kind)
		}
	}
}
