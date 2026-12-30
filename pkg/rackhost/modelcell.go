package rackhost

import (
	"slices"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlhand"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// The MODEL cell (pkg/attractor modelcell_js.go): its upper display and its
// ring say the category, and its lower display and small knob the model of it.

// modelCell is where the parts of the MODEL cell are among the picture's items,
// each -1 for none.
type modelCell struct {
	category, name, pointer int
}

// findModelCell finds the parts of MODEL cell id in box, among items lo to hi.
func (r *Rack) findModelCell(id string, box [4]float64, lo, hi int) {
	m := modelCell{-1, -1, -1}
	for _, i := range r.partsIn(box, lo, hi) {
		it := r.pic.Items[i]
		if it == nil || !inside(it, box) {
			continue
		}
		switch {
		case it.Pointer() && it.W < stepKnobUnder && it.RingOut == 0:
			m.pointer = i
		case it.FontFace != "dmd" || it.Vertical != 0 || r.onButton(it):
		case it.Y+it.H/2 < box[1]+box[3]/2:
			m.category = i
		default:
			m.name = i
		}
	}
	if r.modelAt == nil {
		r.modelAt = map[string]modelCell{}
	}
	r.modelAt[id] = m
	if m.name >= 0 {
		r.reads[id] = readout{item: m.name}
	}
}

// modelCellTurn has the MODEL cell say the category that c is on, and points the
// small knob at the model in it.
func (r *Rack) modelCellTurn(c *racktui.Control) {
	m, ok := r.modelAt[c.ID]
	if ok && m.category >= 0 {
		r.write(m.category, attractor.ModelCategoryShown(c.Value))
	}
	if ok && m.pointer >= 0 {
		under := modelsUnder(c)
		r.point(m.pointer, controlhand.StopDeg(slices.Index(under, c.Value), len(under)))
	}
}

// modelsUnder are the options of c that stand under the heading its value does.
func modelsUnder(c *racktui.Control) (under []string) {
	heading := attractor.ModelCategory(c.Value)
	for _, o := range c.Options {
		if attractor.ModelCategory(o) == heading {
			under = append(under, o)
		}
	}
	return under
}

// ringPlace is which of how many positions a selector's ring has lit for value:
// of the MODEL cell's, the category's.
func (r *Rack) ringPlace(c *racktui.Control, value string) (at, count int) {
	if !r.headed(c.ID) {
		return max(slices.Index(c.Options, value), 0), len(c.Options)
	}
	last := ""
	for i, o := range c.Options {
		if heading := attractor.ModelCategory(o); i == 0 || heading != last {
			last = heading
			count++
		}
		if o == value {
			at = count - 1
		}
	}
	return at, count
}

// modelCellHand is a click on the MODEL cell's lower reset, or a notch of the
// wheel on its small knob. Called with r.mu held.
func (r *Rack) modelCellHand(c *racktui.Control, word, kind string, up bool) (bool, error) {
	switch {
	case word == "steprst" && kind == "click":
		return true, r.set(c.ID, modelTurned(c, attractor.SelectFirst))
	case word == "stepknob" && kind == "wheel":
		return true, r.set(c.ID, stepOption(*c, controlhand.SelectorWheelStep(up)))
	}
	return false, nil
}

// modelTurned is what the MODEL selector c is set to by v, which is a model or,
// from the cell's buttons, which way to turn: round and round, by way of OFF.
func modelTurned(c *racktui.Control, v string) string {
	switch v {
	case attractor.SelectNext:
		return stepOption(*c, 1)
	case attractor.SelectPrevious:
		return stepOption(*c, -1)
	case attractor.SelectFirst:
		if under := modelsUnder(c); len(under) > 0 {
			return under[0]
		}
		return c.Value
	case attractor.SelectHome:
		return defaultOf(c)
	}
	return v
}
