package rackcanvas

import (
	"image"
	"math"
	"slices"
	"time"

	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/controlhand"
	"github.com/0magnet/chaosrack/pkg/controlsurface"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// A finger on a selector's cell. A tap opens the list of what it can be set
// to; a turn steps it by controlhand's rules for fingers, which the page
// shares. A mouse turns as before (knobdrag.go).

// ModFinger marks a pointer event as a finger's, for a front end that has
// both fingers and a mouse. glterm uses the low bits of its Mods.
const ModFinger glterm.Mods = 1 << 7

// OptionShower is a rack that shows an option in a selector's cell before it
// is chosen, and says which heading each stands under. *rackhost.Rack is one.
type OptionShower interface {
	OptionShow(id, value string) error
	OptionHeadings(id string) []string
}

// fingerDrag is a finger on a selector's cell, or any hand on the small knob of
// a headed one (modelcell.go).
type fingerDrag struct {
	turn   controlhand.FingerTurn
	center [2]float64 // the knob's middle, in device pixels
	knob   bool       // the finger took hold of the knob, and turns it
	detent float64
	// value is what the turn stands at, and was what it began from. A
	// selector with headings takes value up at settleAt, or when let go.
	value, was string
	settleAt   time.Time
}

// selectorKnob is the knob of a selector's cell on the page: its middle and
// its radius.
type selectorKnob struct {
	x, y, r float64
}

// option is what a turn of a selector stands at, by a finger or a mouse, or nil.
func (d *dragState) option() *fingerDrag {
	if d.finger != nil {
		return d.finger
	}
	return d.held
}

// heldShow has the cell held by a mouse stand at value, which is taken up once it rests.
func (c *Canvas) heldShow(value string) {
	if f := c.drag.held; value != f.value {
		f.value, f.settleAt = value, c.now().Add(controlhand.FingerSettle)
		c.optionShow(c.drag.control, value)
	}
}

// optionHeadings is control id's headings, or nil.
func (c *Canvas) optionHeadings(id string) []string {
	if s, ok := c.surf.Rack().(OptionShower); ok {
		return s.OptionHeadings(id)
	}
	return nil
}

// optionShow has the rack show value in control i's cell without choosing it.
func (c *Canvas) optionShow(i int, value string) {
	if s, ok := c.surf.Rack().(OptionShower); ok {
		if err := s.OptionShow(c.surf.Controls[i].ID, value); err != nil {
			c.errText = err.Error()
		}
	}
}

// headingStarts is the first option under each heading.
func headingStarts(headings []string) []int {
	var out []int
	for i, h := range headings {
		if i == 0 || h != headings[i-1] {
			out = append(out, i)
		}
	}
	return out
}

// selectorKnobOf is the knob in selector i's box on the page, the widest there.
func (c *Canvas) selectorKnobOf(i int) (selectorKnob, bool) {
	b, ok := c.surf.Picture.Ctls[c.surf.Controls[i].ID]
	if !ok {
		return selectorKnob{}, false
	}
	var k selectorKnob
	for _, it := range c.surf.Picture.Items {
		if it == nil || it.Round == 0 || it.Fill == nil || it.W < pageWheelKnobAtLeast || it.Pointer() ||
			it.Mark == "stepknob" || it.Mark == "fine" || it.Mark == "finenone" {
			continue
		}
		if x, y := it.X+it.W/2, it.Y+it.H/2; it.W/2 > k.r && itemIn(x, y, b) {
			k = selectorKnob{x: x, y: y, r: it.W / 2}
		}
	}
	return k, k.r > 0
}

// selectorReadout is where selector i's display is in the image, or empty.
func (c *Canvas) selectorReadout(i int) image.Rectangle {
	b, ok := c.surf.Picture.Ctls[c.surf.Controls[i].ID]
	if !c.pageOn() || !ok {
		return image.Rectangle{}
	}
	if rack, ok := c.surf.Rack().(SelectorDisplays); ok && !c.headed(i) {
		if own, ok := rack.SelectorDisplay(c.surf.Controls[i].ID); ok {
			return c.pageToDevice(own[0], own[1], own[2], own[3])
		}
	}
	var out image.Rectangle
	area := 0.0
	for _, it := range c.surf.Picture.Items {
		if it == nil || it.Vertical != 0 || it.Fill == nil || it.W <= it.H || it.W*it.H <= area ||
			it.FontFace != "dmd" && *it.Fill != timingBack {
			continue
		}
		if x, y := it.X+it.W/2, it.Y+it.H/2; x < b[0] || x > b[0]+b[2] || y < b[1] || y > b[1]+b[3] {
			continue
		}
		out, area = c.pageToDevice(it.X, it.Y, it.W, it.H), it.W*it.H
	}
	return out
}

// fingerPress is a finger down on selector i's cell at x, y of the image.
func (c *Canvas) fingerPress(i int, x, y float64) {
	ctl := &c.surf.Controls[i]
	f := &fingerDrag{value: ctl.Value, was: ctl.Value}
	c.drag = dragState{active: true, cell: -1, control: i, from: controlsurface.Turn(ctl), start: [2]float64{x, y}, finger: f}
	k, ok := c.selectorKnobOf(i)
	if !ok || !racktui.HandTakes(c.surf.Rack(), ctl.ID) {
		return
	}
	at := c.pageToDevice(k.x, k.y, 0, 0).Min
	f.center = [2]float64{float64(at.X), float64(at.Y)}
	radius := k.r * c.scale / c.baseScale // the page's pixels to the screen's
	dx, dy := (x-f.center[0])/c.baseScale, (y-f.center[1])/c.baseScale
	if math.Hypot(dx, dy) > radius+controlhand.FingerRingReach || c.onDisplay(i, x, y) {
		return
	}
	f.knob = true
	f.detent = controlhand.FingerDetentDeg(c.knobStops(ctl, false), radius)
	f.turn = controlhand.FingerPress(dx, dy, radius)
}

// onDisplay reports whether x, y of the image is on a display of selector i.
func (c *Canvas) onDisplay(i int, x, y float64) bool {
	p := image.Pt(int(x), int(y))
	upper, lower := c.headedDisplays(i)
	return p.In(c.selectorReadout(i)) || c.headed(i) && (p.In(upper) || p.In(lower))
}

// fingerMove takes the finger to x, y of the image. One that did not take
// hold of the knob scrolls the panel once it moves.
func (c *Canvas) fingerMove(x, y float64) {
	f := c.drag.finger
	bs := c.baseScale
	if !f.knob {
		if math.Hypot(x-c.drag.start[0], y-c.drag.start[1]) > controlhand.FingerTapMost*bs {
			c.drag = dragState{active: true, pan: true, moved: true, start: c.drag.start, startOff: c.offset}
			c.dragTo(0, x, y)
		}
		return
	}
	f.turn.Move((x-f.center[0])/bs, (y-f.center[1])/bs)
	ctl := c.surf.Controls[c.drag.control]
	before := f.value
	headings := c.optionHeadings(ctl.ID)
	for dir := f.turn.Step(f.detent); dir != 0; dir = f.turn.Step(f.detent) {
		ctl.Value = f.value
		f.value = c.knobStepped(&ctl, f.was, dir, false)
	}
	if headings != nil && (f.turn.Strayed() || f.value != before) {
		f.settleAt = c.now().Add(controlhand.FingerSettle)
	}
	if f.value == before {
		return
	}
	if headings == nil {
		c.set(c.drag.control, f.value)
		return
	}
	c.optionShow(c.drag.control, f.value)
}

// headingStepped is selector ctl moved dir headings on, round and round: to
// the option was if it stands there, else to the first.
func headingStepped(ctl *racktui.Control, headings []string, was string, dir int) string {
	starts := headingStarts(headings)
	if len(starts) == 0 || len(headings) != len(ctl.Options) {
		return ctl.Value
	}
	at := max(slices.Index(ctl.Options, ctl.Value), 0)
	k, _ := slices.BinarySearch(starts, at+1)
	k, _ = controlhand.SelectorStepped(k-1, dir, len(starts), true)
	if w := slices.Index(ctl.Options, was); w >= 0 && headings[w] == headings[starts[k]] {
		return was
	}
	return ctl.Options[starts[k]]
}

// fingerWaits reports whether a finger turned to an option not yet taken up.
func (c *Canvas) fingerWaits() bool {
	f := c.drag.option()
	return f != nil && f.value != c.surf.Controls[c.drag.control].Value
}

// fingerSettle takes up what a resting finger has turned to.
func (c *Canvas) fingerSettle(now time.Time) {
	if c.fingerWaits() && !now.Before(c.drag.option().settleAt) {
		c.set(c.drag.control, c.drag.option().value)
	}
}

// fingerLift ends the finger's press: a turn takes up what it stands at, and
// a tap opens the selector's list. A selector of two is thrown like a switch.
func (c *Canvas) fingerLift(x, y float64) {
	if c.drag.step {
		c.headedDragTo(y) // a slow rack can hear of the way and the lift at once
	}
	f, i, at := c.drag.finger, c.drag.control, c.drag.start
	switch ctl := &c.surf.Controls[i]; {
	case f.turn.Moving() || c.drag.step && c.drag.moved:
		c.set(i, f.value)
	case c.headed(i):
		if c.finger { // a click on the small knob does nothing
			c.headedClick(i, at[0], at[1])
		}
	case c.drag.step:
		c.listOpen(i, listAll)
	case len(ctl.Options) == 2 && !image.Pt(int(x), int(y)).In(c.selectorReadout(i)):
		c.set(i, controlsurface.Toggled(ctl))
	default:
		c.listOpen(i, listAll)
	}
}

// fingerUndo puts a selector's cell back as it was, for a second finger.
func (c *Canvas) fingerUndo() {
	if c.fingerWaits() {
		c.optionShow(c.drag.control, c.surf.Controls[c.drag.control].Value)
	}
}
