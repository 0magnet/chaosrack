//go:build js && wasm && !canvasonly

package attractor

import (
	"math/rand/v2"
	"strconv"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
)

// The page's half of RANDOM, MUTATE and the sheet of variations (mutate.go).

var mutations = Mutate{Chance: rand.Float64}

// mutateButtonsShown is what mutateButtonsSync last said.
var mutateButtonsShown string

// mutatePageRack is the page as Mutate asks of it.
type mutatePageRack struct{}

func (mutatePageRack) Model() string     { return run.selectedMode }
func (mutatePageRack) Cells() *GridCells { return &grid.hand.cells }
func (mutatePageRack) CellCount() int    { return grid.n() }

func (mutatePageRack) CellSetting(i int) map[string]string {
	cols, _ := grid.shape()
	set, ok := grid.hand.cells.Promote(grid.sweepNow(), i, grid.n(), cols)
	if !ok {
		return nil
	}
	if grid.hand.cells.Apart(i, run.selectedMode) {
		set[GridModelControl] = grid.hand.cells.OwnModel(i)
	}
	return set
}

func (mutatePageRack) Shown(id string) string {
	if el := dom.Doc.Call("getElementById", id); el.Truthy() {
		return controlValueOf(el)
	}
	if p := paramValue(run.selectedMode, id); p != nil {
		return strconv.FormatFloat(float64(*p), 'g', -1, 32)
	}
	return ""
}

func (mutatePageRack) SetAll(set map[string]string) { gridSetAll(set) }
func (mutatePageRack) SheetShow(on bool)            { setSwitch(MutateSheetID, on) }
func (mutatePageRack) StepKeep(step GridBackStep)   { gridBackKeep(step) }
func (mutatePageRack) Constants(f func())           { f() }

func (mutatePageRack) CellsShow(i int) {
	paths.forget(i)
	grid.modelFollow()
	grid.cellChanged()
	grid.cellsShow()
	son.sync()
	perma.syncPermalinkNow()
}

func (mutatePageRack) FigureStart(frame bool) {
	gpu.staticDirty = true
	resetAttractorState()
	if frame {
		framing.anewWhole()
	}
}

// mutateAmountNow is AMOUNT as a share of a knob's range.
func mutateAmountNow() float64 { return MutateAmount(paramSliderValue(MutateAmountID)) }

// mutatePresses are what the buttons do, by id.
var mutatePresses = map[string]func(){
	MutateRandomID: func() { mutations.Random(mutatePageRack{}) },
	MutateNearID:   func() { mutations.Near(mutatePageRack{}, mutateAmountNow()) },
	MutateTakeID:   func() { mutations.Take(mutatePageRack{}, grid.hand.cells.Cell(), mutateAmountNow()) },
	MutateBackID:   gridBack,
}

// wireMutate builds the buttons under the Monitor's screen and wires AMOUNT,
// beside them. VARY is the first of AMOUNT's three buttons.
func wireMutate() {
	buttons := dom.Doc.Call("getElementById", "mutate-btns")
	if !buttons.Truthy() {
		return
	}
	amount := MutateAmountKnob
	amount.LEDID, amount.ResetID = MutateAmountID+"-led", "rst-"+MutateAmountID
	adoptDescControl(amount)
	trioPrograms[MutateAmountID] = trioProgram{
		keys:     []string{"V", "", ""},
		switches: []string{MutateSheetID},
		help:     []string{doc("trio.mutate-amount=0"), "", ""},
		press: func(i int) {
			if i == 0 && MutateControlRefusal(MutateSheetID, run.selectedMode, &grid.hand.cells) == "" {
				setSwitch(MutateSheetID, !checkedOn(MutateSheetID))
			}
		},
		lits:  func() []bool { return []bool{checkedOn(MutateSheetID), false, false} },
		drive: []string{MutateSheetID},
	}
	holder := moduleHolder(buttons.Get("parentNode"))
	for _, b := range MutatePresses {
		buttons.Call("appendChild", modulePressLabel(pressButton(holder, b.ID, "pushbtn", doc(b.ID), func() {
			if MutateControlRefusal(b.ID, run.selectedMode, &grid.hand.cells) == "" {
				mutatePresses[b.ID]()
			}
		}), b.Label))
	}
	wireSwitch(MutateSheetID, func(on bool) { mutations.SheetSet(mutatePageRack{}, on, mutateAmountNow()) })
	mutateButtonsSync()
}

// mutateButtonsSync darkens the controls that do nothing to the model there is,
// and has their tooltips say why.
func mutateButtonsSync() {
	why, key := map[string]string{}, ""
	for _, id := range [...]string{MutateRandomID, MutateNearID, MutateTakeID, MutateSheetID} {
		why[id] = MutateControlRefusal(id, run.selectedMode, &grid.hand.cells)
		key += why[id] + "|"
	}
	if key == mutateButtonsShown {
		return
	}
	cell := dom.Doc.Call("getElementById", "mutate-amount-cell")
	if !cell.Truthy() || !cell.Call("querySelector", ".trio").Truthy() {
		return // not built yet
	}
	for id, w := range why {
		text := doc(id)
		if id == MutateSheetID {
			text = doc("trio.mutate-amount=0")
		}
		if w != "" {
			text += "\n\n" + docf("mutate-why", "why", w)
		}
		if id == MutateSheetID {
			trioPrograms[MutateAmountID].help[0] = text
			syncTriosIn(cell, ".trio")
			dimTrioButton(MutateAmountID, 0, w != "")
			continue
		}
		dom.Doc.Call("getElementById", id).Set("title", text)
		face := dom.Doc.Call("querySelector", `[data-sets="`+id+`=1"]`)
		face.Set("title", text)
		face.Set("disabled", w != "")
		face.Get("parentNode").Get("classList").Call("toggle", "mutate-dead", js.ValueOf(w != ""))
	}
	mutateButtonsShown = key
}
