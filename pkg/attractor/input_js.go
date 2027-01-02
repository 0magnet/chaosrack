//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"strconv"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/glctx"
)

// Model-input wiring: the document-level drag-rotate gesture (mouse + touch,
// with native image-drag / text-selection suppression while rotating), the
// canvas wheel zoom, and the wheel-on-control bindings. Extracted from Run()
// verbatim — every referenced name is package state.

// interactiveDragTarget reports whether the target of a press is something the user is
// clicking deliberately (a button, a link, an input, the controls panel itself), so that
// the press is not to start a drag of the model.
func interactiveDragTarget(target js.Value) bool {
	if !target.Truthy() {
		return false
	}
	if closest := target.Get("closest"); closest.Type() == js.TypeFunction {
		// A module's header is dragged to move the module.
		if target.Call("closest", "a, button, input, label, select, textarea, [data-no-drag], .sect-hdr, #rack-editor, .rack-menu").Truthy() {
			return true
		}
		// The manual is a page to read: a press on it selects its text, and
		// one in a window of its modules works them. Only the model's own
		// window turns the model.
		if target.Call("closest", "#rack-manual, .mwin-body:not(.mwin-model)").Truthy() {
			return true
		}
		// A terminal's cells are the terminal's: a press there is the
		// program's in it, and its own drag, not the model's. Except where
		// the page's own element is laid over them and given the mouse
		// (websh's page placements): the model's canvas, in the
		// instrument's cells, turns the model.
		if target.Call("closest", ".xterm").Truthy() && !target.Call("closest", "[data-websh-page]").Truthy() {
			return true
		}
		// The rest of the rack is its surface, and with the model drawn in
		// front of it (the Fore knob anywhere but its far end, and the
		// panel not raised back over it) that surface is behind the
		// model: pressing there is pressing on the model, and turns it.
		// The front canvas lets every press through to the rack so the
		// controls under it still work, which is why this has to be
		// decided here rather than by what is on top.
		if splitFrac > -1+splitEpsilon && !dom.Body.Get("classList").Call("contains", "panel-raised").Bool() {
			return false
		}
		return target.Call("closest", ":is(#controls-panel,.cp-ctx)").Truthy()
	}
	return false
}

// wireModelInput binds drag-rotation and wheel zoom.
func wireModelInput() {
	// Scope Pong: dragging on the game screen drives the paddles (side by
	// pointer half), not the camera — mouse on desktop, finger(s) on touch.
	pongPointer := false

	// Event: mouse drag rotation. Bound to document (not canvasEl) so
	// rotation still works when the host page paints other elements
	// (e.g. magnetosphere.net's SVG logo) above the canvas. The target
	// filter above lets clicks on links/buttons/inputs through.
	dom.On(dom.Doc, "mousedown", func(this js.Value, args []js.Value) any {
		e := args[0]
		if interactiveDragTarget(e.Get("target")) {
			return nil
		}
		// TURNING THE MODEL MUST NOT TAKE THE KEYBOARD AWAY FROM IT.
		//
		// A mousedown's default action moves focus to the nearest focusable
		// thing under the pointer, and for the canvas that is the body. So
		// rotating a terminal — the ordinary way to look at it from another
		// angle — silently blurred the textarea it types into, and every
		// keystroke after that went to the body and was dropped. It looked
		// exactly like the terminal had frozen: the model kept drawing, the
		// prompt kept blinking, and nothing anyone typed arrived. Normalize did
		// not fix it because Normalize resets the POSE, and what was lost was
		// the focus.
		//
		// Measured: after one drag, document.activeElement was BODY, and the
		// terminal's own canvas stopped changing on input while the same test
		// before the drag showed it changing.
		//
		// Only when the model actually holds the keyboard, so nothing else
		// about a drag changes.
		if ta := modelKeyboardTarget(); ta.Truthy() && dom.Doc.Get("activeElement").Equal(ta) {
			e.Call("preventDefault")
		}
		if run.selectedMode == "pong" {
			pongPointer = true
			pong.pointerPaddle(e.Get("clientX").Float(), e.Get("clientY").Float())
			return nil
		}
		if shd.pointerPress(e.Get("clientX").Float(), e.Get("clientY").Float()) {
			return nil
		}
		if pressTakesFigure(e.Get("clientX").Float(), e.Get("clientY").Float()) {
			return nil
		}
		gridPressBegin(e.Get("clientX").Float(), e.Get("clientY").Float()) // a click on a Grid cell (gridpoint_js.go)
		facePress.begin(e.Get("clientX").Float(), e.Get("clientY").Float())
		dragging = true
		beginDrag(e.Get("clientX").Float(), e.Get("clientY").Float())
		return nil
	})
	dom.On(js.Global(), "mousemove", func(this js.Value, args []js.Value) any {
		e := args[0]
		gridPressMove(e.Get("clientX").Float(), e.Get("clientY").Float())
		if pongPointer {
			if e.Get("buttons").Float() == 0 {
				pongPointer = false
				return nil
			}
			pong.pointerPaddle(e.Get("clientX").Float(), e.Get("clientY").Float())
			return nil
		}
		if shd.pointerDrag(e.Get("clientX").Float(), e.Get("clientY").Float(), e.Get("buttons").Float() != 0) {
			return nil
		}
		if figureHeldMoved(e, e.Get("buttons").Float() != 0) {
			return nil
		}
		if !dragging {
			hoverFigure(e.Get("clientX").Float(), e.Get("clientY").Float())
			return nil
		}
		// Self-heal a missed mouseup (a native drag or an off-window release
		// eats it): no buttons held ⇒ the drag is over, stop rotating.
		if e.Get("buttons").Float() == 0 {
			dragging = false
			return nil
		}
		dragMove(e.Get("clientX").Float(), e.Get("clientY").Float(), e.Get("shiftKey").Truthy())
		return nil
	})
	dom.On(js.Global(), "mouseup", func(this js.Value, args []js.Value) any {
		e := args[0]
		gridPressEnd(e.Get("clientX").Float(), e.Get("clientY").Float(), e.Get("shiftKey").Truthy(), e.Get("detail").Int())
		facePress.end(e.Get("clientX").Float(), e.Get("clientY").Float())
		dragging = false
		pongPointer = false
		shd.pointerRelease()
		grab.grabEnd()
		beadHand.letGo()
		playHand.letGo()
		grab.spinEnd()
		grab.tiltEnd()
		return nil
	})
	wireModelDragNative()

	// Event: touch drag rotation + two-finger pinch zoom. Same doc-binding
	// rationale as mouse. Do NOT preventDefault here unconditionally — that
	// breaks tap+drag on host-page links/buttons. Only preventDefault when
	// we're actually starting a gesture (target isn't interactive).
	fingers := modelFingers{}
	pinching = false
	pinchDist := 0.0
	touchDist := func(touches js.Value) float64 {
		a, b := touches.Index(0), touches.Index(1)
		dx := a.Get("clientX").Float() - b.Get("clientX").Float()
		dy := a.Get("clientY").Float() - b.Get("clientY").Float()
		return dx*dx + dy*dy // squared is fine — only ratios of change matter
	}
	touchMiddle := func(touches js.Value) (x, y float64) {
		a, b := touches.Index(0), touches.Index(1)
		return (a.Get("clientX").Float() + b.Get("clientX").Float()) / 2, (a.Get("clientY").Float() + b.Get("clientY").Float()) / 2
	}
	dom.On(dom.Doc, "touchstart", func(this js.Value, args []js.Value) any {
		e := args[0]
		if interactiveDragTarget(e.Get("target")) {
			return nil
		}
		e.Call("preventDefault")
		fingers.land(e)
		touches := fingers.of(e)
		if run.selectedMode == "pong" {
			// Every finger drives the paddle on its side — two players on
			// one phone works.
			for i := range touches.Get("length").Int() {
				t := touches.Index(i)
				pong.pointerPaddle(t.Get("clientX").Float(), t.Get("clientY").Float())
			}
			return nil
		}
		if touches.Get("length").Int() >= 2 {
			dragging = false
			facePress.down = false
			pinching = true
			pinchDist = touchDist(touches)
			insides.handBegin(touchMiddle(touches))
			return nil
		}
		t := touches.Index(0)
		if shd.pointerPress(t.Get("clientX").Float(), t.Get("clientY").Float()) {
			return nil
		}
		// One finger on the figure moves the figure, off it turns the view —
		// the same rule the mouse follows, so the two read the same way.
		if pressTakesFigure(t.Get("clientX").Float(), t.Get("clientY").Float()) {
			return nil
		}
		facePress.begin(t.Get("clientX").Float(), t.Get("clientY").Float())
		dragging = true
		beginDrag(t.Get("clientX").Float(), t.Get("clientY").Float())
		return nil
	})
	dom.On(dom.Doc, "touchmove", func(this js.Value, args []js.Value) any {
		e := args[0]
		touches := fingers.of(e)
		if touches.Length() == 0 {
			return nil
		}
		if run.selectedMode == "pong" && !interactiveDragTarget(e.Get("target")) {
			e.Call("preventDefault")
			for i := range touches.Get("length").Int() {
				t := touches.Index(i)
				pong.pointerPaddle(t.Get("clientX").Float(), t.Get("clientY").Float())
			}
			return nil
		}
		if pinching && touches.Get("length").Int() >= 2 {
			e.Call("preventDefault")
			d := touchDist(touches)
			x, y := touchMiddle(touches)
			insides.handMove(x, y, true)
			if pinchDist > 0 {
				// Spread → zoom in. Log-ratio keeps the gesture scale-free.
				applyZoomDelta(float32(-8 * (d/pinchDist - 1)))
			}
			pinchDist = d
			return nil
		}
		if figureHeldMoved(touches.Index(0), touches.Get("length").Int() > 0) {
			e.Call("preventDefault")
			return nil
		}
		if shd.pointerDragTouch(touches) {
			e.Call("preventDefault")
			return nil
		}
		if !dragging {
			return nil
		}
		e.Call("preventDefault")
		t := touches.Index(0)
		dragMove(t.Get("clientX").Float(), t.Get("clientY").Float(), false)
		return nil
	})
	lifted := func(this js.Value, args []js.Value) any {
		if !fingers.lift(args[0]) {
			return nil
		}
		if len(fingers) < 2 {
			pinching = false
		}
		if last := args[0].Get("changedTouches"); len(fingers) == 0 && last.Length() > 0 {
			facePress.end(last.Index(0).Get("clientX").Float(), last.Index(0).Get("clientY").Float())
		}
		if len(fingers) == 0 {
			grab.grabEnd() // last finger up: let go of the figure
			beadHand.letGo()
			playHand.letGo()
			shd.pointerRelease()
		}
		dragging = false
		return nil
	}
	dom.On(dom.Doc, "touchend", lifted)
	dom.On(dom.Doc, "touchcancel", lifted)

	wireModelWheel()
}

// wireModelWheel zooms the camera with the wheel over the canvas.
func wireModelWheel() {
	// Event: scroll wheel zoom.
	//
	// A host that names ZoomTargetSelector gets a document-level binding instead
	// (see wireHostWheel): on a page where the canvas is pointer-events:none so
	// links stay clickable, the canvas never receives a wheel event and this
	// binding can never fire.
	if wireHostWheel() {
		return
	}
	dom.On(glctx.Canvas, "wheel", func(this js.Value, args []js.Value) any {
		e := args[0]
		if ctrlWheelIsTerminalZoom(e) {
			return nil // the terminal on the quad is zooming its own cell
		}
		e.Call("preventDefault")
		// deltaY is ~100–130 per mouse notch; keep the per-notch zoom step
		// small (~2–3) while still scaling gently on fine trackpads.
		applyZoomDelta(float32(e.Get("deltaY").Float()) * 0.02)
		return nil
	})
}

// wireModelDragNative stops the browser dragging or selecting what is under
// a drag that turns the model.
func wireModelDragNative() {
	// While rotating, kill the browser's native behaviors that hijack the
	// gesture on host pages: dragging an <img>/SVG (magnetosphere.net's logo
	// lifts "in hand" and eats every event until release) and text selection.
	for _, ev := range []string{"dragstart", "selectstart"} {
		dom.On(dom.Doc, ev, func(this js.Value, args []js.Value) any {
			if dragging {
				args[0].Call("preventDefault")
			}
			return nil
		})
	}
}

// applyZoomDelta nudges the camera-zoom control by -delta (wheel notches
// and pinch spread both funnel here), clamped to the slider range, firing
// 'input' so the zoom knob pointer + numeric box track the gesture.
//
// The control holds whole steps of zoomStep and snaps whatever it is given to
// one, and this rounded to a whole unit besides. A notch moves about 2 and got
// through; a trackpad or a pinch sends a stream of deltas near 0.1, each of
// which was rounded back to where it started, so scrolling on one moved
// nothing however long it went on. What a step leaves over is carried to the
// next.
func applyZoomDelta(delta float32) {
	if insides.handZoom(float64(delta)) {
		return
	}
	zoomCarry += delta
	steps := float32(math.Trunc(float64(zoomCarry / zoomStep)))
	if steps == 0 {
		return
	}
	zoomCarry -= steps * zoomStep
	zoomVal := float32(js.Global().Get("parseFloat").Invoke(camPanel.cameraControl.Get("value")).Float())
	zoomVal -= steps * zoomStep
	if zoomVal < -95 {
		zoomVal = -95
	}
	if zoomVal > 95 {
		zoomVal = 95
	}
	camPanel.cameraControl.Set("value", strconv.FormatFloat(float64(zoomVal), 'f', -1, 32))
	view.ctl.zoom = zoomVal // render loop reads the cache, not the DOM
	dom.Fire(camPanel.cameraControl, "input")
}

// zoomStep is the zoom control's step; zoomCarry is what the wheel has moved
// that has not yet come to one.
const zoomStep = 0.25

var zoomCarry float32

// wireWheelBindings makes the wheel adjust controls (ranges, numerics,
// selects) instead of scrolling, and installs the param-panel rebinder
// buildParamPanel re-invokes after each rebuild.
func wireWheelBindings() {
	// Wheel-on-input: scroll over a range/number input adjusts its
	// value by `step` instead of scrolling the host page. Fires the
	// input event so the existing listener pipelines react.
	bindWheelEl := func(el js.Value) {
		if !el.Truthy() {
			return
		}
		dom.On(el, "wheel", func(this js.Value, args []js.Value) any {
			e := args[0]
			e.Call("preventDefault")
			n := wheelNotch(e)
			if n == 0 {
				return nil
			}
			// One step of the control (controlspec_js.go): a slider's own step
			// attribute is its snapping, which a fine ring divides.
			step := specOf(el).step
			if !(step > 0) {
				step = 1
			}
			cur := dom.Num(el)
			cur += float64(n) * step
			if minS := el.Get("min").String(); minS != "" {
				if mn, err := strconv.ParseFloat(minS, 64); err == nil && cur < mn {
					cur = mn
				}
			}
			if maxS := el.Get("max").String(); maxS != "" {
				if mx, err := strconv.ParseFloat(maxS, 64); err == nil && cur > mx {
					cur = mx
				}
			}
			el.Set("value", strconv.FormatFloat(cur, 'f', -1, 64))
			dom.Fire(el, "input")
			return nil
		})
	}
	bindWheelToInput := func(id string) {
		bindWheelEl(dom.Doc.Call("getElementById", id))
	}
	for _, id := range []string{
		"camera-zoom", "rotation-controls-x", "rotation-controls-y",
		"rotation-controls-z", "speed-slider", "trail-slider", "line-width",
	} {
		bindWheelToInput(id)
	}

	// Wheel-on-select: hover-scroll over a <select> cycles its
	// selectedIndex (option groups skipped automatically — they
	// aren't part of .options). Fires the change event so existing
	// listeners (mode-select onModeChange, gradient-type handler)
	// react as if the user clicked.
	bindWheelToSelect := func(id string) {
		el := dom.Doc.Call("getElementById", id)
		if !el.Truthy() {
			return
		}
		dom.On(el, "wheel", func(this js.Value, args []js.Value) any {
			e := args[0]
			e.Call("preventDefault")
			idx := el.Get("selectedIndex").Int()
			n := el.Get("options").Get("length").Int()
			idx -= wheelNotch(e)
			if idx < 0 {
				idx = 0
			}
			if idx >= n {
				idx = n - 1
			}
			el.Set("selectedIndex", idx)
			dom.Fire(el, "change")
			return nil
		})
	}
	bindWheelToSelect("gradient-source")
	bindWheelToSelect("gradient-colors")
	// Also wheel-bind every numeric input the param panel builds.
	// Re-invoke after each buildParamPanel so newly-added inputs get
	// wired too — wrap the existing helper into a package-level
	// rebinder we can call from buildParamPanel.
	rebindParamWheel = func() {
		params := dom.Doc.Call("getElementById", "params")
		if !params.Truthy() {
			return
		}
		inputs := params.Call("querySelectorAll", "input[type=range], input[type=number]")
		for i := range inputs.Length() {
			bindWheelEl(inputs.Index(i)) // by element — the number boxes have no id
		}
	}
	rebindParamWheel()
}

// pressTakesFigure reports whether a press goes to the figure rather than
// turning the view: with Measure armed, a press near a point that matters
// takes the point (measure_js.go); a figure with weight can be picked up,
// on the figure taking hold of it (turtlegrab_js.go), and so can a dot of the
// Rubber Bands (beadgrab_js.go). Off them, a press
// turns the view as always, and neither needs a mode set first.
func pressTakesFigure(clientX, clientY float64) bool {
	return measurePick(clientX, clientY) || beadHand.take(clientX, clientY) || playHand.take(clientX, clientY) || grab.grabBegin(clientX, clientY)
}

// hoverFigure is the cursor's affordance over the figure: the point a press
// would take while Measure is armed, else the hand over a figure with weight.
func hoverFigure(clientX, clientY float64) {
	if measureMode() != 0 {
		measureHover(clientX, clientY)
		return
	}
	if beadHand.hover(clientX, clientY) {
		return
	}
	grab.grabHover(clientX, clientY)
}

// wirePageTextPress lets a press on a text field in the rack's panel focus
// it and select in it. The panel's parts are laid over the terminal's cells
// as websh placements, and those mark every mousedown handled
// (preventDefault) so the terminal leaves it alone (websh web/place.go
// takeInput). That cancels the press's own default too, which is what
// focuses a field and starts a selection, so TEXT, the presets' name, the
// radio's search, the equations and the typed-in readouts took no clicks.
// The press is stopped on its way down instead, before the placement sees
// it: the field still gets it as its default, and the terminal never does.
// Nothing around a text field has a use for a press on it, in a placement
// or on a page without the terminal.
// A touch is stopped the same way, as websh marks a touchstart handled too,
// and so are the moves and the release of a press held to select.
func wirePageTextPress() {
	// selecting is a press that began in a text field and is still held:
	// its moves and its release are the field's too, extending the
	// selection, and websh marks those handled as well.
	selecting := false
	stop := dom.FuncOf(func(_ js.Value, a []js.Value) any {
		if len(a) == 0 {
			return nil
		}
		e := a[0]
		switch e.Get("type").String() {
		case "mousedown", "touchstart":
			selecting = pressTakesText(e.Get("target"))
			// A list opens as the press's default too.
			if touchClosest(e.Get("target"), "select").Truthy() {
				e.Call("stopPropagation")
			}
		case "mousemove":
			selecting = selecting && e.Get("buttons").Int()&1 != 0
		}
		if selecting {
			e.Call("stopPropagation")
		}
		if e.Get("type").String() == "mouseup" {
			selecting = false
		}
		return nil
	})
	for _, name := range []string{"mousedown", "touchstart", "mousemove", "mouseup"} {
		dom.Doc.Call("addEventListener", name, stop, map[string]any{"capture": true})
	}
}

// pressTakesText is whether t is a field a press puts a caret in: a text
// input of any kind, a textarea or editable text, but not the hidden one a
// terminal takes its keys through. A range or a checkbox is
// a control the panel's own handlers work.
func pressTakesText(t js.Value) bool {
	if !t.Truthy() || t.Get("tagName").Type() != js.TypeString {
		return false
	}
	switch strings.ToLower(t.Get("tagName").String()) {
	case "textarea":
		return !t.Get("classList").Call("contains", "xterm-helper-textarea").Bool() // a terminal's own keys
	case "input":
		switch strings.ToLower(t.Get("type").String()) {
		case "text", "search", "number", "email", "url", "tel", "password":
			return true
		}
		return false
	}
	return t.Get("isContentEditable").Truthy()
}

// figureHeldMoved brings what a press took of the figure, a dot or the Turtle,
// to pointer, or lets go of it if nothing is pressed any more. It reports
// whether there was anything in hand.
func figureHeldMoved(pointer js.Value, pressed bool) bool {
	if !beadHand.held && !playHand.held && !grab.grabState.held {
		return false
	}
	switch {
	case !pressed:
		beadHand.letGo()
		playHand.letGo()
		grab.grabEnd()
	case beadHand.held:
		beadHand.move(pointer.Get("clientX").Float(), pointer.Get("clientY").Float())
	case playHand.held:
		playHand.touch(pointer.Get("clientX").Float(), pointer.Get("clientY").Float(), "move")
	default:
		grab.grabMove(pointer.Get("clientX").Float(), pointer.Get("clientY").Float())
	}
	return true
}
