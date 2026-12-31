package rackcanvas

import (
	"image"
	"math"

	"github.com/0magnet/chaosrack/pkg/controlhand"
	"github.com/0magnet/chaosrack/pkg/controlsurface"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// A selector whose options stand under headings is the MODEL cell's: its large knob
// and its small one turn through the options, and the cap in the middle of the large one
// and its upper display through the headings. The list of its knobs, its lower display
// and its name has every option (pkg/attractor modelcell_js.go).

// listKind is which of a selector's options a list has.
type listKind int

const (
	listAll      listKind = iota
	listHeadings          // the headings alone, each for its first option
)

// headedPart is what is at a place in a headed selector's cell.
type headedPart int

const (
	headedElsewhere headedPart = iota
	headedLarge                // the large knob, off its cap for a mouse
	headedCap                  // the cap, which is too small for a finger, or the upper display
	headedSmall                // the small knob or the lower display
)

// lists is the list a press on p opens.
func (p headedPart) lists() listKind {
	if p == headedCap {
		return listHeadings
	}
	return listAll
}

// How far beside a display or the large knob a finger still hits it, in the page's
// pixels, up to what is next to it.
const (
	headedUnderUpper = 7
	headedOverLower  = 9
	headedRoundKnob  = 3
)

// headedSmallKnobWide is the narrowest a finger's place for the small knob is.
const headedSmallKnobWide = 27

// headed reports whether control i's options stand under headings.
func (c *Canvas) headed(i int) bool {
	return i >= 0 && c.surf.Controls[i].IsSelect && c.optionHeadings(c.surf.Controls[i].ID) != nil
}

// headedDisplays are the upper and the lower display of headed selector i.
func (c *Canvas) headedDisplays(i int) (upper, lower image.Rectangle) {
	b, ok := c.surf.Picture.Ctls[c.surf.Controls[i].ID]
	if !c.pageOn() || !ok {
		return upper, lower
	}
	for _, it := range c.surf.Picture.Items {
		if it == nil || it.FontFace != "dmd" || it.Vertical != 0 || it.W <= it.H || !itemIn(it.X+it.W/2, it.Y+it.H/2, b) {
			continue
		}
		if r := c.pageToDevice(it.X, it.Y, it.W, it.H); it.Y+it.H/2 < b[1]+b[3]/2 {
			upper = r
		} else {
			lower = r
		}
	}
	return upper, lower
}

// headedDisplayOn reports whether x, y is on a display of headed selector i.
func (c *Canvas) headedDisplayOn(i int, x, y float64) bool {
	if !c.headed(i) {
		return false
	}
	upper, lower := c.headedDisplays(i)
	p := image.Pt(int(x), int(y))
	return p.In(upper) || p.In(lower)
}

func itemIn(x, y float64, box [4]float64) bool {
	return x >= box[0] && x <= box[0]+box[2] && y >= box[1] && y <= box[1]+box[3]
}

// headedPartAt is the part of headed selector i at x, y of the image, with the
// room round it for a finger.
func (c *Canvas) headedPartAt(i int, x, y float64) headedPart {
	if !c.pageOn() {
		return headedElsewhere
	}
	upper, lower := c.headedDisplays(i)
	p, px := image.Pt(int(x), int(y)), 1.0
	if c.finger {
		px = c.scale
		upper.Max.Y += int(headedUnderUpper * px)
		lower.Min.Y -= int(headedOverLower * px)
	}
	small := image.Rect(lower.Min.X-int(headedSmallKnobWide*px), lower.Min.Y, lower.Min.X, lower.Max.Y)
	mark, _ := c.pageHandAt(x, y)
	switch {
	case p.In(upper):
		return headedCap
	case mark == "stepknob" || p.In(lower) || c.finger && p.In(small):
		return headedSmall
	}
	if k, ok := c.selectorKnobOf(i); ok {
		at := c.pageToDevice(k.x, k.y, 0, 0).Min
		r := k.r * c.scale
		if c.finger {
			r += headedRoundKnob * px
		}
		switch off := math.Hypot(x-float64(at.X), y-float64(at.Y)); {
		case !c.finger && off <= c.knobCapRadius(i)*c.scale:
			return headedCap
		case off <= r:
			return headedLarge
		}
	}
	return headedElsewhere
}

// knobCapRadius is that of the cap on the large knob of selector i, on the page.
func (c *Canvas) knobCapRadius(i int) float64 {
	b := c.surf.Picture.Ctls[c.surf.Controls[i].ID]
	for _, it := range c.surf.Picture.Items {
		if it != nil && (it.Mark == "fine" || it.Mark == "finenone") && it.Round != 0 && itemIn(it.X+it.W/2, it.Y+it.H/2, b) {
			return it.W / 2
		}
	}
	return 0
}

// headedPress is a press on headed selector i's small knob, which turns through
// the options as it is dragged up or down, and reports whether it was on it.
func (c *Canvas) headedPress(x, y float64) bool {
	i := c.hoverControl
	if !c.headed(i) || c.headedPartAt(i, x, y) != headedSmall {
		return false
	}
	_, lower := c.headedDisplays(i)
	if mark, _ := c.pageHandAt(x, y); mark != "stepknob" && (!c.finger || int(x) >= lower.Min.X) {
		return false // on the display
	}
	c.smallKnobHold(i, x, y)
	return true
}

// smallKnobHold has a drag up or down from x, y turn selector i by its small knob.
func (c *Canvas) smallKnobHold(i int, x, y float64) {
	ctl := &c.surf.Controls[i]
	if racktui.HandTakes(c.surf.Rack(), ctl.ID) {
		c.drag = dragState{active: true, step: true, cell: -1, control: i, start: [2]float64{x, y},
			finger: &fingerDrag{value: ctl.Value, was: ctl.Value}}
	}
}

// smallKnobPress is a finger down on the small knob of a selector in the place of a
// step, or a little beside it, as the page's (.smallsel .knobtap). A mouse has the
// knob itself, as a step's (handPress).
func (c *Canvas) smallKnobPress(x, y float64) bool {
	if !c.finger || !c.pageOn() {
		return false
	}
	px, py := c.deviceToPage(x, y)
	for _, it := range c.surf.Picture.Items {
		if it == nil || it.Mark != "stepknob" || px < it.X-7 || px > it.X+20 || py < it.Y-11 || py > it.Y+19 {
			continue
		}
		if i := c.pageControlAt(it.X+it.W/2, it.Y+it.H/2); i >= 0 && !c.headed(i) && c.surf.Controls[i].IsSelect {
			c.smallKnobHold(i, x, y)
			return true
		}
	}
	return false
}

// headedDragTo steps the options a notch each controlhand.StepDragPx down, or
// back for up, naming each it passes. The one it rests on is taken up.
func (c *Canvas) headedDragTo(y float64) {
	f, notch := c.drag.finger, controlhand.StepDragPx*c.baseScale
	ctl := c.surf.Controls[c.drag.control]
	for math.Abs(y-c.drag.start[1]) >= notch {
		dir := 1
		if y < c.drag.start[1] {
			dir = -1
		}
		c.drag.start[1] += float64(dir) * notch
		c.drag.moved = true
		ctl.Value = f.value
		f.value = controlsurface.OptionStepped(&ctl, dir, c.headed(c.drag.control))
		f.settleAt = c.now().Add(controlhand.FingerSettle)
		c.optionShow(c.drag.control, f.value)
	}
}

// headedClick is a press let go on headed selector i without a turn: on a
// display or the name it opens a list, as a finger's does anywhere, and on a
// knob it does nothing, as on the page's.
func (c *Canvas) headedClick(i int, x, y float64) {
	part := c.headedPartAt(i, x, y)
	upper, _ := c.headedDisplays(i)
	if !c.finger && (part == headedLarge || part == headedCap && !image.Pt(int(x), int(y)).In(upper)) {
		return
	}
	c.listOpen(i, part.lists())
}

// knobStops is how many steps a turn the knob of selector ctl has, or its cap.
func (c *Canvas) knobStops(ctl *racktui.Control, onCap bool) int {
	starts := headingStarts(c.optionHeadings(ctl.ID))
	switch {
	case len(starts) < 2:
		return len(ctl.Options)
	case onCap:
		return len(starts)
	}
	return controlhand.ModelDetents
}

// knobStepped is selector ctl's knob, or its cap, a position on in dir from value, round
// and round. was is where the turn began.
func (c *Canvas) knobStepped(ctl *racktui.Control, was string, dir int, onCap bool) string {
	if headings := c.optionHeadings(ctl.ID); onCap && len(headingStarts(headings)) > 1 {
		return headingStepped(ctl, headings, was, dir)
	}
	return controlsurface.OptionStepped(ctl, dir, true)
}

// headedNudged is headed selector i with the knob at x, y a wheel's notch or an
// arrow's on, up for notches above zero.
func (c *Canvas) headedNudged(i int, x, y float64, notches int) string {
	ctl, dir := &c.surf.Controls[i], controlhand.SelectorWheelStep(notches > 0)
	return c.knobStepped(ctl, ctl.Value, dir, c.headedPartAt(i, x, y) == headedCap)
}
