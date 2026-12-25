//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"strconv"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
)

// Two fingers spread on the panel draw the rack bigger, and closed smaller:
// the panel alone, neither the model nor the page. The size is kept across
// loads. Closed to near its own size the rack goes back to it exactly, and so
// it does for two quick taps with two fingers.

// panelZoomKey is where the page keeps the size, beside the dock's.
const panelZoomKey = "wasmstuff-panelzoom"

// How small and how big the rack is drawn, of the size that fits the panel.
const (
	panelZoomLeast = 0.5
	panelZoomMost  = 4.0
	// panelZoomNotch is how near its own size it snaps to it.
	panelZoomNotch = 0.06
)

const (
	// panelPinchTogether is how soon after the first finger, in ms, the
	// second makes a pinch of two where the first is on a knob.
	panelPinchTogether = 250.0
	panelPinchTap      = 500.0 // the longest tap, and the wait for its second
)

// panelPinchSel is the panel, and panelPlaySel what two fingers play on it.
const (
	panelPinchSel = ".rack-window,#controls-panel,.cp-ctx"
	panelPlaySel  = "[data-midi],[data-drum],[data-tmc],.rack-bar"
)

// panelZoomed is zoom within its limits, and on its notch if near it.
func panelZoomed(zoom float64) float64 {
	if math.IsNaN(zoom) || math.Abs(zoom-1) < panelZoomNotch {
		return 1
	}
	return min(max(zoom, panelZoomLeast), panelZoomMost)
}

// panelZoomSet draws the rack at zoom.
func panelZoomSet(zoom float64) {
	if zoom == layout.zoom {
		return
	}
	layout.zoom = zoom
	if f := rackFrame(); f.Truthy() {
		fitFrameToWidth(f)
	}
}

// panelPinch is two fingers on the panel.
type panelPinch struct {
	on       bool
	ids      [2]int
	scroller js.Value
	x, y     float64 // the middle of them, now
	apart    float64 // and how far apart they are
	apart0   float64 // as they began
	zoom0    float64
	began    float64
	moved    bool
	tappedAt float64 // when two fingers last tapped
	asked    bool    // a frame is on its way
	draw     js.Func // that frame's work
}

var pinch panelPinch

// read is where the pinch's fingers are among touches, if both are.
func (p *panelPinch) read(touches js.Value) bool {
	var at [2]js.Value
	for i := range touches.Length() {
		for j, id := range p.ids {
			if t := touches.Index(i); t.Get("identifier").Int() == id {
				at[j] = t
			}
		}
	}
	if !at[0].Truthy() || !at[1].Truthy() {
		return false
	}
	ax, ay := at[0].Get("clientX").Float(), at[0].Get("clientY").Float()
	bx, by := at[1].Get("clientX").Float(), at[1].Get("clientY").Float()
	p.x, p.y, p.apart = (ax+bx)/2, (ay+by)/2, max(math.Hypot(ax-bx, ay-by), 1)
	return true
}

// begin starts a pinch if touches are two fingers on the panel, and not two
// on knobs or on keys.
func (p *panelPinch) begin(touches js.Value, now float64) bool {
	if phone.on || touches.Length() != 2 {
		return false
	}
	for i := range 2 {
		el := touches.Index(i).Get("target")
		if !touchClosest(el, panelPinchSel).Truthy() || touchClosest(el, panelPlaySel).Truthy() {
			return false
		}
	}
	on := 0
	for _, h := range touchHolds {
		if h.on {
			on++
		}
		if on > 1 || now-h.at > panelPinchTogether {
			return false // a knob in each hand, or in the first
		}
	}
	for id, h := range touchHolds {
		// Not a turn after all.
		h.knob.Call("dispatchEvent", js.Global().Get("PointerEvent").New("pointercancel", map[string]any{
			"bubbles": true, "pointerId": id, "pointerType": "touch",
		}))
	}
	f := rackFrame()
	if !f.Truthy() {
		return false
	}
	p.scroller = scrollBox(f)
	p.ids = [2]int{touches.Index(0).Get("identifier").Int(), touches.Index(1).Get("identifier").Int()}
	p.read(touches)
	p.on, p.moved, p.began = true, false, now
	p.apart0, p.zoom0 = p.apart, layout.zoom
	return true
}

// step draws the rack as the fingers now have it, what was between them
// still between them.
func (p *panelPinch) step(wasX, wasY float64) {
	f := rackFrame()
	if !f.Truthy() {
		return
	}
	r := f.Call("getBoundingClientRect")
	left, top, width := r.Get("left").Float(), r.Get("top").Float(), r.Get("width").Float()
	panelZoomSet(panelZoomed(p.zoom0 * p.apart / p.apart0))
	r = f.Call("getBoundingClientRect")
	k := r.Get("width").Float() / max(width, 1)
	p.scroller.Set("scrollLeft", p.scroller.Get("scrollLeft").Float()+r.Get("left").Float()+k*(wasX-left)-p.x)
	p.scroller.Set("scrollTop", p.scroller.Get("scrollTop").Float()+r.Get("top").Float()+k*(wasY-top)-p.y)
}

// end lets go of the rack, and keeps its size.
func (p *panelPinch) end(now float64) {
	p.on = false
	if p.moved || now-p.began > panelPinchTap {
		lsSet(panelZoomKey, strconv.FormatFloat(layout.zoom, 'f', 3, 64))
		return
	}
	if p.began-p.tappedAt < panelPinchTap {
		panelZoomSet(1)
		lsSet(panelZoomKey, "1")
	}
	p.tappedAt = now
}

// panelZoomRestore is the size the rack was last left at.
func panelZoomRestore() {
	if v, ok := lsGet(panelZoomKey); ok {
		if z, err := strconv.ParseFloat(v, 64); err == nil {
			panelZoomSet(panelZoomed(z))
		}
	}
}

// wirePanelPinch listens for two fingers on the panel. Called once from Run.
func wirePanelPinch() {
	p := &pinch
	now := func(e js.Value) float64 { return e.Get("timeStamp").Float() }
	fromX, fromY := 0.0, 0.0 // the middle, as last drawn
	p.draw = js.FuncOf(func(js.Value, []js.Value) any {
		p.asked = false
		if p.on {
			p.step(fromX, fromY)
			fromX, fromY = p.x, p.y
		}
		return nil
	})
	listen := func(name string, fn func(e js.Value)) {
		dom.Doc.Call("addEventListener", name, js.FuncOf(func(_ js.Value, a []js.Value) any {
			fn(a[0])
			return nil
		}), map[string]any{"capture": true, "passive": false})
	}
	listen("touchstart", func(e js.Value) {
		if p.on {
			p.end(now(e)) // a third finger
			return
		}
		if p.begin(e.Get("touches"), now(e)) {
			e.Call("preventDefault")
			fromX, fromY = p.x, p.y
		}
	})
	listen("touchmove", func(e js.Value) {
		if !p.on || !p.read(e.Get("touches")) {
			return
		}
		if e.Get("cancelable").Bool() {
			e.Call("preventDefault")
		}
		if !p.moved && math.Abs(p.apart-p.apart0) < touchTapMost && math.Hypot(p.x-fromX, p.y-fromY) < touchTapMost {
			return
		}
		p.moved = true
		if !p.asked {
			p.asked = true
			js.Global().Call("requestAnimationFrame", p.draw)
		}
	})
	for _, ev := range []string{"touchend", "touchcancel"} {
		listen(ev, func(e js.Value) {
			if p.on && !p.read(e.Get("touches")) {
				p.end(now(e))
			}
		})
	}
	// WebKit's own pinch, of the page, which touch-action:pan-x pan-y on the
	// panel should rule out already.
	listen("gesturestart", func(e js.Value) {
		if touchClosest(e.Get("target"), panelPinchSel).Truthy() {
			e.Call("preventDefault")
		}
	})
}
