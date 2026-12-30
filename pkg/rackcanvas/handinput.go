package rackcanvas

import (
	"image"
	"math"
	"slices"
	"strings"

	"github.com/0magnet/chaosrack/pkg/controlhand"
	"github.com/0magnet/chaosrack/pkg/controlsurface"
)

// A cell's resets and its step knob (rackhost step.go): a click on a ↺
// puts the value or the step back, and the step knob turns ten times finer
// or coarser a notch of the wheel or controlhand.StepDragPx of a drag, up
// for coarser, as the page's (pkg/attractor panelbuild_js.go buildStepField).

// pageHandAt is the mark of the smallest reset, step knob or fine cap at
// x, y of the image, and its middle on the page, or "".
func (c *Canvas) pageHandAt(x, y float64) (string, [2]float64) {
	if !c.pageOn() {
		return "", [2]float64{}
	}
	px, py := c.deviceToPage(x, y)
	pic := c.surf.Picture
	best, area, at := "", math.Inf(1), [2]float64{}
	for _, i := range c.pageItemsIn(image.Rect(int(x), int(y), int(x)+1, int(y)+1)) {
		it := pic.Items[i]
		if it == nil || px < it.X || px > it.X+it.W || py < it.Y || py > it.Y+it.H {
			continue
		}
		// A reset carries the controls it resets after its name, for the rack.
		word, _, _ := strings.Cut(it.Mark, " ")
		switch word {
		case "rst", "steprst", "stepknob", "fine":
			if a := it.W * it.H; a < area {
				best, area, at = word, a, [2]float64{it.X + it.W/2, it.Y + it.H/2}
			}
		}
	}
	return best, at
}

// handAct hands the rack a click or a wheel notch on a reset or step knob
// at page point at; delta below zero turns up.
func (c *Canvas) handAct(at [2]float64, kind string, delta float64) {
	if c.actor == nil {
		return
	}
	if err := c.actor.Act(c.surf.Picture.Gen, at[0], at[1], kind, delta); err != nil {
		c.errText = err.Error()
	}
}

// homePress puts back what a small knob at x, y of the image turns, or the angle
// and its rate, for a click with Ctrl, and reports whether there was one. Any
// other knob is its control's own (pagePress).
func (c *Canvas) homePress(x, y float64) bool {
	mark, _ := c.pageHandAt(x, y)
	px, py := c.deviceToPage(x, y)
	i := c.pageControlAt(px, py)
	if i < 0 {
		return false
	}
	ctl := &c.surf.Controls[i]
	if mark != "stepknob" {
		// The page's ↺ of either puts both back.
		turner, ok := c.surf.Rack().(AngleTurner)
		return ok && turner.AngleKnob(ctl.ID) && c.pageKnobAt(px, py) && c.resetPress(ctl.ID, "rst")
	}
	if ctl.IsSelect {
		c.set(i, controlsurface.Default(ctl))
		return true
	}
	return c.resetPress(ctl.ID, "steprst")
}

// resetPress presses the ↺ marked mark in control id's cell, and reports whether
// there was one.
func (c *Canvas) resetPress(id, mark string) bool {
	box := c.surf.Picture.Ctls[id]
	for _, it := range c.surf.Picture.Items {
		if it == nil || !itemIn(it.X+it.W/2, it.Y+it.H/2, box) {
			continue
		}
		if word, _, _ := strings.Cut(it.Mark, " "); word == mark {
			c.handAct([2]float64{it.X + it.W/2, it.Y + it.H/2}, "click", 0)
			return true
		}
	}
	return false
}

// handPress acts on a press on a reset or a step knob, and reports whether
// it was on one.
func (c *Canvas) handPress(x, y float64) bool {
	mark, at := c.pageHandAt(x, y)
	switch mark {
	case "rst", "steprst":
		c.handAct(at, "click", 0)
	case "stepknob":
		c.drag = dragState{active: true, step: true, stepAt: at, start: [2]float64{x, y}}
	default:
		return false
	}
	return true
}

// stepDragTo turns the held step knob a notch once the pointer has gone
// controlhand.StepDragPx up or down, and counts the next from there, as the
// page does a pointer move at a time.
func (c *Canvas) stepDragTo(y float64) {
	if c.drag.finger != nil {
		c.headedDragTo(y)
		return
	}
	dy := c.drag.start[1] - y
	if math.Abs(dy) < controlhand.StepDragPx*c.baseScale {
		return
	}
	delta := 1.0
	if dy > 0 {
		delta = -1
	}
	c.handAct(c.drag.stepAt, "wheel", delta)
	c.drag.start[1] = y
}

// handWheel turns a step knob, or a headed selector's small one, under the wheel,
// and reports whether there was one.
func (c *Canvas) handWheel(x, y float64, notches int) bool {
	mark, at := c.pageHandAt(x, y)
	if mark != "stepknob" {
		return false
	}
	if notches == 0 {
		return true
	}
	if i := c.pageControlAt(c.deviceToPage(x, y)); c.headed(i) {
		c.set(i, c.headedNudged(i, x, y, notches))
		return true
	}
	c.handAct(at, "wheel", float64(-notches))
	return true
}

// OptionNamer is a rack that knows where the names of a selector's options stand
// round its knob. *rackhost.Rack is one.
type OptionNamer interface {
	OptionAt(x, y float64) (id, value string, ok bool)
}

// optionPress chooses the option whose name is at x, y of the image, and reports
// whether there was one: a click on the page's (addSelectorLabels). A finger
// has the whole cell for its turn and its list.
func (c *Canvas) optionPress(x, y float64) bool {
	namer, ok := c.surf.Rack().(OptionNamer)
	if !ok || c.finger {
		return false
	}
	px, py := c.deviceToPage(x, y)
	if c.pageKnobAt(px, py) {
		return false
	}
	id, value, ok := namer.OptionAt(px, py)
	if i, found := c.surf.Index(id); ok && found {
		c.set(i, value)
		return true
	}
	return false
}

// ReadoutStepper is a rack that knows its dials' displays, and the step a notch
// of the wheel over one makes. *rackhost.Rack is one.
type ReadoutStepper interface {
	ReadoutAt(x, y float64) (id string, step float64, ok bool)
}

// readoutWheel steps the dial whose display is at x, y of the image, as the
// page's displays do (wheelNudge), and reports whether there was one.
func (c *Canvas) readoutWheel(x, y float64, notches int) bool {
	steps, ok := c.surf.Rack().(ReadoutStepper)
	if !ok || !c.pageOn() {
		return false
	}
	id, step, ok := steps.ReadoutAt(c.deviceToPage(x, y))
	i, found := c.surf.Index(id)
	if !ok || !found {
		return false
	}
	if notches == 0 {
		return true
	}
	knob := c.knobHand(&c.surf.Controls[i])
	built := knob
	built.Step, built.Lap, built.Notch = step, nil, nil
	v := controlsurface.Number(&c.surf.Controls[i])
	for range max(notches, -notches) {
		v = built.Nudged(v, notches > 0, false)
	}
	c.set(i, knob.Text(v))
	return true
}

// SelectorDisplays is a rack that knows each selector's own display, which opens
// its list. *rackhost.Rack is one.
type SelectorDisplays interface {
	SelectorDisplay(id string) (box [4]float64, ok bool)
	SelectorDisplayAt(x, y float64) (id string, ok bool)
}

// cellKnobControl is the control whose knob is at x, y of the page, of those that
// share control i's box: the outer knob is the first's and the inner the next's. A
// selector of two in such a cell is a button, with no knob.
func (c *Canvas) cellKnobControl(i int, x, y float64) int {
	if !c.pageKnobAt(x, y) {
		return i
	}
	box := c.surf.Picture.Ctls[c.surf.Controls[i].ID]
	var turned []int
	for id, b := range c.surf.Picture.Ctls {
		if k, ok := c.surf.Index(id); ok && b == box && !(c.surf.Controls[k].IsSelect && len(c.surf.Controls[k].Options) == 2) {
			turned = append(turned, k)
		}
	}
	if len(turned) == 0 {
		return i
	}
	slices.Sort(turned)
	under := 0 // the knobs one over the other at x, y
	for _, it := range c.surf.Picture.Items {
		if it != nil && it.Round != 0 && it.Fill != nil && !it.Pointer() && it.Mark != "fine" && it.W >= pageWheelKnobAtLeast &&
			itemIn(it.X+it.W/2, it.Y+it.H/2, box) && math.Hypot(x-it.X-it.W/2, y-it.Y-it.H/2) <= it.W/2 {
			under++
		}
	}
	return turned[min(max(under-1, 0), len(turned)-1)]
}

// readoutPress opens the dial whose display is pressed for typing, as the page's
// does, and reports whether there was one.
func (c *Canvas) readoutPress(x, y float64) bool {
	rack, ok := c.surf.Rack().(ReadoutStepper)
	if !ok || c.finger {
		return false
	}
	id, _, ok := rack.ReadoutAt(c.deviceToPage(x, y))
	if ok {
		c.EditOpenID(id, "")
	}
	return ok
}
