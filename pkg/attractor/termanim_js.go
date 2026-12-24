//go:build js && wasm && !canvasonly

package attractor

import (
	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/glctx"
	"syscall/js"

	"github.com/0magnet/tuiwasm/demos"
	"github.com/0magnet/tuiwasm/play"
)

// A terminal animation, as a model.
//
// The Terminal model puts a SHELL on a quad. This puts one of tuiwasm's demos
// there instead — twenty-one of them animations, drawn as half-block pixels or
// as falling glyphs, and every one of them a program that draws into a terminal
// and nothing else.
//
// It works for the same reason the Terminal model does, and the reason is worth
// keeping in one place: a terminal rendered as DOM cannot be sampled into a
// WebGL texture, but xterm-go's WebGL renderer draws the grid as instanced
// quads into a canvas it owns, and texImage2D takes an HTMLCanvasElement as a
// texture source directly. So the animation renders itself on the GPU and this
// copies that canvas into a texture. See terminal_js.go, which explains the
// canvas-by-class lookup and why the host is parked offscreen rather than
// hidden.
//
// WHAT IS DIFFERENT from that model is only what is running: play.Mount builds
// the terminal and starts the demo in it. tuiwasm's play package exists for
// exactly this — its own doc names "a texture on a quad in a 3D scene" as one
// of the places a demo has to be embeddable — so there is no adapter here, just
// a call.
//
// NO KEYBOARD is wired to it, unlike the Terminal model. These draw; they do
// not read. The animations quit on q or Escape, and a model that could be
// dismissed by a stray keystroke and not restarted would be a worse model than
// one that simply runs.

// termAnim is a terminal animation shown as a model.
type termAnim struct {
	host    js.Value // the offscreen div the terminal is mounted in
	canvas  js.Value // xterm-go's WebGL canvas, the texture source
	texture js.Value
	session *play.Session
	running string // the demo currently mounted, if any
	failed  string // why there is no animation, if there is not

	// pick is the demo the panel's selector last asked for.
	pick         string
	pickerFilled bool
}

var anim = termAnim{
	pick: animDefault,
}

// animDefault is what the model shows before anything is picked.
//
// matrix rather than one of the pixel effects: it is made of glyphs, so it
// reads as a terminal at a glance and on a rotated quad — which is the thing
// this model is for. A field of half-block pixels turning in space is a pretty
// texture that says nothing about where it came from.
const animDefault = "matrix"

// ensureTermAnim mounts the demo named by anim.pick, replacing whatever was
// running. It returns false when there is nothing to draw.
func (t *termAnim) ensureTermAnim() bool {
	if t.session != nil && t.running == t.pick {
		return t.failed == ""
	}

	// Switching demos: the old one goes first. Closing the session finalizes
	// its screen, which is what ends the animation's own goroutine — see
	// canvas.Run in termanim, which returns when the event queue closes.
	t.stopTermAnim()
	t.failed = ""

	d, ok := demos.Lookup(t.pick)
	if !ok {
		t.failed = "no demo called " + t.pick
		return false
	}

	// Offscreen, but with a box: the renderer sizes itself from the element,
	// and a detached node has no box, so the terminal would come up zero by
	// zero and the texture would be empty.
	t.host = dom.Doc.Call("createElement", "div")
	style := t.host.Get("style")
	style.Set("position", "fixed")
	style.Set("left", "-10000px")
	style.Set("top", "0")
	style.Set("width", "900px")
	style.Set("height", "560px")
	dom.Doc.Get("body").Call("appendChild", t.host)

	var (
		s   *play.Session
		err error
	)
	keepingFocus(func() { s, err = play.Mount(d, t.host) }) // a picture, not a terminal to type in
	if err != nil {
		t.failed = "the demo would not start: " + err.Error()
		return false
	}
	t.session = s
	t.running = t.pick

	t.canvas = t.host.Call("querySelector", "canvas.xterm-webgl-canvas")
	if !t.canvas.Truthy() {
		// Without the WebGL renderer there is no canvas to sample, and a
		// DOM-rendered terminal cannot be a texture — which is the only thing
		// this mode wants from it.
		t.failed = "no WebGL renderer — a DOM-rendered terminal cannot be a texture"
		return false
	}
	return true
}

// setTermAnim asks for a different demo. The switch happens on the next frame,
// in ensureTermAnim, so that tearing one down and building another never
// happens in the middle of a draw.
func (t *termAnim) setTermAnim(name string) {
	if name == "" {
		name = animDefault
	}
	t.pick = name
}

func (t *termAnim) generateTermAnim() {
	if !t.ensureTermAnim() {
		t.showTermAnimTrouble()
		return
	}
	uploadCanvasTexture(&t.texture, t.canvas)
	// Its canvas is not square, and drawing it on a square quad squashes the
	// glyphs — which on a terminal is the whole of what there is to look at.
	texp.drawTexturedAspect(t.texture, canvasAspect(t.canvas))
}

// showTermAnimTrouble reports why there is nothing to see, through the same
// overlay the audio modes use for the same purpose. Drawing nothing and saying
// nothing is the one outcome worth ruling out.
func (t *termAnim) showTermAnimTrouble() {
	if t.failed == "" {
		t.failed = "the animation could not be started"
	}
	aud.showAudioStatus(t.failed)
}

// termAnimTexture is what the backdrop asks for to paint an animation behind
// another model. It returns a texture only when there is one, so the backdrop
// falls through to drawing nothing rather than binding a texture never filled.
func (t *termAnim) termAnimTexture() (js.Value, bool) {
	if !t.ensureTermAnim() {
		return js.Undefined(), false
	}
	uploadCanvasTexture(&t.texture, t.canvas)
	return t.texture, true
}

// syncTermAnimExtras fills this model's selector the first time. The module
// itself is in the rack whatever the model (panelhtml_js.go).
//
// The list is built from tuiwasm's registry rather than written into the panel
// HTML, so it cannot drift from what is actually registered — the same reason
// the STL module builds its catalog at runtime.
//
// It also stops the animation when the panel is rebuilt with nothing showing
// it, as syncDeskModel gives the compositor back.
func syncTermAnimExtras(mode string) {
	anim.fillTermAnimPicker()
	if mode != "termanim" && bgVisual != "termanim" && skin.source != "termanim" {
		anim.stopTermAnim()
	}
}

// stopTermAnim ends the animation once nothing shows it: as the model, behind
// one or painted on one. Its terminal is offscreen, so one left running keeps
// drawing where nobody can see it for the rest of the session. The next one
// to ask for it mounts it again (ensureTermAnim).
func (t *termAnim) stopTermAnim() {
	if t.session != nil {
		t.session.Close()
		t.session = nil
	}
	t.running = ""
	if t.host.Truthy() {
		t.host.Call("remove")
		t.host = js.Undefined()
	}
}

func (t *termAnim) fillTermAnimPicker() {
	if t.pickerFilled {
		return
	}
	sel := dom.Doc.Call("getElementById", "termanim-pick")
	if !sel.Truthy() {
		return
	}
	for _, d := range demos.All() {
		opt := dom.Doc.Call("createElement", "option")
		opt.Set("value", d.Name)
		opt.Set("textContent", d.Name)
		opt.Set("title", d.Desc)
		if d.Name == t.pick {
			opt.Set("selected", true)
		}
		sel.Call("appendChild", opt)
	}
	// A control of the rack, so a rack without the page can pick the demo.
	adoptDescControl(ControlDesc{ID: "termanim-pick", Label: "prog", IsSelect: true, SelectDef: animDefault, ResetID: "rst-termanim-pick", SelectApply: t.setTermAnim,
		// In the link, because the program is not only this model's: the
		// backdrop and the skin show the same one.
		PermaKey: "tn"})
	t.pickerFilled = true
}

// drawTermAnimBackground paints the animation behind whatever model is on
// screen, the way the terminal and the spectrogram can be. Face-on and filling
// the canvas, with no clear, so it layers under the model rather than replacing
// it — an animation is a better backdrop than a shell, since it is moving and
// has nothing to read.
func drawTermAnimBackground() {
	tex, ok := anim.termAnimTexture()
	if !ok {
		return // nothing running: draw nothing rather than a black square
	}
	savedFill := spect.fill
	spect.fill = true
	glctx.GL.Call("disable", glctx.Types.DepthTest)
	texp.drawTexturedPlane(tex, 0)
	spect.fill = savedFill
}

func init() {
	registerGenerate("termanim", anim.generateTermAnim)
}
