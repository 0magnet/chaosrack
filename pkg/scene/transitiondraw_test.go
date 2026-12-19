package scene

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// frameOf is a w by h RGB frame all of value v.
func frameOf(w, h int, v byte) []byte {
	px := make([]byte, w*h*3)
	for i := range px {
		px[i] = v
	}
	return px
}

func TestTransitionMaskRevealsTheIrisFromItsMiddle(t *testing.T) {
	const w, h = 64, 36
	px, old := frameOf(w, h, 200), frameOf(w, h, 10)
	step := TransitionStep{Kind: scenekit.TransitionMask, Progress: 0.4, Mask: scenekit.Mask{Shape: scenekit.MaskIris}}
	var tc TransitionCanvas
	tc.Blend(px, old, w, h, step)
	if mid := px[(18*w+32)*3]; mid != 200 {
		t.Errorf("the middle is %d, want the new picture's 200", mid)
	}
	if corner := px[0]; corner != 10 {
		t.Errorf("the corner is %d, want the old picture's 10", corner)
	}
}

func TestTransitionKindsStartOldAndEndNew(t *testing.T) {
	const w, h = 48, 30
	for _, kind := range []string{scenekit.TransitionMask, scenekit.TransitionPixelate, scenekit.TransitionRipple, scenekit.TransitionGlitch, scenekit.TransitionSlitscan} {
		full, err := TransitionOf(&scenekit.Transition{Kind: kind})
		if err != nil {
			t.Fatal(err)
		}
		step, err := TransitionStepOf(full)
		if err != nil {
			t.Fatal(err)
		}
		var tc TransitionCanvas
		for _, c := range []struct {
			at   float64
			want byte
		}{{0, 10}, {0.999, 200}} {
			step.Progress = c.at
			px, old := frameOf(w, h, 200), frameOf(w, h, 10)
			tc.Blend(px, old, w, h, step)
			// The middle row, away from a slit's glow at either end.
			if got := px[(h/2*w+w/2)*3]; got < c.want-3 || got > c.want+3 {
				t.Errorf("%s at %v: %d, want about %d", kind, c.at, got, c.want)
			}
		}
	}
}

func TestTransitionParseReadsAMaskShapeAndCount(t *testing.T) {
	tr, err := TransitionParse("mask:bars:12")
	if err != nil || tr.Mask == nil || tr.Mask.Shape != scenekit.MaskBars || tr.Mask.Count != 12 {
		t.Fatalf("%+v, %v", tr, err)
	}
	if _, err := TransitionParse("mask:blob"); err == nil {
		t.Error("an unknown shape was taken")
	}
	if _, err := TransitionParse("glitch"); err != nil {
		t.Error(err)
	}
}
