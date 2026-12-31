package rackcanvas

import (
	"image"

	"github.com/0magnet/progterm/glterm"
)

// SceneActor is a rack whose model a hand turns and zooms, as the page's
// canvas is: a drag turns it, the wheel zooms it. *rackhost.Rack is one.
type SceneActor interface {
	// SceneAct does kind ("down", "move", "up", "up-shift" and "move-shift"
	// for those with Shift held, "pan-begin" and "pan" for two fingers, or "wheel") at x, y of a w by h scene, in CSS pixels; delta
	// is the wheel's, positive down.
	SceneAct(w, h int, shape, x, y float64, kind string, delta float64) error
}

// shiftedKind is kind as SceneAct has it with mods held.
func shiftedKind(kind string, mods glterm.Mods) string {
	if mods&glterm.Shift != 0 {
		return kind + "-shift"
	}
	return kind
}

// SceneHoverer is a SceneActor that shows what a press on its model would take.
type SceneHoverer interface {
	SceneHover(w, h int, x, y float64)
}

// wheelNotch is a notch of the wheel in the page's pixels, as a browser
// reports a mouse's.
const wheelNotch = 100

// dragTurning reports whether a press holds a control and turns it.
func (c *Canvas) dragTurning() bool {
	return c.drag.active && !c.drag.pan && !c.drag.scene && !c.drag.step && !c.drag.rack
}

// onScene reports whether x, y of the image is on the model's pane.
func (c *Canvas) onScene(x, y float64) bool {
	p := image.Pt(int(x), int(y))
	return c.sceneOn && c.sceneActor != nil && p.In(c.scenePane) && !p.In(c.panelCover)
}

// sceneAct passes a hand on the pane to the rack, in the pane's CSS pixels.
func (c *Canvas) sceneAct(x, y float64, kind string, delta float64) {
	if c.sceneActor == nil {
		return
	}
	w, h, sx, sy := c.sceneAt(x, y)
	if err := c.sceneActor.SceneAct(w, h, 1, sx, sy, kind, delta); err != nil {
		c.errText = err.Error()
	}
}

// sceneAt is the size of the pane and where x, y is on it, in CSS pixels.
func (c *Canvas) sceneAt(x, y float64) (w, h int, sx, sy float64) {
	k := c.baseScale
	if k <= 0 {
		k = 1
	}
	r := c.scenePane
	w, h = int(float64(r.Dx())/k), int(float64(r.Dy())/k)
	return w, h, (x - float64(r.Min.X)) / k, (y - float64(r.Min.Y)) / k
}
