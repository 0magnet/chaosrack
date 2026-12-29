package rackcanvas

import (
	"image"
	"math"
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
