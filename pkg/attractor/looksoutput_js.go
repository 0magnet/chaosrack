//go:build js && wasm && !canvasonly

package attractor

import (
	"strconv"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/lookdeck"
)

// The picture a projector gets, on the monitor of the Looks bay and in a window of its
// own. It is copied from the canvas, which keeps its frame, as the next one begins, so
// it is one frame behind.

// looksOutput is that picture, and where it is shown.
type looksOutput struct {
	dim  float32 // DIM, before the Mod matrix
	face js.Value
	pen  js.Value
	last float64 // when the monitor was last painted, in ms
	lit  bool    // it has been since the power came

	window       js.Value // OUTPUT's, while it is open
	glass, light js.Value // its canvas, and that one's context
	wide, high   int
	dark         bool // the window's canvas is black for want of power

	held     bool // HOLD
	still    js.Value
	stillPen js.Value

	trouble string // what went wrong, on the monitor until something else is done
	told    float64
}

// looksTroubleMS is how long the monitor says what went wrong.
const looksTroubleMS = 8000

func (o *looksOutput) say(what string) { o.trouble, o.told, o.last = what, frameNowMs, 0 }

// wire finds the monitor, and has both pictures go dark with the rack: no frame comes
// to do it.
func (o *looksOutput) wire() {
	o.face = dom.Doc.Call("getElementById", LooksOutScreen)
	o.pen = o.face.Call("getContext", "2d")
	js.Global().Call("setInterval", dom.FuncOf(func(js.Value, []js.Value) any {
		if !rackPowered() {
			o.darken()
		}
		return nil
	}), 1000/recPreviewFPS)
	dom.On(js.Global(), "pagehide", func(js.Value, []js.Value) any {
		o.windowClose()
		return nil
	})
}

// darken is both pictures without power.
func (o *looksOutput) darken() {
	if o.lit {
		o.lit = false
		o.pen.Set("fillStyle", "#000")
		o.pen.Call("fillRect", 0, 0, o.face.Get("width"), o.face.Get("height"))
		looks.padsPaint(looks.settings())
	}
	if o.window.Truthy() && !o.dark {
		o.dark = true
		o.light.Set("fillStyle", "#000")
		o.light.Call("fillRect", 0, 0, o.wide, o.high)
	}
}

// windowSet opens the projector's window or closes it.
func (o *looksOutput) windowSet(on bool) {
	if !on {
		o.windowClose()
		return
	}
	if o.window.Truthy() {
		return
	}
	w := js.Global().Call("open", "", "chaosrack-output", "popup,width=960,height=540")
	if !w.Truthy() || !w.Get("document").Truthy() {
		o.off("the browser blocked the window")
		return
	}
	doc := w.Get("document")
	doc.Set("title", "chaosrack output")
	body := doc.Get("body")
	body.Get("style").Set("cssText", "margin:0;height:100vh;background:#000;overflow:hidden;display:grid;place-items:center;cursor:none")
	body.Set("textContent", "")
	o.glass = doc.Call("createElement", "canvas")
	o.glass.Get("style").Set("display", "block")
	body.Call("appendChild", o.glass)
	o.light = o.glass.Call("getContext", "2d", map[string]any{"alpha": false})
	dom.On(doc, "dblclick", func(js.Value, []js.Value) any {
		if doc.Get("fullscreenElement").Truthy() {
			doc.Call("exitFullscreen")
		} else {
			doc.Get("documentElement").Call("requestFullscreen")
		}
		return nil
	})
	o.window, o.wide, o.high, o.dark, o.last = w, 0, 0, false, 0
	o.trouble = ""
}

func (o *looksOutput) windowClose() {
	if o.window.Truthy() {
		o.window.Call("close")
	}
	o.window, o.last = js.Undefined(), 0
}

// off turns OUTPUT back to off, and says why.
func (o *looksOutput) off(why string) {
	o.window = js.Undefined()
	if sel := dom.Doc.Call("getElementById", LooksOutput); sel.Truthy() {
		sel.Set("value", LooksOff)
		dom.Fire(sel, "change")
		syncKnobs()
	}
	o.say(why)
}

// dimNow is DIM as the Mod matrix has it.
func (o *looksOutput) dimNow() float64 {
	for _, v := range looksRouting.routed {
		return float64(v)
	}
	return float64(o.dim)
}

// source is where the picture is now, and what part of it the projector gets.
func (o *looksOutput) source() (from js.Value, x, y, w, h float64) {
	from = modelCanvas()
	if !from.Truthy() {
		return from, 0, 0, 0, 0
	}
	sx, sy, sw, sh := stageOn(from.Get("width").Float(), from.Get("height").Float())
	x, y, w, h = lookdeck.Frame(sw, sh, looks.choices[LooksShape])
	return near.captureCanvas(from), x + sx, y + sy, w, h
}

// hold keeps the picture as it is, or lets it go.
func (o *looksOutput) hold(on bool) {
	o.held, o.last = false, 0
	if !on {
		return
	}
	from, x, y, w, h := o.source()
	if w < 1 || h < 1 {
		return
	}
	if !o.still.Truthy() {
		o.still = dom.Doc.Call("createElement", "canvas")
		o.stillPen = o.still.Call("getContext", "2d")
	}
	o.still.Set("width", int(w))
	o.still.Set("height", int(h))
	o.stillPen.Set("fillStyle", "#000")
	o.stillPen.Call("fillRect", 0, 0, int(w), int(h))
	if !run.stopped {
		o.stillPen.Call("drawImage", from, x, y, w, h, 0, 0, int(w), int(h))
	}
	o.held = true
}

// paint puts the picture in a box of pen's.
func (o *looksOutput) paint(pen js.Value, dim float64, left, top, wide, high int) {
	pen.Set("fillStyle", "#000")
	pen.Call("fillRect", left, top, wide, high)
	if o.held {
		w, h := o.still.Get("width").Float(), o.still.Get("height").Float()
		fw, fh := lookdeck.Fit(w, h, float64(wide), float64(high))
		pen.Call("drawImage", o.still, left+(wide-fw)/2, top+(high-fh)/2, fw, fh)
	} else if from, x, y, w, h := o.source(); w >= 1 && h >= 1 && !run.stopped {
		pen.Call("drawImage", from, x, y, w, h, left, top, wide, high)
	}
	if dim > 0 {
		pen.Set("globalAlpha", min(dim/100, 1))
		pen.Call("fillRect", left, top, wide, high)
		pen.Set("globalAlpha", 1)
	}
}

// size is the shape of the picture, as wide and high as the scene has it.
func (o *looksOutput) size() (w, h float64) {
	_, _, _, w, h = o.source()
	return w, h
}

// frame shows the picture in the window, every frame, and on the monitor.
func (o *looksOutput) frame() {
	if o.window.Truthy() {
		if o.window.Get("closed").Bool() {
			o.off("the window was closed")
		} else {
			o.windowPaint()
		}
	}
	if frameNowMs-o.last < 1000/recPreviewFPS && o.last != 0 || !onScreen.moduleOnScreen(moduleLooks.ID) || layout.resizing {
		return
	}
	o.last, o.lit = frameNowMs, true
	k := js.Global().Get("devicePixelRatio").Float()
	pw, ph := int(o.face.Get("clientWidth").Float()*k), int(o.face.Get("clientHeight").Float()*k)
	if pw < 32 || ph < 32 {
		return
	}
	if o.face.Get("width").Int() != pw || o.face.Get("height").Int() != ph {
		o.face.Set("width", pw)
		o.face.Set("height", ph)
	}
	o.pen.Set("fillStyle", "#000")
	o.pen.Call("fillRect", 0, 0, pw, ph)
	dim := o.dimNow()
	w, h := o.size()
	if fw, fh := lookdeck.Fit(w, h, float64(pw), float64(ph)); fw > 0 {
		o.paint(o.pen, dim, (pw-fw)/2, (ph-fh)/2, fw, fh)
	}
	if o.trouble != "" && frameNowMs-o.told > looksTroubleMS {
		o.trouble = ""
	}
	where := ""
	if o.window.Truthy() {
		where = "to the window, " + strconv.Itoa(o.wide) + " × " + strconv.Itoa(o.high)
	}
	name := ""
	if on := looks.deck.On(); on != lookdeck.PadNone && !looks.elsewhere {
		name = looks.book.Pad(on).Name
	}
	o.pen.Set("font", strconv.Itoa(int(10*k))+"px ui-monospace,Menlo,Consolas,monospace")
	o.pen.Set("fillStyle", "rgba(0,0,0,0.55)")
	o.pen.Call("fillRect", 0, ph-int(16*k), pw, int(16*k))
	o.pen.Set("fillStyle", "#8fe3b0")
	o.pen.Call("fillText", LooksCaption(name, where, o.trouble, dim, o.held), 6*k, float64(ph)-5*k)
}

// windowPaint fills the window with the picture, as large as its shape lets it be.
func (o *looksOutput) windowPaint() {
	k := o.window.Get("devicePixelRatio").Float()
	w, h := o.size()
	fw, fh := lookdeck.Fit(w, h, o.window.Get("innerWidth").Float()*k, o.window.Get("innerHeight").Float()*k)
	if fw == 0 {
		return
	}
	if fw != o.wide || fh != o.high {
		o.wide, o.high = fw, fh
		o.glass.Set("width", fw)
		o.glass.Set("height", fh)
		o.glass.Get("style").Set("width", strconv.FormatFloat(float64(fw)/k, 'f', 3, 64)+"px")
		o.glass.Get("style").Set("height", strconv.FormatFloat(float64(fh)/k, 'f', 3, 64)+"px")
	}
	o.dark = false
	o.paint(o.light, o.dimNow(), 0, 0, fw, fh)
}
