package canvasrack

import (
	"math"
	"slices"

	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/rackcanvas"
)

// Fingers on the canvas. One finger is the pointer, pressed with the left
// button. A second finger makes the two a pinch (glterm.PinchEvent): the
// panel zooms and scrolls under it, and the model's pane zooms the model.
// Once a pinch begins, its fingers are no pointer until they lift.

// TouchPhase is what a finger did.
type TouchPhase int

// The phases of a finger.
const (
	TouchDown TouchPhase = iota
	TouchMove
	TouchUp
)

// touchFinger is a finger on the canvas, in device pixels.
type touchFinger struct {
	id    int
	x, y  float32
	voids bool // part of a pinch, or down during one: no pointer
}

// touches are the fingers down, in the order they came.
type touches struct {
	fingers  []touchFinger
	pinching bool
}

// Touch hands the rack a finger's down, move or up at x, y device pixels.
// id tells fingers apart while they are down (a PointerEvent's pointerId).
// It does not wait, so it may be called from a browser's callback.
func (r *Rack) Touch(id int, phase TouchPhase, x, y float32) {
	r.touchMu.Lock()
	events := r.touch.step(id, phase, x, y)
	r.touchMu.Unlock()
	for _, e := range events {
		r.Event(e)
	}
}

// step is what a finger's phase sends the panel.
func (t *touches) step(id int, phase TouchPhase, x, y float32) []glterm.TabSurfaceEvent {
	k := slices.IndexFunc(t.fingers, func(f touchFinger) bool { return f.id == id })
	switch phase {
	case TouchDown:
		if k >= 0 {
			return nil
		}
		t.fingers = append(t.fingers, touchFinger{id: id, x: x, y: y, voids: t.pinching})
		switch {
		case len(t.fingers) == 1:
			return []glterm.TabSurfaceEvent{touchPointer(x, y, glterm.Press)}
		case len(t.fingers) == 2 && !t.pinching:
			t.pinching = true
			t.fingers[0].voids, t.fingers[1].voids = true, true
			return []glterm.TabSurfaceEvent{t.pinch(glterm.PinchStart)}
		}
		return nil
	case TouchMove:
		if k < 0 {
			return nil
		}
		t.fingers[k].x, t.fingers[k].y = x, y
		if t.pinching && k < 2 && len(t.fingers) >= 2 {
			return []glterm.TabSurfaceEvent{t.pinch(glterm.PinchMove)}
		}
		if !t.fingers[k].voids {
			return []glterm.TabSurfaceEvent{touchPointer(x, y, glterm.Move)}
		}
		return nil
	case TouchUp:
		if k < 0 {
			return nil
		}
		f := t.fingers[k]
		t.fingers = slices.Delete(t.fingers, k, k+1)
		if t.pinching && k < 2 {
			t.pinching = false
			// The fingers left stay off the pointer until they lift.
			for i := range t.fingers {
				t.fingers[i].voids = true
			}
			return []glterm.TabSurfaceEvent{{Kind: glterm.TabSurfacePinch, Pinch: glterm.PinchEvent{Phase: glterm.PinchEnd, X: x, Y: y}}}
		}
		if !f.voids {
			return []glterm.TabSurfaceEvent{touchPointer(x, y, glterm.Release)}
		}
	}
	return nil
}

// pinch is the first two fingers as a pinch event of phase.
func (t *touches) pinch(phase glterm.PinchPhase) glterm.TabSurfaceEvent {
	a, b := t.fingers[0], t.fingers[1]
	d := float32(math.Hypot(float64(a.x-b.x), float64(a.y-b.y)))
	return glterm.TabSurfaceEvent{Kind: glterm.TabSurfacePinch, Pinch: glterm.PinchEvent{
		Phase: phase, X: (a.x + b.x) / 2, Y: (a.y + b.y) / 2, Dist: d,
	}}
}

// touchPointer is one finger as the pointer, marked as one, the left button held.
func touchPointer(x, y float32, action glterm.Action) glterm.TabSurfaceEvent {
	return glterm.TabSurfaceEvent{Kind: glterm.TabSurfacePointer, Mouse: glterm.MouseEvent{
		X: x, Y: y, Button: glterm.ButtonLeft, Action: action, Mods: rackcanvas.ModFinger,
	}}
}
