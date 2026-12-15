package rackcanvas

import (
	"image"
	"testing"

	"github.com/0magnet/chaosrack/pkg/racktui"
)

// chromeFixed is a chrome whose areas are fixed, and which counts what it
// was told.
type chromeFixed struct {
	scene, panel image.Rectangle
	equations    [][]EquationLine
}

func (f *chromeFixed) Areas(image.Point) (image.Rectangle, image.Rectangle) { return f.scene, f.panel }
func (f *chromeFixed) Events() <-chan ChromeEvent                           { return nil }
func (f *chromeFixed) InfoShow(racktui.ManualPage)                          {}
func (f *chromeFixed) InfoHide()                                            {}
func (f *chromeFixed) EquationShow(l []EquationLine)                        { f.equations = append(f.equations, l) }
func (f *chromeFixed) EquationHide()                                        {}
func (f *chromeFixed) PhoneSet(float64)                                     {}
func (f *chromeFixed) TipShow(Tip)                                          {}
func (f *chromeFixed) Close()                                               {}

// The chrome's panel area holds the rack, fitted to its width, and the
// model is drawn round a floating panel, not under it.
func TestChromeAreasPlaceTheRack(t *testing.T) {
	c := canvasLookNew(t, true)
	c.sceneOn = true
	f := &chromeFixed{scene: image.Rect(0, 0, 900, 700), panel: image.Rect(100, 300, 700, 650)}
	c.chrome = f
	c.Draw(image.Pt(900, 700), 1)
	if !c.panelCover.Eq(f.panel) || !c.rack.In(f.panel) || c.scenePane != f.scene {
		t.Fatalf("panel %v rack %v scene %v", c.panelCover, c.rack, c.scenePane)
	}
	if w := float64(c.surf.Picture.W) * c.scale; w > float64(f.panel.Dx()) {
		t.Errorf("the rack is %v wide in a %v panel", w, f.panel.Dx())
	}
	if c.onScene(400, 400) || !c.onScene(50, 50) {
		t.Error("a press on the panel went to the model, or one beside it did not")
	}
	f.panel = image.Rectangle{}
	c.Draw(image.Pt(900, 700), 1)
	if !c.rack.Empty() {
		t.Errorf("a minimized panel left the rack at %v", c.rack)
	}
}
