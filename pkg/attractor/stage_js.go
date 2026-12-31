//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/go-gl/mathgl/mgl32"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/glctx"
)

// The stage: the part of the window the docked panel leaves uncovered, which
// is where the model is drawn. The canvas is the whole window and the panel
// lies over it, 85% opaque, so a model centered on the canvas was centered
// behind the panel's top edge: at power-up the drawer covers the bottom 560
// pixels and a first visit saw the top half of a globe. The projection now
// fits the model to the stage and centers it there (stageProjection), and
// a Grid lays its cells out in it (viewRects). Backdrops still fill the
// window, behind the panel as before.
//
// Fractions of the window, so a resize that keeps the dock where it is keeps
// the stage too; the whole window while the panel floats, is hidden, or is
// docked in a host's footer.
var stage = struct{ x0, y0, x1, y1 float64 }{0, 0, 1, 1}

// panelCtx is the live collection of the panels terminal windows hold.
var panelCtx js.Value

// measureStage reads where the panel is and makes the stage the rest of the
// window, then gives the trace program the projection for it.
func measureStage() {
	x0, y0, x1, y1 := 0.0, 0.0, 1.0, 1.0
	if left, top, right, bottom, ok := panelCover(); ok {
		// A phone has the row of keys a terminal lacks there under the panel.
		const edge, keyRow, across = 0.02, 0.1, 0.9
		switch {
		case right-left >= across && bottom >= 1-keyRow && top > edge:
			y1 = top // along the bottom
		case right-left >= across && top <= edge && bottom < 1:
			y0 = bottom // along the top
		case bottom-top >= across && left <= edge && right < 1:
			x0 = right // down the left
		case bottom-top >= across && right >= 1-edge && left > 0:
			x1 = left // down the right
		}
	}
	// A drawer pulled over nearly everything leaves too little to draw in:
	// the model goes back to the window then, behind the panel.
	if x1-x0 < 0.15 || y1-y0 < 0.15 {
		x0, y0, x1, y1 = 0, 0, 1, 1
	}
	if stage.x0 == x0 && stage.y0 == y0 && stage.x1 == x1 && stage.y1 == y1 {
		return
	}
	stage.x0, stage.y0, stage.x1, stage.y1 = x0, y0, x1, y1
	// For the picture script's screenshots and snaps (pkg/rackpic collect.js).
	js.Global().Set("__chaosStage", []any{x0, y0, x1, y1})
	if gpu.ready {
		setupMatrices()
	}
}

// stageBox is where the stage is on the page, in CSS pixels.
func stageBox() (x, y, w, h float64, ok bool) {
	if !glctx.Canvas.Truthy() {
		return 0, 0, 0, 0, false
	}
	r := glctx.Canvas.Call("getBoundingClientRect")
	w, h = r.Get("width").Float(), r.Get("height").Float()
	return r.Get("left").Float() + stage.x0*w, r.Get("top").Float() + stage.y0*h, (stage.x1 - stage.x0) * w, (stage.y1 - stage.y0) * h, true
}

// panelCover is the part of the window the panel covers, as fractions of it:
// the panel on screen (the page's own, docked, or the one a terminal's window
// holds, .cp-ctx) with the frames around it, out to the first one that is
// the whole window, and clipped to the window. The panel kept off screen
// while the terminal's window has the rack is not it. ok is false when no
// panel is on screen.
//
// The panels are found by id and by a live collection of the class, which
// the page keeps current. querySelectorAll("#controls-panel, .cp-ctx") walked
// all twenty-five thousand nodes for them: 6.5 ms, twice a second. Only one
// of them is on screen at a time, so the order they are looked at in does
// not change the answer.
func panelCover() (left, top, right, bottom float64, ok bool) {
	w, h := winW(), winH()
	if panelCtx.IsUndefined() {
		panelCtx = dom.Doc.Call("getElementsByClassName", "cp-ctx")
	}
	n := panelCtx.Length()
	for i := -1; i < n; i++ {
		var el js.Value
		if i < 0 {
			if el = dom.Doc.Call("getElementById", "controls-panel"); el.IsNull() {
				continue
			}
		} else {
			el = panelCtx.Index(i)
		}
		// The box it is seen through: a phone's rack is laid out in a panel of
		// no height, and moved and scaled in that box.
		seen := scrollBox(el)
		r := seen.Call("getBoundingClientRect")
		if r.Get("right").Float() <= 0 || r.Get("left").Float() >= w || r.Get("width").Float() == 0 || r.Get("height").Float() == 0 {
			continue
		}
		l, t, rt, b := w, h, 0.0, 0.0
		for e := seen; e.Truthy() && !e.Equal(dom.Body); e = e.Get("parentElement") {
			// Clipped to the window first: the panel's own box is as tall as
			// everything it scrolls.
			r := e.Call("getBoundingClientRect")
			cl, ct := max(r.Get("left").Float(), 0), max(r.Get("top").Float(), 0)
			cr, cb := min(r.Get("right").Float(), w), min(r.Get("bottom").Float(), h)
			if cr-cl >= 0.9*w && cb-ct >= 0.9*h {
				break
			}
			l, t = min(l, cl), min(t, ct)
			rt, b = max(rt, cr), max(b, cb)
		}
		if rt <= l || b <= t {
			continue
		}
		return l / w, t / h, rt / w, b / h, true
	}
	return 0, 0, 0, 0, false
}

// wireStage measures the stage now, on a resize, and twice a second: the
// panel moves and resizes by more hands than one (the page's DOCK buttons and
// drag bar, a terminal laying its window out again) and measuring is cheaper
// than following each of them.
func wireStage() {
	measureStage()
	dom.On(js.Global(), "resize", func(js.Value, []js.Value) any {
		measureStage()
		return nil
	})
	js.Global().Call("setInterval", dom.FuncOf(func(js.Value, []js.Value) any {
		quietNoteStep(30)
		measureStage()
		return nil
	}), 500)
}

// stageProjection is the projection for the whole canvas, w by h pixels: the
// 45° camera on the stage's shape, carried from the middle of the canvas to
// the middle of the stage and scaled to its size. Clip space is the canvas,
// so the carry and the scale act after the perspective, on clip coordinates.
func stageProjection(w, h int) mgl32.Mat4 {
	sx, sy := float32(stage.x1-stage.x0), float32(stage.y1-stage.y0)
	aspect := float32(w) * sx / (float32(max(h, 1)) * sy)
	p := mgl32.Perspective(mgl32.DegToRad(45.0), aspect, 1, farPlane)
	if sx == 1 && sy == 1 {
		return p
	}
	cx := float32(stage.x0+stage.x1) - 1
	cy := 1 - float32(stage.y0+stage.y1)
	return mgl32.Translate3D(cx, cy, 0).Mul4(mgl32.Scale3D(sx, sy, 1)).Mul4(p)
}

// stageRect is the stage in GL's pixels: x, y from the bottom, width, height.
func stageRect(w, h int) [4]int {
	x := int(stage.x0 * float64(w))
	y := int((1 - stage.y1) * float64(h))
	return [4]int{x, y, max(int(stage.x1*float64(w))-x, 1), max(int((1-stage.y0)*float64(h))-y, 1)}
}

// stageOn is the stage on a canvas cw by ch pixels, from its top left: the
// part a picture of the model takes, the monitors' and a recording's when no
// region was chosen. Taken whole, it was mostly the panel's shadow.
func stageOn(cw, ch float64) (x, y, w, h float64) {
	return stage.x0 * cw, stage.y0 * ch, (stage.x1 - stage.x0) * cw, (stage.y1 - stage.y0) * ch
}

// scrollBox is el or the nearest frame around it that scrolls: the box the
// panel is seen through. The panel's contents are as tall as all its bays, so
// scrolled down their box starts above the window, and measured from there it
// read as filling the window: the stage went to the whole window and the model
// jumped in size with every scroll of the panel.
func scrollBox(el js.Value) js.Value {
	cs := js.Global().Get("getComputedStyle")
	for e := el; e.Truthy() && !e.Equal(dom.Body); e = e.Get("parentElement") {
		switch cs.Invoke(e).Get("overflowY").String() {
		case "auto", "scroll":
			return e
		}
	}
	return el
}

// stageAspect is the stage's width over its height on a canvas w by h, the
// shape of the picture the camera's 45° field fills: what the room the
// Turtle's body falls in is as wide as, and what the pan knobs move across.
func stageAspect(w, h int) float32 {
	if w <= 0 || h <= 0 {
		return 1.6
	}
	return float32(w) * float32(stage.x1-stage.x0) / (float32(h) * float32(stage.y1-stage.y0))
}

// cameraProjection is the camera alone: the 45° field on the stage's shape,
// without the carry and the scale that put it on the stage. For what the
// camera sees rather than where on the canvas it is drawn — the beam's
// camera frame is sound, and moved and shrunk with the picture it was quieter
// and off center.
func cameraProjection(w, h int) mgl32.Mat4 {
	return mgl32.Perspective(mgl32.DegToRad(45.0), stageAspect(w, h), 1, farPlane)
}

// stageClip is the stage in clip space: its width and height as fractions of
// the canvas's, and its center. A flat display drawn in clip coordinates (the
// analyzers, the XY scope) scales by the first two and moves by the others to
// stand where the models do.
func stageClip() (sx, sy, cx, cy float32) {
	return float32(stage.x1 - stage.x0), float32(stage.y1 - stage.y0),
		float32(stage.x0+stage.x1) - 1, 1 - float32(stage.y0+stage.y1)
}
