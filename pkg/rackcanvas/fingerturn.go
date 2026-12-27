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

// fingerDrag is a finger on a selector's cell.
type fingerDrag struct {
	turn   controlhand.FingerTurn
	center [2]float64 // the knob's middle, in device pixels
	knob   bool       // the finger took hold of the knob, and turns it
	detent float64
	// heading steps headings rather than options: the outer of two rings.
	heading bool
	// legend is the heading a tap landed on beside the knob, or -1.
	legend int
	// value is what the turn stands at, and was what it began from. A
	// selector with headings takes value up at settleAt, or when let go.
	value, was string
	settleAt   time.Time
}

// selectorKnob is the knob of a selector's cell on the page: its middle and
// the radius of its rings, inner being the only one when there is one.
type selectorKnob struct {
	x, y, inner, outer float64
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

// selectorKnobOf is the knob in selector i's box on the page.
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
		x, y, r := it.X+it.W/2, it.Y+it.H/2, it.W/2
		if x < b[0] || x > b[0]+b[2] || y < b[1] || y > b[1]+b[3] {
			continue
		}
		switch {
		case k.outer == 0:
			k = selectorKnob{x: x, y: y, inner: r, outer: r}
		case math.Hypot(x-k.x, y-k.y) > 2: // another knob's
		default:
			k.inner, k.outer = min(k.inner, r), max(k.outer, r)
		}
	}
	return k, k.outer > 0
}

// selectorReadout is where selector i's display is in the image, or empty.
func (c *Canvas) selectorReadout(i int) image.Rectangle {
	b, ok := c.surf.Picture.Ctls[c.surf.Controls[i].ID]
	if !c.pageOn() || !ok {
		return image.Rectangle{}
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
	f := &fingerDrag{legend: -1, value: ctl.Value, was: ctl.Value}
	c.drag = dragState{active: true, cell: -1, control: i, from: controlsurface.Turn(ctl), start: [2]float64{x, y}, finger: f}
	k, ok := c.selectorKnobOf(i)
	if !ok || !racktui.HandTakes(c.surf.Rack(), ctl.ID) {
		return
	}
	at := c.pageToDevice(k.x, k.y, 0, 0).Min
	f.center = [2]float64{float64(at.X), float64(at.Y)}
	css := c.scale / c.baseScale // the page's pixels to the screen's
	inner, outer := k.inner*css, k.outer*css
	dx, dy := (x-f.center[0])/c.baseScale, (y-f.center[1])/c.baseScale
	dist := math.Hypot(dx, dy)
	if dist > outer+controlhand.FingerRingReach || image.Pt(int(x), int(y)).In(c.selectorReadout(i)) {
		return
	}
	f.knob = true
	headings := c.optionHeadings(ctl.ID)
	starts := headingStarts(headings)
	radius, n := outer, len(ctl.Options)
	if len(starts) > 1 && inner < outer {
		if controlhand.FingerOnInner(dist, inner, outer) {
			radius = inner
		} else {
			f.heading, n = true, len(starts)
		}
		if dist > outer+1 {
			f.legend = headingAt(dx, dy, len(starts))
		}
	}
	f.detent = controlhand.FingerDetentDeg(n, radius)
	f.turn = controlhand.FingerPress(dx, dy, radius)
}

// headingAt is which of n headings printed round a knob dx, dy from its
// middle points at: the first at the bottom and on clockwise.
func headingAt(dx, dy float64, n int) int {
	deg := math.Atan2(dy, dx)*180/math.Pi - 90
	return int(math.Round(math.Mod(deg+720, 360)/360*float64(n))) % n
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
		if f.heading {
			f.value = headingStepped(&ctl, headings, f.was, dir)
		} else {
			f.value = controlsurface.OptionStepped(&ctl, dir, true)
		}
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
	f := c.drag.finger
	return f != nil && f.value != c.surf.Controls[c.drag.control].Value
}

// fingerSettle takes up what a resting finger has turned to.
func (c *Canvas) fingerSettle(now time.Time) {
	if c.fingerWaits() && !now.Before(c.drag.finger.settleAt) {
		c.set(c.drag.control, c.drag.finger.value)
	}
}

// fingerLift ends the finger's press: a turn takes up what it stands at, and
// a tap opens the selector's list. A selector of two is thrown like a switch.
func (c *Canvas) fingerLift(x, y float64) {
	f, i := c.drag.finger, c.drag.control
	if f.turn.Moving() {
		c.set(i, f.value)
		return
	}
	ctl := &c.surf.Controls[i]
	if len(ctl.Options) == 2 && !image.Pt(int(x), int(y)).In(c.selectorReadout(i)) {
		c.set(i, controlsurface.Toggled(ctl))
		return
	}
	c.listOpen(i, f.legend)
}

// fingerUndo puts a selector's cell back as it was, for a second finger.
func (c *Canvas) fingerUndo() {
	if c.fingerWaits() {
		c.optionShow(c.drag.control, c.surf.Controls[c.drag.control].Value)
	}
}
