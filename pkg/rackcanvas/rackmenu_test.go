package rackcanvas

import (
	"image"
	"testing"
	"time"

	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlsurface"
	"github.com/0magnet/chaosrack/pkg/rackhost"
)

// sceneMenuBench is a rack in the window with the model over it.
func sceneMenuBench(t *testing.T, link string) *editorBench {
	t.Helper()
	r, err := rackhost.New()
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := r.LinkLoad(link, false); err != nil {
		t.Fatal(err)
	}
	surf, err := controlsurface.New(r)
	if err != nil {
		t.Fatal(err)
	}
	b := &editorBench{t, New(surf, true), r}
	b.draw()
	return b
}

func (b *editorBench) layer() string {
	for _, l := range b.r.SceneLayers() {
		if l.On {
			return l.Layer
		}
	}
	return ""
}

// The right button on the model has its layers, and the one chosen has the knobs.
func TestTheModelsMenuChoosesTheLayer(t *testing.T) {
	b := sceneMenuBench(t, "#videocube&ivm=globe")
	at := b.c.scenePane.Min.Add(b.c.scenePane.Size().Div(2))
	b.click(at, glterm.ButtonRight)
	if b.c.menu == nil || len(b.c.menu.entries) != 4 {
		t.Fatalf("the menu of the model is %+v", b.c.menu)
	}
	b.keep("modelmenu.png")
	b.press(menuLayer, attractor.InsideLayerInner)
	if got := b.layer(); got != attractor.InsideLayerInner || b.c.menu != nil {
		t.Errorf("the hand has layer %q", got)
	}

	b = sceneMenuBench(t, "#lorenz")
	b.click(at, glterm.ButtonRight)
	if b.c.menu == nil || len(b.c.menu.entries) != 1 {
		t.Errorf("a model with nothing inside has the menu %+v", b.c.menu)
	}
}

// A finger that rests on a model gets the menu only where there is a layer to choose, and
// has to lift before it can choose one.
func TestARestingFingerOpensTheModelsMenu(t *testing.T) {
	for link, opens := range map[string]bool{"#videocube&ivm=globe": true, "#lorenz": false} {
		b := sceneMenuBench(t, link)
		now := time.Unix(1000, 0)
		b.c.now = func() time.Time { return now }
		at := b.c.scenePane.Min.Add(b.c.scenePane.Size().Div(2))
		touch := func(p image.Point, a glterm.Action) {
			b.c.Pointer(glterm.MouseEvent{X: float32(p.X), Y: float32(p.Y), Button: glterm.ButtonLeft, Action: a, Mods: ModFinger})
			b.draw()
		}
		touch(at, glterm.Press)
		touch(at.Add(image.Pt(30, 0)), glterm.Move)
		now = now.Add(menuHold + time.Millisecond)
		b.draw()
		if b.c.menu != nil {
			t.Errorf("%s: a finger that turns the model opens the menu", link)
		}
		touch(at, glterm.Release)
		touch(at, glterm.Press)
		now = now.Add(menuHold + time.Millisecond)
		b.draw()
		if got := b.c.menu != nil; got != opens {
			t.Errorf("%s: a finger that rests opens the menu: %v", link, got)
		}
		was := b.layer()
		touch(at, glterm.Release)
		if got := b.layer(); got != was {
			t.Errorf("%s: lifting it chose layer %q", link, got)
		}
	}
}
