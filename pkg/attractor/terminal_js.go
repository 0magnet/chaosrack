//go:build js && wasm && !canvasonly

package attractor

import (
	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/glctx"
	"syscall/js"

	"github.com/0magnet/websh/web"
)

// A terminal, as a model.
//
// The spectrogram, the FVF wobbulator and the recurrence plot are all a
// texture on a quad drawn through the shared 3-D pipeline, so they rotate,
// zoom and pose like anything else. This is a fourth, and what is on the
// texture is a live terminal.
//
// WHY THIS IS POSSIBLE AT ALL, because it very nearly is not: a terminal
// rendered as DOM cannot be sampled into a WebGL texture, and there is no
// cheap way to make it one — rasterizing DOM every frame is the sort of thing
// that ends in html2canvas. xterm-go has an optional WebGL2 renderer which
// draws the grid as instanced quads into a CANVAS it owns, and WebGL's
// texImage2D accepts an HTMLCanvasElement directly as a texture source. So the
// terminal renders itself on the GPU, and this mode copies that canvas into a
// texture. Without EnableWebGL there is nothing here to draw.
//
// THE CANVAS IS FOUND BY CLASS, which is worth explaining rather than leaving
// as a mystery selector. xterm-go's renderer keeps its canvas unexported and
// offers no accessor, but it inserts it into the terminal's own screen element
// with the class name "xterm-webgl-canvas". That is a stable, load-bearing
// part of its DOM — its stylesheet targets it — so reading it back is not
// reaching into a private field, and it avoids needing a change upstream
// before this could be tried at all.
//
// THERE IS A SHELL BEHIND IT: websh, a Bash interpreter compiled to wasm over
// an in-memory filesystem. It is the same shell the desk runs, and it is what
// makes this a terminal rather than a picture of one — you can rotate a running
// `for` loop.
//
// INPUT, and why it turned out to cost nothing. This app binds the keyboard
// three ways: Scope Pong drives its paddles from the arrows, the Keys module
// plays the computer keyboard, and the arrows turn whatever knob the pointer is
// over. A terminal taking focus looked like it would fight all three. It does
// not, because all three already refuse to act when the event target is an
// input, a select or a textarea — a guard they have for the LED number boxes
// and the banner field — and xterm-go captures keys on a hidden textarea. So
// focusing the terminal silences chaosrack's bindings by a rule that was
// already there, with nothing to coordinate.
//
// Focus is taken on a DOUBLE click and released with Escape. Not a single
// click: dragging on the canvas rotates the model, and a gesture that both
// rotates and steals the keyboard would make the model impossible to turn
// without also typing into it.

// terminal is a terminal shown as a model.
type terminal struct {
	session *web.Session
	host    js.Value // the offscreen div the terminal is mounted in
	canvas  js.Value // xterm-go's WebGL canvas, the texture source
	texture js.Value
	tried   bool   // mount attempted; do not retry every frame
	failed  string // why there is no terminal, if there is not
	wired   bool   // the focus listeners are attached
}

var termPane terminal

// termGreeting is deliberately EMPTY: the terminal comes up as a bare prompt.
//
// It used to open with four lines saying what this is and how to type into it.
// They are not wrong, and on a rotated plane they are the most legible thing on
// screen — which is the problem. A terminal that greets you with a paragraph is
// a demo of a terminal; one that shows a prompt is a terminal.
//
// Nothing is lost by dropping them. The Info overlay for this model already
// says double-click the canvas to type and Esc to give the keyboard back (see
// descriptions.go), which is the place a person looks for what a model does.
const termGreeting = ""

// ensureTerminal mounts the terminal once, offscreen, with the WebGL renderer
// on. It is mounted into the document rather than a detached node because the
// renderer sizes itself from the element's box, and a detached element has no
// box — the terminal would come up zero by zero and the texture would be
// empty. Offscreen and one pixel is enough to have a box without being seen.
func (te *terminal) ensureTerminal() bool {
	if te.tried {
		return te.failed == "" && te.session != nil
	}
	te.tried = true

	te.host = dom.Doc.Call("createElement", "div")
	style := te.host.Get("style")
	style.Set("position", "fixed")
	style.Set("left", "-10000px") // offscreen, not display:none — see above
	style.Set("top", "0")
	style.Set("width", "900px")
	style.Set("height", "560px")
	dom.Doc.Get("body").Call("appendChild", te.host)

	// Nil FS: websh makes and seeds its own in-memory filesystem, which is the
	// right one here. This terminal is a model in a visualizer, not a file
	// manager, and it has nowhere to persist to.
	var (
		s   *web.Session
		err error
	)
	// It takes the keyboard on a double click (wireTerminalFocus), not by
	// being mounted.
	keepingFocus(func() {
		s, err = web.NewSession(te.host, web.Options{
			// `rack` is a command here; see rackcmd_js.go.
			Exec: rackShellCommand,
			// This session binds its own zoom (wireTerminalZoom): the terminal is
			// parked off screen, so websh's element-level listeners would never see
			// the gesture, which lands on the canvas the quad is drawn in.
			NoZoom: true,
			// SMALLER TYPE IS MORE GRID AT THE SAME COST, which is the whole
			// trick for a terminal that draws rather than prints. This one is a
			// texture uploaded whole every frame, so making the BOX bigger costs
			// upload bandwidth in proportion — but making the CELL smaller costs
			// nothing at all and is what a panel drawn in here wants. Ten against
			// the default fifteen is about a hundred and sixty columns instead of
			// ninety: three of the rack panel's module boxes across, or six.
			//
			// Ctrl+wheel and ctrl+plus/minus change it live, the way a terminal
			// emulator does. See wireTerminalZoom.
			FontSize: 10,
			Greeting: termGreeting,
		})
	})
	if err != nil {
		te.failed = "the shell would not start: " + err.Error()
		return false
	}
	te.session = s

	te.canvas = te.host.Call("querySelector", "canvas.xterm-webgl-canvas")
	if !te.canvas.Truthy() {
		// websh falls back to the DOM renderer where WebGL2 is missing, and a
		// DOM terminal cannot be a texture — which is the only thing this mode
		// wants from it.
		te.failed = "no WebGL renderer — a DOM-rendered terminal cannot be a texture"
		return false
	}
	te.wireTerminalFocus()
	te.wireTerminalZoom()
	return true
}

// wireTerminalFocus gives the terminal the keyboard on a double click and takes
// it back on Escape.
//
// The listeners are on the document rather than the terminal because the
// terminal is parked offscreen: it has a box, so it renders, but nothing can be
// clicked on it. What is on screen is the quad, and clicking that is clicking
// the canvas.
func (te *terminal) wireTerminalFocus() {
	if te.wired {
		return
	}
	te.wired = true

	dom.On(glctx.Canvas, "dblclick", func(js.Value, []js.Value) any {
		focusModelKeyboard()
		return nil
	})
	dom.On(dom.Doc, "keydown", func(_ js.Value, a []js.Value) any {
		if len(a) == 0 || a[0].Get("key").String() != "Escape" {
			return nil
		}
		blurModelKeyboard()
		return nil
	})
}

// terminalOnScreen reports whether the terminal is actually being drawn, as the
// model or behind one. Taking focus when it is not visible would be a keyboard
// stolen by something nobody can see.
// Three ways to be on screen, and the keyboard follows all of them: as the
// MODEL, as the BACKDROP behind one, or painted ON one as the skin. The skin was
// missed when it arrived -- a terminal wrapped round a torus is as much on
// screen as one on a quad, and typing into it did nothing because this only
// asked the first two questions.
func terminalOnScreen() bool {
	return run.selectedMode == "terminal" || bgVisual == "terminal" || skin.source == "terminal"
}

func (te *terminal) terminalTextarea() js.Value {
	if !te.host.Truthy() {
		return js.Value{}
	}
	return te.host.Call("querySelector", "textarea.xterm-helper-textarea")
}

// focusModelKeyboard gives the keyboard to whatever texture-plane model is on
// screen, if it is one with something to type into.
//
// THE KEYBOARD NEEDS NO RAYCASTING, which is worth saying because the mouse
// does and the two got lumped together. A key goes wherever the DOM focus is,
// and the thing being drawn is still in the DOM — hidden, but present and
// focusable. So typing into a rotated terminal is just focusing it: no
// projection, no hit test, no synthesized events. The pixels are in the scene
// and the focus is on the page, and only the mouse cares about the difference.
func focusModelKeyboard() {
	if ta := modelKeyboardTarget(); ta.Truthy() {
		ta.Call("focus")
	}
}

func blurModelKeyboard() {
	if ta := modelKeyboardTarget(); ta.Truthy() {
		ta.Call("blur")
	}
}

// modelKeyboardTarget is the element a keystroke should reach, or nothing.
func modelKeyboardTarget() js.Value {
	switch {
	case terminalOnScreen():
		return termPane.terminalTextarea()
	case hostTermOnScreen():
		return hostTerm.textarea()
	case deskOnScreen():
		return deskKeyboardTarget()
	}
	return js.Value{}
}

// generateTerminal keeps the texture current and draws it.
func (te *terminal) generateTerminal() {
	if !te.ensureTerminal() {
		te.showTerminalTrouble()
		return
	}
	te.uploadTerminalTexture()
	// The terminal's canvas is not square either — it was drawn on a square
	// quad until the desk made the same squashing obvious.
	texp.drawTexturedAspect(te.texture, canvasAspect(te.canvas))
}

// uploadTerminalTexture copies xterm-go's canvas into a GL texture.
//
// Straight from the canvas every frame: texImage2D takes the element and the
// driver does the copy, which is the cheap path and the reason this works at
// all. UNPACK_FLIP_Y is set because a canvas's origin is top-left and a
// texture's is bottom-left, so without it the terminal is drawn upside down.
func (te *terminal) uploadTerminalTexture() { uploadCanvasTexture(&te.texture, te.canvas) }

// showTerminalTrouble reports why there is no terminal, through the same
// overlay the audio modes use for the same purpose. Drawing nothing and
// saying nothing is the one outcome worth ruling out.
func (te *terminal) showTerminalTrouble() {
	if te.failed == "" {
		te.failed = "the terminal could not be started"
	}
	aud.showAudioStatus(te.failed)
}

// terminalTexture is what the backdrop asks for when it wants to paint the
// terminal behind another model. It returns a texture only when there is one,
// so the backdrop can fall through to drawing nothing rather than binding a
// texture that was never filled.
func (te *terminal) terminalTexture() (js.Value, bool) {
	if !te.ensureTerminal() {
		return js.Undefined(), false
	}
	te.uploadTerminalTexture()
	return te.texture, true
}

func init() {
	registerGenerate("terminal", termPane.generateTerminal)
}

// drawTerminalBackground paints the terminal behind whatever model is on
// screen, the way the spectrogram can be. Face-on and filling the canvas, with
// no clear, so it layers under the model rather than replacing it.
func drawTerminalBackground() {
	tex, ok := termPane.terminalTexture()
	if !ok {
		return // no terminal: draw nothing rather than a black square
	}
	// The same trick the spectrogram background uses: spect.fill maps the
	// plane straight to clip space, so it fills the canvas face-on regardless
	// of the pose. A background always fills; the Fill switch governs the MODE.
	savedFill := spect.fill
	spect.fill = true
	glctx.GL.Call("disable", glctx.Types.DepthTest)
	texp.drawTexturedPlane(tex, 0)
	spect.fill = savedFill
}

// The terminal's zoom.
//
// Ctrl+wheel and ctrl+plus/minus, which is what every terminal emulator binds
// and what this one is missing without it. It is not a cosmetic preference
// here: the cell size decides how many rows and columns the panel drawn in
// this terminal has to work with, and the box it is drawn in does not change,
// so zooming out is free resolution. Zooming IN is the other half — a reading
// you want to take from across the room rather than a panel you want all of.
const (
	termZoomMin  = 5
	termZoomMax  = 28
	termZoomStep = 1
)

// wireTerminalZoom binds the zoom. Listeners are on the document because the
// terminal itself is parked off screen — what you are pointing at is the quad.
func (te *terminal) wireTerminalZoom() {
	if te.session == nil || te.session.Term == nil {
		return
	}
	zoom := func(by float64) {
		t := te.session.Term
		v := t.FontSize() + by
		if v < termZoomMin {
			v = termZoomMin
		}
		if v > termZoomMax {
			v = termZoomMax
		}
		t.SetFontSize(v)
	}
	dom.Doc.Call("addEventListener", "wheel", dom.FuncOf(func(_ js.Value, a []js.Value) any {
		if len(a) == 0 || !a[0].Get("ctrlKey").Bool() || !terminalOnScreen() {
			return nil
		}
		a[0].Call("preventDefault") // or the page zooms instead
		if a[0].Get("deltaY").Float() > 0 {
			zoom(-termZoomStep)
		} else {
			zoom(termZoomStep)
		}
		return nil
	}), map[string]any{"passive": false})
	dom.On(dom.Doc, "keydown", func(_ js.Value, a []js.Value) any {
		if len(a) == 0 || !a[0].Get("ctrlKey").Bool() || !terminalOnScreen() {
			return nil
		}
		switch a[0].Get("key").String() {
		case "+", "=":
			zoom(termZoomStep)
		case "-", "_":
			zoom(-termZoomStep)
		case "0":
			te.session.Term.SetFontSize(10)
		default:
			return nil
		}
		a[0].Call("preventDefault")
		return nil
	})
}

// ctrlWheelIsTerminalZoom reports that this wheel event belongs to the
// terminal's own zoom and must not also move the camera.
//
// It exists because both are wheel gestures on the same pixels. The terminal is
// parked off screen and drawn as a texture, so its zoom listener is on the
// document; the camera's is on the canvas, which is what the pointer is
// actually over. Without this the canvas listener fires first and ctrl-wheel
// does BOTH — and since the camera moves the whole quad, what you see is the
// model flying away while the cell size quietly changes behind it.
func ctrlWheelIsTerminalZoom(e js.Value) bool {
	return e.Get("ctrlKey").Bool() && terminalOnScreen()
}
