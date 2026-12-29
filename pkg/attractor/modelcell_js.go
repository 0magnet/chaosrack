//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"strconv"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/controlhand"
	"github.com/0magnet/chaosrack/pkg/dom"
)

// The MODEL cell, a standard cell like the ones beside it: the encoder turns
// through the categories and the small knob through the models of the one it is
// on, each named on its own display. A press on a display, or a finger's tap on
// its knob, opens its list; one on the cell's name lists every model.

// buildBayRotary is the cell that picks which of this bay's models plays.
func buildBayRotary(label string, bay int, modes []string) js.Value {
	rackBays = append(rackBays, bayRecord{Label: label, N: bay, Modes: modes})
	cats := rowCategories(label)

	cell := dom.Doc.Call("createElement", "div")
	cell.Set("className", "punit catcell")
	cell.Call("setAttribute", "data-no-drag", "")
	cell.Set("title", doc("bay-model-cell"))
	top := dom.Doc.Call("createElement", "span")
	top.Set("className", "punit-top")
	lbl := dom.Doc.Call("createElement", "span")
	lbl.Set("className", "u-lbl")
	lbl.Set("textContent", "model")
	top.Call("appendChild", lbl)
	cell.Call("appendChild", top)

	// The categories: OFF at the bottom of the ring, which is endless, between
	// the last and the first.
	catSel := dom.Doc.Call("createElement", "select")
	catSel.Set("id", bayCatSelectID(label, bay))
	catSel.Set("title", doc("bay-category"))
	catSel.Get("style").Set("display", "none")
	catSel.Call("setAttribute", "data-endless", "")
	names := []string{categoryOffLabel}
	optionAdd(catSel, "", categoryOffLabel)
	for _, c := range cats {
		optionAdd(catSel, c, c)
		names = append(names, categoryDisplayName(c))
	}
	catSel.Set("value", cats[0])
	settingNames[bayCatSelectID(label, bay)] = names
	cell.Call("setAttribute", "data-param", bayCatSelectID(label, bay))

	// The models of the category the ring is on.
	sel := dom.Doc.Call("createElement", "select")
	sel.Set("id", baySelectID(label, bay))
	sel.Set("title", doc("bay-model"))
	sel.Get("style").Set("display", "none")
	fillBayOptions(sel, modesOfCategory(modes, cats[0]))

	trioPrograms[bayCatSelectID(label, bay)] = modelTrio(label, bay)
	cell.Call("appendChild", catSel) // the one select there is as the part is made
	picker := bayPicker(label, bay, sel, cats, modes)
	resetButton(cell, picker, "model", func() { onBayPick(label, bay, modelHome()) })
	bankPosition(cell)
	cell.Call("appendChild", sel)
	cell.Call("appendChild", picker)
	displayTapAdd(cell.Call("querySelector", ".punit-top .ledpickwrap"), catSel)
	modelSmallKnobMount(cell, sel)
	everyModelListMount(cell, picker)

	selOverflow[baySelectID(label, bay)] = func(dir int) { onBayModelOverflow(label, bay, dir) }
	dom.On(catSel, "change", func(js.Value, []js.Value) any {
		onBayCategory(label, bay)
		return nil
	})
	dom.On(sel, "change", func(js.Value, []js.Value) any {
		onBayRotary(label, bay)
		return nil
	})
	return cell
}

// optionAdd puts an option at the end of select or optgroup sel.
func optionAdd(sel js.Value, value, text string) js.Value {
	o := dom.Doc.Call("createElement", "option")
	o.Set("value", value)
	o.Set("textContent", text)
	sel.Call("appendChild", o)
	return o
}

// modelHome is the model the rack opens on.
func modelHome() string {
	if audioRack {
		return audioRackStartModel
	}
	return defaultMode
}

// modelTrio is the MODEL cell's buttons: + and − step the models as the small
// knob does, and 0 goes to the first of the category, lit while there.
func modelTrio(label string, bay int) trioProgram {
	id, all := baySelectID(label, bay), baySelectID(label, bay)+"-all"
	return trioProgram{
		help: []string{doc("trio.bay-model=0"), doc("trio.bay-model=1"), doc("trio.bay-model=2")},
		sets: [][]string{{all + "=" + SelectNext}, {all + "=" + SelectFirst}, {all + "=" + SelectPrevious}},
		press: func(i int) {
			if i == 1 {
				stepSelect(id, 0)
				return
			}
			selStep(dom.Doc.Call("getElementById", id), 1-i, false)
		},
		lit: func() int {
			if selectAt(id) == 0 {
				return 1
			}
			return -1
		},
		drive: []string{id},
	}
}

// modelSmallKnobMount gives cell its lower row: the small knob, which turns
// through sel's models, their name and the reset to the first of them.
func modelSmallKnobMount(cell, sel js.Value) {
	for _, dark := range []string{".u-step", ".stepknob", ".steprst"} {
		cell.Call("querySelector", dark).Call("remove")
	}
	name := dom.Doc.Call("createElement", "span")
	name.Set("className", "u-step u-name")
	win := dotDisplayN("", false, bankValChars)
	name.Call("appendChild", win)
	cell.Call("appendChild", name)
	ledPick(win, sel)
	displayTapAdd(win.Get("parentNode"), sel)
	nameScroll(win, sel)

	knob := dom.Doc.Call("createElement", "span")
	knob.Set("className", "stepknob")
	knob.Set("title", doc("bay-model-knob"))
	knob.Call("setAttribute", "data-no-drag", "")
	ptr := dom.Doc.Call("createElement", "i")
	knob.Call("appendChild", ptr)
	knob.Set("knobSel", sel) // whose list a finger's tap on it opens (knobTapAdd)
	knobTapAdd(knob)
	cell.Call("appendChild", knob)
	point := func() {
		turnPtr(ptr, controlhand.StopDeg(sel.Get("selectedIndex").Int(), sel.Get("options").Length()))
	}
	point()
	onShown(sel, "smallknob", point)
	modelSmallKnobTurns(knob, sel)

	rst := dom.Doc.Call("createElement", "button")
	rst.Set("className", "rst steprst")
	rst.Set("title", doc("bay-model-first"))
	rst.Set("textContent", "↺")
	dom.On(rst, "click", func(js.Value, []js.Value) any {
		stepSelect(sel.Get("id").String(), 0)
		return nil
	})
	cell.Call("appendChild", rst)
}

// modelSmallKnobTurns has the wheel, the arrow keys and a drag up or down turn
// knob, down and on through the list. A drag names each model it passes and
// draws the one it rests on.
func modelSmallKnobTurns(knob, sel js.Value) {
	step := func(up bool) { selStep(sel, controlhand.SelectorWheelStep(up), false) }
	knob.Call("addEventListener", "wheel", dom.FuncOf(func(_ js.Value, a []js.Value) any {
		a[0].Call("preventDefault")
		a[0].Call("stopPropagation")
		step(a[0].Get("deltaY").Float() < 0)
		return nil
	}), map[string]any{"passive": false})
	registerKnobHover(knob, step)

	var turn *bayTurn
	var from float64
	moved := false
	dom.On(knob, "pointerdown", func(_ js.Value, a []js.Value) any {
		e := a[0]
		if !onKnobTap(e) {
			e.Call("preventDefault")
		}
		e.Call("stopPropagation")
		turn, from, moved = bayTurnOf(sel), e.Get("clientY").Float(), false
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

// everyModelListMount lays the list of every model, by category, over the
// cell's name.
func everyModelListMount(cell, picker js.Value) {
	wrap, of := dom.Doc.Call("createElement", "span"), dom.Doc.Call("createElement", "i")
	wrap.Set("className", "ledpickwrap legendpick")
	pick := dom.Doc.Call("createElement", "select")
	pick.Set("className", "ledpick")
	wrap.Call("appendChild", of)
	wrap.Call("appendChild", pick)
	cell.Call("appendChild", wrap)
	ledPickFor(of, picker)
	ledPickWire()
}

// nameScroll keeps display win at the name of the option sel is on. A name
// longer than the display scrolls through it a character at a time, as a
// character module does, after a rest at its start.
func nameScroll(win, sel js.Value) {
	var loop []rune
	at, rest := 0, 0
	show := func() {
		out := make([]rune, bankValChars)
		for i := range out {
			out[i] = loop[(at+i)%len(loop)]
		}
		setDotText(win, string(out))
	}
	renamed := func() {
		name := categoryOffLabel // on no position: the bay is off
		if i := sel.Get("selectedIndex").Int(); i >= 0 {
			name = displayText(sel.Get("options").Index(i).Get("text").String())
		}
		if loop = nil; len([]rune(name)) <= bankValChars {
			setDotText(win, name)
			return
		}
		loop, at, rest = []rune(name+"   "), 0, marqueeHold
		show()
	}
	renamed()
	onShown(sel, "name", renamed)
	pclock.onTick(func() {
		switch {
		case len(loop) == 0:
			return
		case rest > 0:
			rest--
			return
		}
		if at = (at + 1) % len(loop); at == 0 {
			rest = marqueeHold
		}
		show()
	})
}

// marqueeHold is how many ticks of the panel's clock (panelclock.go) a
// scrolling name rests at its start.
const marqueeHold = 7

// optionCount writes how many of the bank's controls o's model has after its
// name in the list, leaving the option's own text to the display.
func optionCount(o js.Value) {
	name := o.Get("textContent").String()
	o.Set("label", name+strings.Repeat("\u00a0", max(2, optionCountColumn-len([]rune(name))))+strconv.Itoa(bankControls[o.Get("value").String()]))
}

// optionCountColumn is the character the counts begin at: past the longest
// names, a few apart.
const optionCountColumn = 29
