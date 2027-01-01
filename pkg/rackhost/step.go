package rackhost

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlhand"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// A cell's step and its resets, as the page's (pkg/attractor
// panelbuild_js.go buildStepField). The small knob under a quantity's knob
// sets how far one detent of it moves the value, ten times finer or coarser
// a notch of the wheel or twelve pixels of a drag, its display says the
// step, and the ↺ beside it puts the step back. The ↺ by the value's
// display puts the value back. The catalog marks them "stepknob", "ustep",
// "steprst" and "rst", a reset with the controls it resets after it where
// the page noted them (rackpic collect.js); otherwise the control is the
// cell's.

// handMarks are the marks a click or the wheel acts on here, by their first
// word.
var handMarks = map[string]bool{"rst": true, "rstunder": true, "steprst": true, "stepknob": true}

// handAt is the mark of the smallest part at x, y that a hand acts on
// (handMarks), or "". Called with r.mu held.
func (r *Rack) handAt(x, y float64) string {
	best, area := "", math.Inf(1)
	for _, it := range r.pic.Items {
		if it == nil || x < it.X || x > it.X+it.W || y < it.Y || y > it.Y+it.H {
			continue
		}
		if word, _, _ := strings.Cut(it.Mark, " "); !handMarks[word] {
			continue
		}
		if a := it.W * it.H; a < area {
			best, area = it.Mark, a
		}
	}
	return best
}

// hand does what a click or a wheel notch on a cell's reset or step knob
// does to the cell's control, and reports whether there was one. delta is
// the wheel's, below zero turning up. Called with r.mu held.
func (r *Rack) hand(mark string, x, y float64, kind string, delta float64) (bool, error) {
	word, rest, _ := strings.Cut(mark, " ")
	if word == "rst" && rest != "" && kind == "click" {
		return r.resetAll(r.layerIDs(strings.Fields(rest)...))
	}
	id := r.controlAt(x, y)
	if word == "rstunder" {
		id = r.layerIDs(rest)[0] // whatever box the two knobs of the cell share
	}
	i, ok := r.byID[id]
	if !ok {
		return false, nil
	}
	c := &r.ctls[i]
	rate := r.angleRate(id)
	if attractor.AngleRated(id) {
		rate = c // the small knob is its own
	}
	if rate != nil && (word == "steprst" || word == "stepknob") {
		return true, r.angleRateHand(rate, kind, delta < 0)
	}
	switch {
	case word == "rstunder" && kind == "click":
		return true, r.resetAlone(c)
	case word == "rst" && kind == "click":
		if r.cellRelease(id) {
			return true, nil
		}
		return true, r.reset(c)
	case r.headed(id) && (word == "steprst" || word == "stepknob"):
		return r.modelCellHand(c, word, kind, delta < 0)
	case word == "steprst" && r.smallSelector(c) != nil:
		if kind != "click" {
			return true, nil
		}
		return true, r.reset(r.smallSelector(c))
	case word == "stepknob" && c.IsSelect && kind == "wheel":
		way := attractor.SelectNext
		if delta < 0 {
			way = attractor.SelectPrevious
		}
		return true, r.set(id, selectorTurned(c, way))
	case (word == "steprst" || word == "stepknob") && !r.stepped(c):
		return true, nil // dark, and turning nothing
	case word == "steprst" && kind == "click":
		if base, ok := r.stepBase(id); ok {
			r.stepTo(c, base)
		}
		return true, nil
	case word == "stepknob" && kind == "wheel":
		r.stepTo(c, controlhand.StepDecade(c.Step, delta < 0, c.Min, c.Max))
		return true, nil
	}
	return false, nil
}

// resetAll puts each of the controls ids back to its default, as one
// reset button does several (Zoom's resets Fore too), and reports whether
// any was this rack's.
func (r *Rack) resetAll(ids []string) (bool, error) {
	found := false
	if slices.Contains(ids, "edit-back") {
		r.backEditSet(false) // before the colors, which are then the model's
		if len(ids) > 1 {
			r.back.pal = attractor.DefaultBackPalette
		}
	}
	for _, id := range ids {
		i, ok := r.byID[id]
		if !ok {
			continue
		}
		found = true
		if r.cellRelease(id) {
			continue
		}
		if err := r.reset(&r.ctls[i]); err != nil {
			return true, err
		}
	}
	return found, nil
}

// reset puts c back to its default. Zoom's reset frames the view anew, and a View
// rate's has its axis at 0 again too.
func (r *Rack) reset(c *racktui.Control) error {
	if handled, err := r.layerReset(c.ID); handled {
		return err
	}
	if c.ID == "camera-zoom" {
		r.frameAnew()
	}
	if axis := slices.Index(rotationKnobs[:], c.ID); axis >= 0 {
		if _, err := r.viewControlSet(attractor.ViewAngleIDs[axis], "0"); err != nil {
			return err
		}
	}
	return r.resetAlone(c)
}

// resetAlone puts c back to its default and nothing with it.
func (r *Rack) resetAlone(c *racktui.Control) error {
	err := r.set(c.ID, defaultOf(c))
	r.effectPanel.Forget(c.ID)
	if c.ID == rackBaySwitch {
		r.rackBayKeep()
	}
	return err
}

// stepped reports whether c has a step to set: a quantity, not a setting. The
// place in a song has none on the page either (bankStepNone).
func (r *Rack) stepped(c *racktui.Control) bool {
	return c.ID != radioPos && !c.IsSelect && !c.IsSwitch && !c.IsText && c.Max > c.Min && c.Step > 0 && r.smallSelector(c) == nil && r.angleRate(c.ID) == nil && !attractor.AngleRated(c.ID)
}

// smallSelector is the selector on the small knob of c's cell, in the place of a
// step, or nil.
func (r *Rack) smallSelector(c *racktui.Control) *racktui.Control {
	if i, ok := r.byID[attractor.SmallSelectorIn(c.ID)]; ok {
		return &r.ctls[i]
	}
	return nil
}

// smallKnobFind notes the pointer in box, among items lo to hi, of selector c that is
// on a small knob: a selector's knob has no value to find its pointer by.
func (r *Rack) smallKnobFind(c *racktui.Control, box [4]float64, lo, hi int) {
	if !(c.IsSelect || attractor.AngleRated(c.ID)) || r.headed(c.ID) || box[2] >= stepKnobUnder {
		return
	}
	for _, i := range r.partsIn(box, lo, hi) {
		if it := r.pic.Items[i]; it != nil && it.Pointer() && it.W < stepKnobUnder && inside(it, box) && i > 0 && r.pic.Items[i-1] != nil && r.pic.Items[i-1].Mark == "stepknob" {
			r.smallKnobs[c.ID] = i
		}
	}
}

// stepBase is the step control id was built with.
func (r *Rack) stepBase(id string) (float64, bool) {
	for i := range r.cat.Controls {
		if c := &r.cat.Controls[i]; c.ID == knobKind(id) {
			return c.Step, c.Step > 0
		}
	}
	return 0, false
}

// stepBuilt is stepBase, or step where the catalog does not say.
func (r *Rack) stepBuilt(id string, step float64) float64 {
	if base, ok := r.stepBase(id); ok {
		return base
	}
	return step
}

// stepTo sets c's step to v, held to its range as the page's field takes
// it (controlhand), and shows it.
func (r *Rack) stepTo(c *racktui.Control, v float64) {
	c.Step = controlhand.StepHeld(v, c.Min, c.Max)
	if box, ok := r.pic.Ctls[c.ID]; ok {
		r.stepShow(c, box, 0, len(r.pic.Items))
	}
}

// stepShow writes c's step on its display and turns its step knob to it,
// among items lo to hi in its box. A step the page was captured with is
// already drawn.
func (r *Rack) stepShow(c *racktui.Control, box [4]float64, lo, hi int) {
	text, ok := r.stepText(c)
	if !ok {
		return
	}
	angle := controlhand.StepKnobDeg(c.Step, c.Min, c.Max)
	for _, i := range r.partsIn(box, lo, hi) {
		it := r.pic.Items[i]
		if it == nil || !inside(it, box) {
			continue
		}
		switch {
		case it.Mark == "ustep" && strings.TrimSpace(it.Text) != text:
			r.write(i, text)
		case it.Pointer() && it.W < stepKnobUnder && it.RingOut == 0:
			r.point(i, angle)
		}
	}
}

// stepText is what c's step display says, and whether c has a step.
func (r *Rack) stepText(c *racktui.Control) (string, bool) {
	base, ok := r.stepBase(c.ID)
	if !ok || !r.stepped(c) {
		return "", false
	}
	return controlhand.StepReading(cmp.Or(c.Step, base), c.Min, c.Max), true
}

// stepLight writes c's step on its display with its cell in play, and nothing
// with it out: the page had a blank one there, with no type to print in.
func (r *Rack) stepLight(c *racktui.Control, lit bool) {
	text, ok := r.stepText(c)
	box, shown := r.pic.Ctls[c.ID]
	if !ok || !shown {
		return
	}
	step := func(it *rackpic.Item) bool { return it != nil && it.Mark == "ustep" }
	at := slices.IndexFunc(r.pic.Items, func(it *rackpic.Item) bool { return step(it) && inside(it, box) })
	if at < 0 {
		return
	}
	if r.pic.Items[at].FontFace == "" {
		like := slices.IndexFunc(r.pic.Items, func(it *rackpic.Item) bool { return step(it) && it.Text != "" && it.FontFace != "" })
		if like < 0 {
			return
		}
		r.setItem(at, dotsLike(*r.pic.Items[at], r.pic.Items[like]))
	}
	if !lit {
		text = ""
	}
	r.write(at, text)
}

// stepKnobUnder is the widest a step knob's pointer box is, in the
// picture's pixels: a step knob is 15 CSS pixels, a knob's at least 36.
const stepKnobUnder = 25

// defaultOf is the value a control's reset puts back: its default.
func defaultOf(c *racktui.Control) string {
	switch {
	case c.IsSelect:
		if c.SelectDef != "" {
			return c.SelectDef
		}
		if len(c.Options) > 0 {
			return c.Options[0]
		}
		return c.Value
	case c.IsSwitch:
		if c.Def != 0 {
			return "1"
		}
		return "0"
	case c.ID == attractor.OutlineFrozenID:
		return "" // nothing frozen
	case c.IsText || !(c.Max > c.Min):
		return c.Value
	}
	return strconv.FormatFloat(c.Def, 'f', -1, 64)
}

// selectorTurned is what c is set to by v, which is a value or, from the
// buttons of a selector, which way to turn it: held at the ends, as the page's.
func selectorTurned(c *racktui.Control, v string) string {
	at := slices.Index(c.Options, c.Value)
	switch {
	case v == attractor.SelectHome:
		return defaultOf(c)
	case v == attractor.SelectNext && at+1 < len(c.Options):
		return c.Options[at+1]
	case v == attractor.SelectPrevious && at > 0:
		return c.Options[at-1]
	case v == attractor.SelectNext || v == attractor.SelectPrevious:
		return c.Value
	}
	return v
}
