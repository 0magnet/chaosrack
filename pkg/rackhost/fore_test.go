package rackhost

import (
	"image"
	"testing"

	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

// foreFrame is a torus recorded at fore in a pane w by h beside a panel that takes
// panel more pixels at its right.
func foreFrame(t *testing.T, fore string, panel int, sets ...string) *sceneframe.Frame {
	t.Helper()
	const w, h = 200, 160
	r := newRack(t)
	set(t, r, append([]string{"auto-rotate", "0", "pause-sw", "1", r.selector, "torus", "model-fore", fore}, sets...)...)
	f, err := r.SceneFrameAmong(w, h, image.Rect(0, 0, w+panel, h))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// linesOf counts what f's cells draw of the model, as lines or as the GPU's own.
func linesOf(f *sceneframe.Frame) int {
	n := 0
	for i := range f.Cells {
		n += len(f.Cells[i].Lines.Segments) + len(f.Cells[i].Lines.Models)
	}
	return n
}

// At the knob's far end, and with nothing between the two parts, the model is one.
func TestForeWithNothingToDivideLeavesTheModelWhole(t *testing.T) {
	for _, f := range []*sceneframe.Frame{foreFrame(t, "-1", 100), foreFrame(t, "0", 0), foreFrame(t, "1", 0)} {
		if f.Front != nil || f.FrontOver {
			t.Errorf("a front of %v", f.Front.Size)
		}
	}
}

// Between its ends the knob leaves part of the model behind the panel and has the
// rest in a front that reaches over the panel.
func TestForeDividesTheModelAtThePanel(t *testing.T) {
	f := foreFrame(t, "0", 100)
	if f.Front == nil || f.Front.Size != image.Pt(300, 160) || f.FrontAt != (image.Point{}) || !f.FrontOver {
		t.Fatalf("front %+v over %v", f.Front, f.FrontOver)
	}
	if linesOf(f) == 0 || linesOf(f.Front) == 0 {
		t.Errorf("%d behind and %d before", linesOf(f), linesOf(f.Front))
	}
	if f.Front.Backdrop != nil || f.Front.Water != nil {
		t.Error("the front has what is behind the model")
	}
	all := foreFrame(t, "1", 100)
	if all.Front == nil || all.FrontOver || linesOf(all.Front) != linesOf(all) {
		t.Errorf("the near end has %+v in front", all.Front)
	}
}

// Under water the knob is how much of the model stands out of it, with a panel or not.
func TestForeBringsTheModelOutOfTheWater(t *testing.T) {
	half := foreFrame(t, "0", 0, "bg-visual", "water")
	if half.Front == nil || !half.FrontOver || linesOf(half) == 0 || half.Water == nil {
		t.Errorf("half out of the water is %+v", half)
	}
	out := foreFrame(t, "1", 0, "bg-visual", "water")
	if out.Front == nil || !out.FrontOver || linesOf(out) != 0 {
		t.Errorf("out of the water leaves %d lines in it", linesOf(out))
	}
}

// A model turning through the water makes waves and bubbles there, on the GPU's frame and
// in the CPU's picture, and is mirrored in it.
func TestTheModelMovesTheWaterItStandsIn(t *testing.T) {
	r := newRack(t)
	set(t, r, r.selector, "torus", "bg-visual", "water", "model-fore", "0", "water-foam", "100", "rotation-controls-y", "1")
	var f *sceneframe.Frame
	for range 12 {
		f = gpuFrame(t, r, 160, 120)
	}
	if f.Water == nil || f.Water.Mirror <= 0 || f.Water.MirrorScale <= 0 || f.Water.MirrorScale >= 1 {
		t.Fatalf("nothing is mirrored: %+v", f.Water)
	}
	if len(f.Water.Foam) == 0 {
		t.Error("no bubbles came up")
	}
	level := 0
	for _, h := range f.Water.Heights {
		if h == 0 {
			level++
		}
	}
	if level == len(f.Water.Heights) {
		t.Error("the water is flat")
	}
	if m, err := r.Scene(160, 120, 1); err != nil || m == nil {
		t.Errorf("no picture: %v", err)
	}
	set(t, r, "model-fore", "-1")
	if f = gpuFrame(t, r, 160, 120); f.Water.Mirror != 0 {
		t.Error("a model under the water is mirrored in it")
	}
}
