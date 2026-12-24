//go:build js && wasm && !canvasonly

package attractor

import (
	"strconv"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// A scene that brings the rack up (scenekit.RackRise): the panel is built as
// on any visit and only kept below the window until the scene raises it, so
// it is live the moment it is seen.

// scenePanelRise is the panel under such a scene.
type scenePanelRise struct {
	held     bool    // the panel is the scene's to raise
	module   string  // the module at the panel's top
	up       float64 // how far it is up
	opened   bool    // module is at the top
	owes     bool    // a model has come since the panel was last rebuilt
	settling bool    // the rebuild put off is being done
	shade    js.Value
	prompt   js.Value
	wake     js.Func
}

var scenePanel scenePanelRise

const scenePanelCSS = `
body.rack-below .rack-window{transform:translateY(110%);will-change:transform}
body.rack-unseen .rack-window{visibility:hidden}
body.rack-veiled .runit:not(.rack-front){visibility:hidden}
body.rack-below>:is(.scene-bar,.scene-keys),body.rack-below .seat-osd{display:none!important}
body.rack-below #panel-toggle:not(:hover){opacity:0}
#rack-shade{position:fixed;left:0;right:0;bottom:0;height:0;pointer-events:none;z-index:var(--z-panel-raised);background:linear-gradient(to top,#000,transparent)}
#scene-prompt{position:fixed;left:0;right:0;top:62%;text-align:center;pointer-events:none;z-index:var(--z-toggle);font:13px 'B612 Mono',monospace;letter-spacing:.18em;color:#7fd39a;opacity:.75}`

// hold puts the panel below the window.
func (p *scenePanelRise) hold() {
	if p.held {
		return
	}
	p.held, p.up, p.opened = true, 0, false
	if dom.Doc.Call("getElementById", "scene-panel-css").IsNull() {
		st := dom.Doc.Call("createElement", "style")
		st.Set("id", "scene-panel-css")
		st.Set("textContent", scenePanelCSS)
		dom.Doc.Get("head").Call("appendChild", st)
	}
	dom.Body.Get("classList").Call("add", "rack-below", "rack-unseen", "rack-still")
	measureStage()
}

// unseen reports whether the panel is out of sight, where nothing need be
// measured or labeled for it.
func (p *scenePanelRise) unseen() bool { return p.held && p.up == 0 }

// rebuildPutOff puts off rebuilding the panel for mode while nobody can see it,
// which would hold up the picture at each of the scene's cuts. Custom's editor
// takes part in its model, so it is never put off.
func (p *scenePanelRise) rebuildPutOff(mode string) bool {
	if !p.unseen() || !p.opened || p.settling || mode == "custom" {
		p.owes = false
		return false
	}
	p.owes = true
	return true
}

// settle does the rebuild that was put off, before the panel is seen or its
// controls are read, and is whether there was one.
func (p *scenePanelRise) settle() bool {
	if !p.owes {
		return false
	}
	p.settling = true
	buildParamPanel(run.selectedMode)
	p.settling = false
	return true
}

// seen does what was put off while nobody could see the panel.
func (p *scenePanelRise) seen() {
	dom.Body.Get("classList").Call("remove", "rack-unseen", "rack-still")
	if !p.settle() {
		quantizeModuleWidths()
	}
	annotateControlTooltips()
	lyap.scheduleLyapunov(0)
	panelGLRedraw()
}

// raise brings the panel up for good, wherever the scene had it.
func (p *scenePanelRise) raise() {
	if !p.held {
		return
	}
	p.promptHide()
	unseen := p.unseen()
	p.held, p.up = false, 1
	dom.Body.Get("classList").Call("remove", "rack-below", "rack-unseen", "rack-still")
	if w := scenePanelWindow(); w.Truthy() {
		w.Get("style").Set("transform", "")
	}
	if p.shade.Truthy() {
		p.shade.Call("remove")
		p.shade = js.Value{}
	}
	if unseen {
		p.seen()
		dom.Body.Get("classList").Call("remove", "rack-veiled")
	} else {
		laterMS(rackUnveilMS, p.unveil)
	}
	measureStage()
}

// frontPaint has the browser paint the panel once, below the window, before
// anything plays: the first painting takes a slow graphics chip two seconds, and
// holds up the picture for as long. Only the bays the rise will show are
// painted, since those stand still while the scene turns the others' knobs.
func (p *scenePanelRise) frontPaint() {
	w := scenePanelWindow()
	if !w.Truthy() {
		return
	}
	edge := w.Call("getBoundingClientRect")
	bays := w.Call("querySelectorAll", ".runit")
	for i := range bays.Length() {
		r := bays.Index(i).Call("getBoundingClientRect")
		front := r.Get("bottom").Float() > edge.Get("top").Float() && r.Get("top").Float() < edge.Get("bottom").Float()
		bays.Index(i).Get("classList").Call("toggle", "rack-front", front)
	}
	classes := dom.Body.Get("classList")
	classes.Call("add", "rack-veiled")
	classes.Call("remove", "rack-unseen", "rack-still")
	panelGLRedraw()
	laterMS(rackPaintMS, func() {
		if p.unseen() {
			classes.Call("add", "rack-still")
		}
	})
}

// rackPaintMS is how long the panel's painter gets for its one frame, and
// rackUnveilMS how far apart the other bays are painted after the rise.
const rackPaintMS, rackUnveilMS = 800, 250

// unveil paints the bays the rise did not show, one at a time and from the
// front outward.
func (p *scenePanelRise) unveil() {
	if p.held {
		return // a scene has the panel again
	}
	classes := dom.Body.Get("classList")
	if w := scenePanelWindow(); w.Truthy() {
		bays := w.Call("querySelectorAll", ".runit")
		front := func(i int) bool {
			return i >= 0 && i < bays.Length() && bays.Index(i).Get("classList").Call("contains", "rack-front").Bool()
		}
		for i := range bays.Length() {
			if !front(i) && (front(i-1) || front(i+1)) {
				bays.Index(i).Get("classList").Call("add", "rack-front")
				panelGLRedraw()
				laterMS(rackUnveilMS, p.unveil)
				return
			}
		}
	}
	classes.Call("remove", "rack-veiled")
	panelGLRedraw()
}

// laterMS calls f once, ms milliseconds from now.
func laterMS(ms int, f func()) {
	var fn js.Func
	fn = js.FuncOf(func(js.Value, []js.Value) any {
		fn.Release()
		f()
		return nil
	})
	js.Global().Call("setTimeout", fn, ms)
}

// panelGLRedraw has the panel's painter measure and draw it all again.
func panelGLRedraw() {
	if gl := js.Global().Get("chaosrackPanelGL"); gl.Truthy() {
		gl.Call("redraw")
	}
}

// follow puts the panel as far up as the scene has it, and the picture in
// the room that leaves.
func (p *scenePanelRise) follow(up float64) {
	up = min(max(up, 0), 1)
	if !p.held {
		return
	}
	if !p.opened {
		p.opened = p.moduleOpen()
		if p.opened {
			p.frontPaint()
		}
	}
	if up == p.up {
		return
	}
	unseen := p.unseen()
	p.up = up
	if unseen {
		p.seen()
	}
	w := scenePanelWindow()
	if !w.Truthy() {
		return
	}
	if !p.shade.Truthy() {
		p.shade = dom.Doc.Call("createElement", "div")
		p.shade.Set("id", "rack-shade")
		dom.Body.Call("appendChild", p.shade)
	}
	depth := w.Get("offsetHeight").Float()
	w.Get("style").Set("transform", "translateY("+cssPX((1-up)*depth)+")")
	p.shade.Get("style").Set("height", cssPX(scene.RackShade(up)*depth))
	measureStage()
}

// scenePanelWindow is the window the panel is seen in, or no value before
// there is one.
func scenePanelWindow() js.Value {
	return dom.Doc.Call("querySelector", ".rack-window")
}

// moduleOpen scrolls the panel to the scene's module, and is false while the
// panel is not there yet.
func (p *scenePanelRise) moduleOpen() bool {
	w := scenePanelWindow()
	if !w.Truthy() {
		return false
	}
	if p.module == "" {
		return true
	}
	heads := w.Call("querySelectorAll", ".sect>.sect-hdr")
	for i := range heads.Length() {
		h := heads.Index(i)
		if !strings.EqualFold(strings.TrimSpace(h.Get("textContent").String()), p.module) {
			continue
		}
		bay := h.Call("closest", ".runit")
		if !bay.Truthy() {
			bay = h
		}
		box := scrollBox(bay)
		top := bay.Call("getBoundingClientRect").Get("top").Float() - box.Call("getBoundingClientRect").Get("top").Float()
		box.Set("scrollTop", box.Get("scrollTop").Float()+top)
		return true
	}
	return false
}

// promptShow asks for the press a browser wants before it lets a page sound.
func (p *scenePanelRise) promptShow(ctx js.Value) {
	if p.prompt.Truthy() {
		return
	}
	p.prompt = dom.Doc.Call("createElement", "div")
	p.prompt.Set("id", "scene-prompt")
	p.prompt.Set("textContent", "click to begin")
	dom.Body.Call("appendChild", p.prompt)
	p.wake = js.FuncOf(func(js.Value, []js.Value) any {
		ctx.Call("resume")
		return nil
	})
	for _, kind := range []string{"pointerdown", "keydown"} {
		dom.Doc.Call("addEventListener", kind, p.wake, true)
	}
}

func (p *scenePanelRise) promptHide() {
	if !p.prompt.Truthy() {
		return
	}
	p.prompt.Call("remove")
	p.prompt = js.Value{}
	for _, kind := range []string{"pointerdown", "keydown"} {
		dom.Doc.Call("removeEventListener", kind, p.wake, true)
	}
	p.wake.Release()
}

// rackPrepare gives the scene just loaded the panel, if it raises one, and
// otherwise leaves the panel up. The Keys go to the rack as well as to the
// speakers, so that its models draw what is played on them.
func (s *scenePlayer) rackPrepare() {
	r := s.cond.Plan().Rack
	if s.rackRises = r != nil; !s.rackRises {
		scenePanel.raise()
		return
	}
	scenePanel.hold()
	scenePanel.module = r.Module
	ky := mixSrcIndex("ky")
	mixSetPin(mixRackL, ky, 1)
	mixSetPin(mixRackR, ky, 1)
}

// rackOver reports whether the scene is over and has let the rack go, at
// context time now.
func (s *scenePlayer) rackOver(now float64) bool {
	secs := s.cond.Plan().Seconds
	if !s.rackRises || secs <= 0 || now < s.start+secs {
		return false
	}
	// The capture stays off: pinning it would open the microphone unasked.
	s.captured = false
	keys.ensureGraph() // holds the context the scene lets go of
	s.stop()
	scenePanel.raise()
	return true
}

// rackKeysPlay plays the scene's notes on the Keys, each lit as it sounds, in
// a step that is heard from context time at.
func (s *scenePlayer) rackKeysPlay(notes []scenekit.KeyNote, at float64) {
	if !s.rackRises {
		return
	}
	for _, n := range notes {
		vel := n.Vel
		if vel <= 0 {
			vel = 127
		}
		if v := keys.playNote(n.Midi, min(vel, 127), at+max(n.At, 0), max(n.Len, 0)); v == nil {
			s.say("no key " + strconv.Itoa(n.Midi))
		}
	}
}

// lead is how far ahead of what is heard the scene is run. One that brings
// the panel up is a whole performance and answers nobody's hand, so it runs
// further ahead, and a slow frame leaves no hole in its sound.
func (s *scenePlayer) lead() float64 {
	if s.rackRises {
		return 0.9
	}
	return sceneLead
}

// room is the share of the window's height the panel leaves the picture, 1
// where no scene raises it.
func (p *scenePanelRise) room() float64 {
	if !p.held {
		return 1
	}
	return stage.y1 - stage.y0
}
