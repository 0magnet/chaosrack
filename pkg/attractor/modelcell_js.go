//go:build js && wasm && !canvasonly

package attractor

import (
	"strconv"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
)

// The MODEL cell, a standard cell like the ones beside it: the encoder and the small
// knob turn through the models, on from one category into the next, and the cap in the
// middle of the encoder through the categories. Each is named on its own display. A
// press on the upper lists the categories, and one on the lower or on the cell's name
// every model. So does a finger's tap on either knob.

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
	turn := func() smallKnobTurn {
		if t := bayTurnOf(sel); t != nil {
			return t
		}
		return optionTurn{sel}
	}
	knobShafts[bayCatSelectID(label, bay)] = knobShaft{sel: sel, list: picker, help: doc("bay-model-knob"), turn: turn}
	resetButton(cell, picker, "model", func() { onBayPick(label, bay, modelHome()) })
	bankPosition(cell)
	knobCapShow(cell, doc("bay-category"))
	cell.Call("appendChild", sel)
	cell.Call("appendChild", picker)
	displayTapAdd(cell.Call("querySelector", ".punit-top .ledpickwrap"), catSel)
	small := smallSelector{sel: sel, list: picker, help: doc("bay-model-knob"), resetHelp: doc("bay-model-first")}
	small.reset = func() { stepSelect(sel.Get("id").String(), 0) }
	small.turn = turn
	small.mount(cell)
	everyModelListMount(cell, picker)
	bankPaging.name = cell.Call("querySelector", ".dmdwin.dmdv")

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
// knob does, and 0 turns the page of the bank.
func modelTrio(label string, bay int) trioProgram {
	id, all := baySelectID(label, bay), baySelectID(label, bay)+"-all"
	return pageTurn(trioProgram{
		help:  []string{doc("trio.bay-model=0"), doc("trio.bay-model=1"), doc("trio.bay-model=2")},
		sets:  [][]string{{all + "=" + SelectNext}, {all + "=" + SelectPage}, {all + "=" + SelectPrevious}},
		drive: []string{id},
	}, func(dir int) { selStep(dom.Doc.Call("getElementById", id), dir, false) })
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
