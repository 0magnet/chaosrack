package rackcanvas

import (
	"image"
	"math"
	"testing"

	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// itemAt scrolls control id into view and is where it, an item of its cell, is.
func itemAt(t *testing.T, c *Canvas, id string, it *rackpic.Item) image.Point {
	t.Helper()
	cell, box := c.probePlace(id), c.surf.Picture.Ctls[id]
	if cell.Err != "" {
		t.Fatal(cell.Err)
	}
	return image.Pt(int(math.Round(cell.X+(it.X+it.W/2-box[0])*cell.Scale)), int(math.Round(cell.Y+(it.Y+it.H/2-box[1])*cell.Scale)))
}

// A selector's knob takes a turn, the wheel and the arrows as the page's does:
// a click on it is no step, and one on a name round it chooses that.
func TestASelectorsKnobIsThePages(t *testing.T) {
	c := canvasLookNew(t, true)
	i, ok := c.surf.Index("knob-style")
	if !ok {
		t.Fatal("no knob-style")
	}
	ctl := &c.surf.Controls[i]
	box := c.surf.Picture.Ctls[ctl.ID]
	k := -1
	for x := box[0]; x < box[0]+box[2] && k < 0; x += 4 {
		for y := box[1]; y < box[1]+box[3] && k < 0; y += 4 {
			k = c.pageKnobItem(x, y)
		}
	}
	if k < 0 {
		t.Fatal("knob-style has no knob")
	}
	knob := itemAt(t, c, ctl.ID, c.surf.Picture.Items[k])
	was := ctl.Value
	c.Pointer(glterm.MouseEvent{X: float32(knob.X), Y: float32(knob.Y), Action: glterm.Move})
	click(c, knob)
	if ctl.Value != was {
		t.Errorf("a click on the knob chose %s after %s", ctl.Value, was)
	}
	c.Pointer(glterm.MouseEvent{X: float32(knob.X), Y: float32(knob.Y), Button: glterm.WheelDown, Action: glterm.Press})
	if ctl.Value == was {
		t.Errorf("a notch left it at %s", ctl.Value)
	}
	down := ctl.Value
	c.Key(glterm.KeyEvent{Key: glterm.KeyUp})
	if ctl.Value != was {
		t.Errorf("the up arrow went from %s to %s, not back to %s", down, ctl.Value, was)
	}
	for _, it := range c.surf.Picture.Items {
		if it != nil && it.Text == "gold" && it.X >= box[0] && it.X <= box[0]+box[2] && it.Y >= box[1] && it.Y <= box[1]+box[3] {
			click(c, itemAt(t, c, ctl.ID, it))
			if ctl.Value != "gold" {
				t.Errorf("a click on gold chose %s", ctl.Value)
			}
			return
		}
	}
	t.Error("no gold round the knob")
}

// A fine notch is a tenth of a step, and a whole one after it keeps the trim.
func TestAFineNotchIsKept(t *testing.T) {
	c := canvasLookNew(t, true)
	for i := range c.surf.Controls {
		ctl := &c.surf.Controls[i]
		if !ctl.PUnit || ctl.IsSelect || ctl.Max <= ctl.Min || ctl.Step != 0.1 || !c.knobHand(ctl).FineCap {
			continue
		}
		k := c.knobHand(ctl)
		from, textOf := k.Lo+1, k.Text
		c.set(i, textOf(from))
		c.knobNudge(i, 1, true)
		c.knobNudge(i, 1, false)
		if got, want := ctl.Value, textOf(from+0.11); got != want {
			t.Errorf("%s from %v: %s, want %s", ctl.ID, from, got, want)
		}
		return
	}
	t.Skip("no knob of a tenth's step with a fine cap on the panel")
}

// A press in a knob's cell beside its body turns nothing, as on the page.
func TestAPressBesideAKnobTurnsNothing(t *testing.T) {
	c := canvasLookNew(t, true)
	for i := range c.surf.Controls {
		ctl := &c.surf.Controls[i]
		if !ctl.PUnit || ctl.IsSelect || ctl.Max <= ctl.Min {
			continue
		}
		k := c.knobHand(ctl)
		c.set(i, k.Text((ctl.Min+ctl.Max)/2))
		was, cell := ctl.Value, c.probePlace(ctl.ID)
		if cell.Err != "" {
			t.Fatal(cell.Err)
		}
		x, y := math.Round(cell.X+2), math.Round(cell.Y+c.surf.Picture.Ctls[ctl.ID][3]/2*cell.Scale)
		if !c.pageKnobBeside(ctl, x, y) {
			t.Fatalf("%s: its cell's edge is not beside its knob", ctl.ID)
		}
		at := glterm.MouseEvent{X: float32(x), Y: float32(y), Action: glterm.Move}
		c.Pointer(at)
		at.Button, at.Action = glterm.ButtonLeft, glterm.Press
		c.Pointer(at)
		at.X, at.Y, at.Action = at.X+40, at.Y-40, glterm.Move
		c.Pointer(at)
		at.Action = glterm.Release
		c.Pointer(at)
		if ctl.Value != was {
			t.Errorf("%s went from %s to %s", ctl.ID, was, ctl.Value)
		}
		return
	}
	t.Error("no knob")
}
