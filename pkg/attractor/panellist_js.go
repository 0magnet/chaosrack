//go:build js && wasm && hybrid

package attractor

import (
	"strconv"
	"syscall/js"

	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/rackcanvas"
)

// The lists of the hybrid page's selectors (panellistopen_js.go), drawn on a canvas over
// the page.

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

func panelListUp() bool { return panelListOpen != nil }

// panelListShow opens list, which is pick's.
func panelListShow(pick js.Value, of panelListOptions, finger bool) {
	list := rackcanvas.OptionSheetList{Labels: of.labels, Headings: of.headings, Chosen: of.chosen, Finger: finger,
		Window: [2]float64{js.Global().Get("innerWidth").Float(), js.Global().Get("innerHeight").Float()},
		Scale:  js.Global().Get("devicePixelRatio").Float(),

		Near: [4]float64{of.near.Get("left").Float(), of.near.Get("top").Float(), of.near.Get("width").Float(), of.near.Get("height").Float()}}
	led := LEDColors[ledColorIndex()]
	for to, hex := range map[*int]string{&list.Ink: led.Col, &list.Ground: led.BG, &list.Border: led.BD} {
		v, _ := strconv.ParseInt(hex[1:], 16, 32) //nolint:errcheck // the table's are all colors
		*to = int(v)
	}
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
		if down, _ := wheelEvent(a[0]).Moved(); down != 0 {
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
			down, _ := wheelEvent(e).Moved()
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
	panelListChosen(l.pick, option)
}
