package rackhost

import (
	"errors"
	"maps"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// The rack's half of RANDOM, MUTATE and the sheet of variations
// (attractor/mutate.go).

// mutateRack is the rack as attractor.Mutate asks of it. All of it is called with
// r.mu held.
type mutateRack struct{ r *Rack }

func (m mutateRack) Model() string                           { return m.r.grid.model }
func (m mutateRack) Cells() *attractor.GridCells             { return &m.r.grid.hand.cells }
func (m mutateRack) CellCount() int                          { return attractor.GridCount(float32(m.r.number("view-n"))) }
func (m mutateRack) StepKeep(step attractor.GridBackStep)    { m.r.gridBackKeep(step) }
func (m mutateRack) Constants(f func())                      { m.r.params.Copy().Use(f) }
func (m mutateRack) CellSetting(i int) (s map[string]string) { return m.r.cellSetting(i) }

// SetAll has the model under GridModelControl, whatever its knob is called here.
func (m mutateRack) SetAll(set map[string]string) {
	if v, ok := set[attractor.GridModelControl]; ok && m.r.selector != attractor.GridModelControl {
		set = maps.Clone(set)
		delete(set, attractor.GridModelControl)
		set[m.r.selector] = v
	}
	m.r.gridSetAll(set)
}

func (m mutateRack) Shown(id string) string {
	if id == attractor.GridModelControl {
		return m.r.model()
	}
	if i, ok := m.r.byID[id]; ok {
		return m.r.ctls[i].Value
	}
	return ""
}

func (m mutateRack) SheetShow(on bool) {
	v := "0"
	if on {
		v = "1"
	}
	_ = m.r.set(attractor.MutateSheetID, v) //nolint:errcheck // a rack without the switch has no sheet
}

func (m mutateRack) CellsShow(i int) {
	anew := uint32(1<<attractor.GridMax - 1)
	if i >= 0 {
		anew = 1 << i
	}
	m.r.grid.hand.pathsAnew.Or(anew)
	m.r.cellsShow()
}

func (m mutateRack) FigureStart(frame bool) {
	m.r.trailAnew.Store(true)
	m.r.refigure.Store(true)
	if frame {
		m.r.frameAnew()
	}
}

// cellSetting is every control that differs in cell i, nil past the end of a
// sweep. Called with r.mu held.
func (r *Rack) cellSetting(i int) map[string]string {
	g := r.gridNow(0, 0)
	set, ok := g.cells.Promote(g.sweep, i, g.n, g.cols)
	if !ok {
		return nil
	}
	if g.cells.Apart(i, r.grid.model) {
		set[attractor.GridModelControl] = g.cells.OwnModel(i)
	}
	return set
}

// mutateSet is a press or a turn of one of the controls, and handled is false for
// any other. Called with r.mu held.
func (r *Rack) mutateSet(id, v string) (handled bool) {
	rack, amount := mutateRack{r}, attractor.MutateAmount(r.number(attractor.MutateAmountID))
	switch id {
	case attractor.MutateSheetID:
		r.mutate.SheetSet(rack, v != "0", amount)
		return true
	case attractor.MutateRandomID, attractor.MutateNearID, attractor.MutateTakeID, attractor.MutateBackID:
	default:
		return false
	}
	if v == "0" {
		return true // springing back
	}
	switch id {
	case attractor.MutateRandomID:
		r.mutate.Random(rack)
	case attractor.MutateNearID:
		r.mutate.Near(rack, amount)
	case attractor.MutateTakeID:
		r.mutate.Take(rack, r.grid.hand.cells.Cell(), amount)
	case attractor.MutateBackID:
		r.gridBack()
	}
	_ = r.set(id, "0") //nolint:errcheck // the switch's own value
	return true
}

// gridSetAll sets controls as a hand does: the grid's size first, as a link's
// are, so that a promoted cell's values land on the one cell left, and then the
// model. Called with r.mu held.
func (r *Rack) gridSetAll(set map[string]string) {
	if v, ok := set["view-n"]; ok {
		_ = r.set("view-n", v) //nolint:errcheck // a value the dial has
	}
	if v, ok := set[r.selector]; ok {
		_ = r.playModel(v) //nolint:errcheck // a model a cell had
	}
	for id, v := range set {
		if id != "view-n" && id != r.selector {
			_ = r.set(id, v) //nolint:errcheck // a value the control had
		}
	}
}

// sheetLinked sets whether the cells are variations, and leaves them as they are.
// Called with r.mu held.
func (r *Rack) sheetLinked(on bool) {
	r.mutate.SheetLinked(on)
	v := 0
	if on {
		v = 1
	}
	r.standAt(attractor.MutateSheetID, strconv.Itoa(v))
}

// settled is value as control c holds it, or why it cannot be, a button of these
// that does nothing to the model there is included. Called with r.mu held.
func (r *Rack) settled(c *racktui.Control, value string) (string, error) {
	v, err := r.settle(c, value)
	if err == nil && v != "0" {
		if why := attractor.MutateControlRefusal(c.ID, r.grid.model, &r.grid.hand.cells); why != "" {
			return "", errors.New("not on this model: " + why)
		}
	}
	return v, err
}

// trailValues is flowValues for the model's own trail, which starts again if a
// press here has asked for that. Called with r.mu and the scene's lock held.
func (r *Rack) trailValues() map[*float32]float32 {
	if r.trailAnew.Swap(false) {
		r.scene.trail.key = ""
	}
	return r.flowValues()
}
