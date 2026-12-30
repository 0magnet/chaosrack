//go:build js && wasm && hybrid

package attractor

import (
	"math"
	"strconv"
	"syscall/js"

	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/controlhand"
	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/rackcanvas"
)

// The lists of the hybrid page's selectors, drawn on a canvas over the page.
// Each is a select's of the panel (selectorfinger_js.go), whose own list the
// browser is kept from opening by a press. The keyboard still opens that one.

// panelListSel is a select of the panel.
const panelListSel = rackFrameSel + " select"

// panelList is the open list.
type panelList struct {
	sheet  *rackcanvas.OptionSheet
	pick   js.Value // the select it is of
	shade  js.Value // what keeps presses from the page
	canvas js.Value
	scale  float64
	closed bool // it waits for the press that closed it to end
	draw   js.Func
	key    js.Func
}

var panelListOpen *panelList

// panelListKeys are the keys a list answers.
var panelListKeys = map[string]glterm.Key{
	"Escape": glterm.KeyEscape, "Enter": glterm.KeyEnter, "ArrowUp": glterm.KeyUp, "ArrowDown": glterm.KeyDown,
	"PageUp": glterm.KeyPageUp, "PageDown": glterm.KeyPageDown, "Home": glterm.KeyHome, "End": glterm.KeyEnd,
}

// wirePanelLists has a press on a select of the panel open its list here.
func wirePanelLists() {
	listen := func(name string, fn func(e js.Value)) {
		dom.Doc.Call("addEventListener", name, js.FuncOf(func(_ js.Value, a []js.Value) any {
			fn(a[0])
			return nil
		}), map[string]any{"capture": true, "passive": false})
	}
	listen("mousedown", func(e js.Value) {
		if pick := touchClosest(e.Get("target"), panelListSel); pick.Truthy() && e.Get("button").Int() == 0 {
			e.Call("preventDefault")
			panelListOf(pick, false)
		}
	})
	var downX, downY float64
	listen("touchstart", func(e js.Value) {
		t := e.Get("changedTouches").Index(0)
		downX, downY = t.Get("clientX").Float(), t.Get("clientY").Float()
	})
	listen("touchend", func(e js.Value) {
		pick, t := touchClosest(e.Get("target"), panelListSel), e.Get("changedTouches").Index(0)
		if !pick.Truthy() || e.Get("defaultPrevented").Bool() || !e.Get("cancelable").Bool() || e.Get("touches").Length() > 0 {
			return
		}
		// No mousedown after it: that would open the browser's list.
		e.Call("preventDefault")
		if math.Hypot(t.Get("clientX").Float()-downX, t.Get("clientY").Float()-downY) <= touchTapMost {
			panelListOf(pick, true)
		}
	})
}

// panelListOf opens pick's list, with rows for a finger or for the mouse.
func panelListOf(pick js.Value, finger bool) {
	options := pick.Get("options")
	if panelListOpen != nil || options.Length() == 0 || pick.Get("disabled").Bool() {
		return
	}
	list := rackcanvas.OptionSheetList{Chosen: pick.Get("selectedIndex").Int(), Finger: finger,
		Window: [2]float64{js.Global().Get("innerWidth").Float(), js.Global().Get("innerHeight").Float()},
		Scale:  js.Global().Get("devicePixelRatio").Float()}
	grouped := false
	for i := range options.Length() {
		o, heading := options.Index(i), ""
		if p := o.Get("parentElement"); p.Get("tagName").String() == "OPTGROUP" {
			heading, grouped = p.Get("label").String(), true
		}
		list.Labels = append(list.Labels, o.Get("label").String())
		list.Headings = append(list.Headings, heading)
	}
	if !grouped {
		list.Headings = nil
	}
	r := pick.Call("getBoundingClientRect")
	list.Near = [4]float64{r.Get("left").Float(), r.Get("top").Float(), r.Get("width").Float(), r.Get("height").Float()}
	sheet, err := rackcanvas.OptionSheetNew(list)
	if err != nil {
		panelCanvasProblem(err)
		return
	}
	l := &panelList{sheet: sheet, pick: pick, scale: list.Scale}
	panelListOpen = l
	l.show()
}

// show puts the list on the page.
func (l *panelList) show() {
	l.shade = dom.Doc.Call("createElement", "div")
	l.shade.Set("className", "panel-list")
	l.canvas = dom.Doc.Call("createElement", "canvas")
	l.shade.Call("appendChild", l.canvas)
	at := l.sheet.Rect()
	l.canvas.Set("width", at.Dx())
	l.canvas.Set("height", at.Dy())
	st := l.canvas.Get("style")
	for name, v := range map[string]int{"left": at.Min.X, "top": at.Min.Y, "width": at.Dx(), "height": at.Dy()} {
		st.Set(name, strconv.FormatFloat(float64(v)/l.scale, 'f', -1, 64)+"px")
	}
	for name, action := range map[string]glterm.Action{"pointerdown": glterm.Press, "pointermove": glterm.Move, "pointerup": glterm.Release, "pointercancel": glterm.Release} {
		dom.On(l.shade, name, func(_ js.Value, a []js.Value) any {
			l.pointer(a[0], glterm.ButtonLeft, action)
			return nil
		})
	}
	dom.On(l.shade, "touchstart", func(_ js.Value, a []js.Value) any {
		a[0].Call("preventDefault")
		return nil
	})
	dom.On(l.shade, "wheel", func(_ js.Value, a []js.Value) any {
		a[0].Call("preventDefault")
		if down, _ := controlhand.WheelMoved(a[0]); down != 0 {
			l.pointer(a[0], glterm.WheelDown, glterm.Press)
		}
		return nil
	})
	l.key = js.FuncOf(func(_ js.Value, a []js.Value) any {
		if k, ok := panelListKeys[a[0].Get("key").String()]; ok && !l.closed {
			a[0].Call("preventDefault")
			a[0].Call("stopImmediatePropagation")
			l.sheet.Key(k)
			l.settle(true)
		}
		return nil
	})
	js.Global().Call("addEventListener", "keydown", l.key, true)
	dom.Doc.Get("body").Call("appendChild", l.shade)
	l.draw = js.FuncOf(func(js.Value, []js.Value) any {
		if l.closed {
			return nil
		}
		if img := l.sheet.Draw(); img != nil {
			l.canvas.Call("getContext", "2d").Call("putImageData", imageDataOf(img.Pix, img.Rect.Dx()), 0, 0)
		}
		js.Global().Call("requestAnimationFrame", l.draw)
		return nil
	})
	l.draw.Invoke()
}

// pointer hands the list the event e, as what action does with button.
func (l *panelList) pointer(e js.Value, button glterm.Button, action glterm.Action) {
	if !l.closed {
		m := glterm.MouseEvent{X: float32(e.Get("clientX").Float() * l.scale), Y: float32(e.Get("clientY").Float() * l.scale), Button: button, Action: action}
		if button == glterm.WheelDown {
			down, _ := controlhand.WheelMoved(e)
			m.Scroll = float32(down * l.scale)
		} else if e.Get("pointerType").String() != "mouse" {
			m.Mods = rackcanvas.ModFinger
		}
		l.sheet.Pointer(m)
	}
	l.settle(action == glterm.Release)
}

// settle chooses what was chosen, and takes a closed list off the page once
// the press that closed it is over, which would go on to what is under it.
func (l *panelList) settle(pressOver bool) {
	option, closed := l.sheet.Closed()
	if !closed {
		return
	}
	if !l.closed {
		l.closed = true
		l.canvas.Get("style").Set("display", "none")
	}
	if !pressOver || panelListOpen != l {
		return
	}
	panelListOpen = nil
	js.Global().Call("removeEventListener", "keydown", l.key, true)
	var gone js.Func
	gone = js.FuncOf(func(js.Value, []js.Value) any {
		l.shade.Call("remove")
		l.key.Release()
		l.draw.Release()
		gone.Release()
		return nil
	})
	js.Global().Call("setTimeout", gone, 50)
	if option >= 0 {
		l.pick.Set("selectedIndex", option)
		dom.Fire(l.pick, "input")
		dom.Fire(l.pick, "change")
	}
}
