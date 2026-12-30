//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/controlhand"
	"github.com/0magnet/chaosrack/pkg/dom"
)

// smallKnobTurn is a drag on a small knob as it goes on: a step on, a rest, and
// the end of it, taken away or not.
type smallKnobTurn interface {
	step(dir int)
	settleSoon()
	lifted(taken bool)
}

// smallSelector is a selector on a standard cell's lower row, in the place of a
// step: the small knob turns through sel, its name is on the display beside it, and
// the ↺ goes back. help and resetHelp are what those two say of themselves.
type smallSelector struct {
	sel             js.Value
	list            js.Value // what its display and a finger's tap open, where that is not sel
	help, resetHelp string
	resetID         string
	reset           func() // nil where the control's own description wires resetID
	turn            func() smallKnobTurn
}

// optionTurn is the drag of a selector that needs no more than its steps.
type optionTurn struct{ sel js.Value }

func (t optionTurn) step(dir int) { selStep(t.sel, dir, false) }
func (t optionTurn) settleSoon()  {}
func (t optionTurn) lifted(bool)  {}

// smallSelectorOf is control d on the lower row of the cell it is inside. The
// select goes in the knob, which is then the control's part for a front end
// without the page.
func smallSelectorOf(d *ControlDesc) (s smallSelector) {
	s.sel, _ = d.selectorParts()
	s.sel.Set("value", d.SelectDef)
	s.help, s.resetHelp, s.resetID = d.help(), docf("reset", "label", d.Label), "rst-"+d.ID
	s.turn = func() smallKnobTurn { return optionTurn{s.sel} }
	return s
}

// mount gives cell its lower row, and is the knob on it.
func (s smallSelector) mount(cell js.Value) js.Value {
	cell.Get("classList").Call("add", "smallsel")
	list := s.list
	if !list.Truthy() {
		list = s.sel
	}
	for _, step := range []string{".u-step", ".stepknob", ".steprst"} {
		cell.Call("querySelector", step).Call("remove")
	}
	name := dom.Doc.Call("createElement", "span")
	name.Set("className", "u-step u-name")
	win := dotDisplayN("", false, bankValChars)
	name.Call("appendChild", win)
	cell.Call("appendChild", name)
	ledPick(win, list)
	displayTapAdd(win.Get("parentNode"), list)
	nameScroll(win, s.sel)

	knob := dom.Doc.Call("createElement", "span")
	knob.Set("className", "stepknob")
	knob.Set("title", s.help)
	knob.Call("setAttribute", "data-no-drag", "")
	ptr := dom.Doc.Call("createElement", "i")
	knob.Call("appendChild", ptr)
	knob.Set("knobSel", list) // whose list a finger's tap on it opens (knobTapAdd)
	knobTapAdd(knob)
	cell.Call("appendChild", knob)
	point := func() {
		turnPtr(ptr, controlhand.StopDeg(s.sel.Get("selectedIndex").Int(), s.sel.Get("options").Length()))
	}
	point()
	onShown(s.sel, "smallknob", point)
	s.turns(knob)

	rst := dom.Doc.Call("createElement", "button")
	rst.Set("className", "rst steprst")
	rst.Set("title", s.resetHelp)
	rst.Set("textContent", "↺")
	if s.resetID != "" {
		rst.Set("id", s.resetID)
	}
	if s.reset != nil {
		dom.On(rst, "click", func(js.Value, []js.Value) any {
			s.reset()
			return nil
		})
	}
	cell.Call("appendChild", rst)
	return knob
}

// turns has the wheel, the arrow keys and a drag up or down turn knob, down and on
// through the list. A drag names each option it passes; a model is drawn once it
// rests there.
func (s smallSelector) turns(knob js.Value) {
	step := func(up bool) { selStep(s.sel, controlhand.SelectorWheelStep(up), false) }
	knob.Call("addEventListener", "wheel", dom.FuncOf(func(_ js.Value, a []js.Value) any {
		a[0].Call("preventDefault")
		a[0].Call("stopPropagation")
		if n := wheelNotch(a[0]); n != 0 {
			step(n > 0)
		}
		return nil
	}), map[string]any{"passive": false})
	registerKnobHover(knob, step)

	var turn smallKnobTurn
	var from float64
	moved := false
	dom.On(knob, "pointerdown", func(_ js.Value, a []js.Value) any {
		e := a[0]
		if !onKnobTap(e) {
			if !knobTakes(e, func() { controlHome(s.sel) }) {
				return nil
			}
			e.Call("preventDefault")
		}
		e.Call("stopPropagation")
		turn, from, moved = s.turn(), e.Get("clientY").Float(), false
		return nil
	})
	onPointerMove(func(e js.Value) {
		if turn == nil {
			return
		}
		y := e.Get("clientY").Float()
		for ; math.Abs(y-from) >= controlhand.StepDragPx; moved = true {
			dir := 1
			if y < from {
				dir = -1
			}
			turn.step(dir)
			from += float64(dir) * controlhand.StepDragPx
		}
		if moved {
			turn.settleSoon()
		}
	})
	for _, ev := range []string{"pointerup", "pointercancel"} {
		dom.Doc.Call("addEventListener", ev, dom.FuncOf(func(_ js.Value, a []js.Value) any {
			if turn != nil {
				touchTurned = touchTurned || moved && fingerOf(a[0])
				turn.lifted(ev == "pointercancel")
				turn = nil
			}
			return nil
		}))
	}
}
