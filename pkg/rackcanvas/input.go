package rackcanvas

import (
	"image"
	"strings"
	"time"

	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/controlhand"
	"github.com/0magnet/chaosrack/pkg/controlsurface"
	"github.com/0magnet/chaosrack/pkg/rackphone"
)

// legendBand is the top of a dial's cell, its legend window, which a press
// on steps to the cell's next control rather than turning the knob.
const legendBand = 16

// dragTurnSlop is how far, in device pixels squared, a press moves before it
// is a drag and not a click.
const dragTurnSlop = 9

// dragState is a press held: on a control, which it turns, or on the panel,
// which it pans.
type dragState struct {
	active   bool
	pan      bool
	scene    bool // the model is being turned
	rack     bool // a module is carried by its header (rackhold.go)
	moved    bool
	pressed  time.Time
	cell     int
	control  int
	from     float64 // the knob's turn at the press
	start    [2]float64
	startOff [2]float64
	// rotary is a page knob turned round its middle, at center in device
	// pixels, the pointer last at angle radians from it (knobDrag).
	rotary bool
	center [2]float64
	angle  float64
	turned controlhand.SelectorTurn // a selector's turn not yet stepped
	knob   controlhand.Knob         // a dial, and the hand's turn of it
	turn   controlhand.KnobTurn
	turner AngleTurner // the angle knob held, where that is what is turned
	// step is a cell's step knob held, at page point stepAt: each
	// controlhand.StepDragPx up or down is a notch of it (handAct).
	step   bool
	stepAt [2]float64
	// finger is a finger on a selector (fingerturn.go).
	finger *fingerDrag
	// held is a mouse on the large knob of a headed selector, or with onCap its cap.
	held  *fingerDrag
	onCap bool
	last  [2]float64 // where the mouse on the cap was from the middle
}

// overPointer gives a pointer event to what is over the panel, a list, a menu or the rack's
// editor, and opens the menus. It reports whether the panel has no part in it.
func (c *Canvas) overPointer(e glterm.MouseEvent) bool {
	switch {
	case c.list != nil:
		c.listPointer(e)
	case c.menu != nil:
		c.pointerOver, c.hoverControl = false, -1
		c.menuPointer(e)
	case c.editorTakes(e):
		c.pointerOver, c.hoverControl = false, -1
		c.editorPointer(e)
	case c.menuPress(e):
	default:
		return false
	}
	return true
}

// Pointer acts on a pointer event at device pixels of the image.
func (c *Canvas) Pointer(e glterm.MouseEvent) {
	// The tooltip follows the pointer at once, not at the next redraw.
	defer c.tipUpdate()
	c.finger = touchFirst || e.Mods&ModFinger != 0
	e.Mods &^= ModFinger
	x, y := float64(e.X), float64(e.Y)
	at := c.toSurface(x, y)
	c.pointerAt = image.Pt(int(x), int(y))
	c.pointerOver = c.pointerAt.In(c.content)
	if c.overPointer(e) {
		return
	}
	switch {
	case e.Button == glterm.WheelUp || e.Button == glterm.WheelDown:
		c.wheelEvent(e, x, y, at)
	case e.Action == glterm.Move:
		c.touchMove(x, y)
		switch {
		case c.drag.scene:
			c.menuStray(x, y)
			c.sceneAct(x, y, shiftedKind("move", e.Mods), 0)
		case c.keyDown >= 0:
			c.act(&c.parts[c.keyDown], x, y, "drag")
		case c.drag.rack:
			c.rackAct(x, y, "drag")
		case c.drag.active:
			c.dragTo(e.Mods, x, y)
		default:
			c.hoverAt(at, x, y)
		}
	case e.Action == glterm.Press:
		c.touched = true
		c.held[int(e.Button)] = true
		if c.edit != nil && !image.Pt(int(x), int(y)).In(c.editRect()) {
			// A press away from the field leaves the text as it was.
			c.editClose()
		}
		if e.Button == glterm.ButtonLeft && c.onScene(x, y) {
			c.drag = dragState{active: true, scene: true, start: [2]float64{x, y}, pressed: c.now()}
			c.sceneAct(x, y, "down", 0)
			break
		}
		c.phone.scrollAt = c.phone.scroll
		if c.phone.offer && image.Pt(int(x), int(y)).In(c.phone.back) {
			c.phone.choice = rackphone.ChoiceAuto
			c.drawnView = viewKey{}
			break
		}
		if c.phone.on && image.Pt(int(x), int(y)).In(c.phone.tabs) {
			if e.Button == glterm.ButtonLeft {
				c.phoneTabPress(x)
			}
			break
		}
		if !image.Pt(int(x), int(y)).In(c.rack) {
			break
		}
		if p := c.partAt(x, y); p >= 0 && e.Button == glterm.ButtonLeft {
			// The page's own parts: a key, a pad, a button.
			c.act(&c.parts[p], x, y, "click")
			if c.parts[p].key {
				c.keyDown = p
			}
			break
		}
		if e.Button == glterm.ButtonLeft && c.rackPress(x, y) {
			break
		}
		c.press(e, x, y, at)
		c.drag.pressed = c.now()
		c.touchPressNote()
	case e.Action == glterm.Release:
		delete(c.held, int(e.Button))
		c.touchLift()
		if c.drag.scene {
			c.sceneAct(x, y, shiftedKind("up", e.Mods), 0) // a shift click on the Grid narrows its sweep
		}
		if c.keyDown >= 0 {
			c.act(&c.parts[c.keyDown], x, y, "release")
			c.keyDown = -1
		}
		if c.drag.rack {
			c.rackAct(x, y, "release")
		}
		if c.drag.finger != nil {
			c.fingerLift(x, y)
		} else if c.drag.held != nil && c.drag.moved {
			c.set(c.drag.control, c.drag.held.value)
		} else if c.dragTurning() && !c.drag.moved {
			c.clicked(x, y)
		}
		c.knobRest()
		if c.phone.on && c.drag.pan {
			bs := max(c.baseScale, 1e-6)
			if step := rackphone.Swipe((x-c.drag.start[0])/bs, (y-c.drag.start[1])/bs); step != 0 {
				c.phoneStep(step)
			}
		}
		if len(c.held) == 0 {
			c.drag = dragState{}
		}
		c.hoverAt(at, x, y)
	}
}

// wheelEvent takes one turn of the wheel over the model or the panel.
func (c *Canvas) wheelEvent(e glterm.MouseEvent, x, y float64, at image.Point) {
	// How far, in device pixels down: what the window says, or a notch.
	dist := float64(e.Scroll)
	click := dist == 0
	if click {
		dist = wheelNotch * c.baseScale
		if e.Button == glterm.WheelUp {
			dist = -dist
		}
	}
	if c.onScene(x, y) {
		c.sceneAct(x, y, "wheel", dist/max(c.baseScale, 1e-6))
		return
	}
	when := c.eventAt
	if when.IsZero() {
		when = c.now()
	}
	notches := c.roll.Notches(dist/max(c.baseScale, 1e-6), float64(when.UnixMicro())/1000, click)
	c.wheel(e.Mods, x, y, at, notches, dist)
}

// clicked is a control pressed and let go with no turn. On a selector's display
// that opens its list. On its knob it does nothing, as on the page's; one with
// no knob is stepped on.
func (c *Canvas) clicked(x, y float64) {
	i := c.drag.control
	ctl := &c.surf.Controls[i]
	switch {
	case !ctl.IsSelect:
	case c.headed(i):
		c.headedClick(i, x, y)
	case c.clickLists(x, y):
		c.listOpen(i, listAll)
	case !c.drag.rotary:
		c.set(i, controlsurface.Toggled(ctl))
	}
}

// hoverAt notes the cell, and the lamp or pin, under at.
func (c *Canvas) hoverAt(at image.Point, x, y float64) {
	if h, ok := c.sceneActor.(SceneHoverer); ok && c.onScene(x, y) {
		w, high, sx, sy := c.sceneAt(x, y)
		h.SceneHover(w, high, sx, sy)
	}
	if !image.Pt(int(x), int(y)).In(c.content) {
		c.hover, c.hoverControl = -1, -1
		return
	}
	if c.pageOn() {
		c.hover = -1
		c.hoverControl = c.pageControlAt(c.deviceToPage(x, y))
		return
	}
	c.hover = c.surf.Layout.CellAt(at)
	c.hoverControl = c.memberAt(c.hover, at)
}

// memberAt is the control under at in a cell of lamps or pins, or -1.
func (c *Canvas) memberAt(cell int, at image.Point) int {
	if cell < 0 {
		return -1
	}
	cl := c.surf.Layout.Cells[cell]
	switch cl.Kind {
	case controlsurface.CellLamps:
		if k := (at.Y - cl.Rect.Min.Y) / controlsurface.LampPitch; k >= 0 && k < len(cl.Members) {
			return cl.Members[k]
		}
	case controlsurface.CellPins:
		if row, col, ok := cl.Pins.PinAt(cl.Rect.Min.X, cl.Rect.Min.Y, at.X, at.Y); ok {
			return cl.Pins.At[row][col]
		}
	}
	return -1
}

func (c *Canvas) set(i int, value string) {
	if i < 0 || value == c.surf.Controls[i].Value {
		return
	}
	c.errText = ""
	if err := c.surf.Set(i, value); err != nil {
		c.errText = err.Error()
	}
}

func (c *Canvas) press(e glterm.MouseEvent, x, y float64, at image.Point) {
	c.hoverAt(at, x, y)
	cell := c.hover
	panStart := dragState{active: true, pan: true, start: [2]float64{x, y}, startOff: c.offset}
	if c.pageOn() {
		c.pagePress(e, x, y, panStart)
		return
	}
	if cell < 0 || e.Button == glterm.ButtonMiddle {
		c.drag = panStart
		return
	}
	cl := c.surf.Layout.Cells[cell]
	if cl.Kind != controlsurface.CellDial {
		if i := c.hoverControl; i >= 0 && e.Button == glterm.ButtonLeft {
			c.switchThrow(i, x, y)
		}
		return
	}
	if e.Button == glterm.ButtonRight {
		c.surf.Cycle(cell, -1)
		return
	}
	if at.Y < cl.Rect.Min.Y+legendBand {
		c.surf.Cycle(cell, 1)
		return
	}
	i := c.surf.Shown(cell)
	if i < 0 {
		return
	}
	ctl := &c.surf.Controls[i]
	switch {
	case e.Mods&glterm.Ctrl != 0:
		c.set(i, controlsurface.Default(ctl))
	case ctl.IsSwitch:
		c.switchThrow(i, x, y)
	case ctl.IsText && c.chrome != nil && strings.HasPrefix(ctl.ID, equationPrefix):
		c.chrome.EquationShow(c.equationLines())
	case ctl.IsText:
		c.editOpen(i, cell, "")
	default:
		c.drag = dragState{active: true, cell: cell, control: i, from: controlsurface.Turn(ctl), start: [2]float64{x, y}}
	}
}

// pagePress is a press in the page look, on the control under it: a switch
// is thrown, a text control opened, a selector stepped when let go without
// a turn, and anything else turned by a drag. A press on no control pans.
func (c *Canvas) pagePress(e glterm.MouseEvent, x, y float64, panStart dragState) {
	if e.Button == glterm.ButtonLeft && e.Mods&glterm.Ctrl != 0 && c.homePress(x, y) {
		return
	}
	if e.Button == glterm.ButtonLeft && (c.headedPress(x, y) || c.smallKnobPress(x, y) || c.handPress(x, y) || c.optionPress(x, y) || c.readoutPress(x, y)) {
		return
	}
	i := c.hoverControl
	if fr, ok := c.chrome.(Fronted); ok && i < 0 && e.Button == glterm.ButtonLeft && c.sceneActor != nil && fr.FrontShown() {
		// The panel between its controls is behind the model, which the press is on.
		c.drag = dragState{active: true, scene: true}
		c.sceneAct(x, y, "down", 0)
		return
	}
	if i < 0 || e.Button == glterm.ButtonMiddle {
		c.drag = panStart
		return
	}
	if mark, _ := c.pageHandAt(x, y); mark == "fine" {
		i = c.angleRateOf(i)
	}
	ctl := &c.surf.Controls[i]
	c.infoBayFollow(ctl)
	switch {
	case e.Button == glterm.ButtonRight:
		// The left button alone works the panel, as on the page.
	case e.Mods&glterm.Ctrl != 0:
		c.set(i, controlsurface.Default(ctl))
	case ctl.IsSwitch:
		c.switchThrow(i, x, y)
	case ctl.IsText && c.chrome != nil && strings.HasPrefix(ctl.ID, equationPrefix):
		c.chrome.EquationShow(c.equationLines())
	case ctl.IsText:
		c.editOpen(i, -1, "")
		if b, ok := c.surf.Picture.Ctls[ctl.ID]; ok {
			c.edit.page, c.edit.onPage = b, true
			c.editDamage()
		}
	default:
		if c.finger && ctl.IsSelect {
			c.fingerPress(i, x, y)
			return
		}
		if !c.finger && !image.Pt(int(x), int(y)).In(c.selectorReadout(i)) && !c.headedDisplayOn(i, x, y) && c.pageKnobBeside(ctl, x, y) {
			c.drag = panStart
			return
		}
		c.drag = dragState{active: true, cell: -1, control: i, from: controlsurface.Turn(ctl), start: [2]float64{x, y}}
		mark, _ := c.pageHandAt(x, y)
		c.knobDragStart(ctl, x, y, mark == "fine")
	}
}

// textNext opens the model's next text control after the last one opened
// (an equation, a banner) on the status line. The page types them in a
// window of its own, which the page look has no place for.
func (c *Canvas) textNext() {
	if c.chrome != nil {
		if lines := c.equationLines(); len(lines) > 0 {
			c.chrome.EquationShow(lines)
			return
		}
	}
	in := c.surf.TextInUse()
	if len(in) == 0 {
		return
	}
	next := in[0]
	for k, i := range in {
		if i == c.textLast && k+1 < len(in) {
			next = in[k+1]
		}
	}
	c.textLast = next
	c.editOpen(next, -1, "")
}

func (c *Canvas) dragTo(mods glterm.Mods, x, y float64) {
	if c.drag.step {
		c.stepDragTo(y)
		return
	}
	if c.drag.finger != nil {
		c.fingerMove(x, y)
		return
	}
	dx, dy := x-c.drag.start[0], y-c.drag.start[1]
	slop := float64(dragTurnSlop)
	if c.finger && c.dragTurning() && c.surf.Controls[c.drag.control].IsSelect {
		tap := controlhand.FingerTapMost * c.baseScale
		slop = tap * tap
	}
	if dx*dx+dy*dy > slop {
		c.drag.moved = true
	}
	if c.drag.pan && c.phone.on {
		if dy*dy > dx*dx {
			c.phone.scroll = c.phone.scrollAt - dy
		}
		return
	}
	if c.drag.pan {
		c.offset = [2]float64{c.drag.startOff[0] - dx, c.drag.startOff[1] - dy}
		return
	}
	if ctl := &c.surf.Controls[c.drag.control]; c.finger && ctl.IsSelect && !c.drag.moved {
		return // still a tap
	}
	ctl := &c.surf.Controls[c.drag.control]
	if c.drag.rotary {
		c.knobDragTo(ctl, x, y, mods&glterm.Shift != 0)
		return
	}
	c.set(c.drag.control, controlsurface.Dragged(ctl, c.drag.from, dx/c.scale, dy/c.scale, mods&glterm.Shift != 0))
}

// wheel turns the control under the wheel a step a notch, none while a
// touchpad's slide is short of one, or scrolls the rack when there is no
// control; with Ctrl held it zooms.
func (c *Canvas) wheel(mods glterm.Mods, x, y float64, at image.Point, notches int, dist float64) {
	if mods&glterm.Ctrl != 0 {
		z := c.zoom * 1.1
		if dist > 0 {
			z = c.zoom / 1.1
		}
		c.zoomTo(z, x-float64(c.rack.Min.X), y-float64(c.rack.Min.Y))
		return
	}
	if c.handWheel(x, y, notches) || c.readoutWheel(x, y, notches) {
		return
	}
	c.hoverAt(at, x, y)
	i := c.hoverControl
	if c.hover >= 0 && c.surf.Layout.Cells[c.hover].Kind == controlsurface.CellDial {
		i = c.surf.Shown(c.hover)
	}
	if c.pageOn() && !c.pageKnobAt(c.deviceToPage(x, y)) {
		// The page's knobs take the wheel; the rest of the panel scrolls.
		i = -1
	}
	if i >= 0 && !c.surf.Controls[i].IsText && !c.surf.Controls[i].IsSwitch {
		if notches == 0 {
			return
		}
		if c.pageOn() {
			mark, _ := c.pageHandAt(x, y)
			c.knobNudge(i, notches, mark == "fine")
		} else {
			c.set(i, controlsurface.Stepped(&c.surf.Controls[i], notches))
		}
		return
	}
	step := dist
	if mods&glterm.Shift != 0 {
		c.offset[0] += step
	} else {
		c.offset[1] += step
	}
}

// zoomTo sets the zoom, keeping the surface's point at x, y of the rack area
// where it is.
func (c *Canvas) zoomTo(z, x, y float64) {
	z = zoomClamp(z)
	k := z / c.zoom
	c.offset = [2]float64{(c.offset[0]+x)*k - x, (c.offset[1]+y)*k - y}
	c.zoom, c.zoomFit = z, false
}

// Key acts on a key, and reports whether it asks the rack to stop (Alt+Q).
func (c *Canvas) Key(e glterm.KeyEvent) (stop bool) {
	if c.list != nil {
		c.listKey(e)
		return false
	}
	if c.menu != nil && e.Key == glterm.KeyEscape {
		c.menuClose()
		return false
	}
	if c.editor != nil && (c.editor.typing || e.Key == glterm.KeyEscape) {
		c.editorKey(e)
		return false
	}
	if c.edit != nil {
		c.editKey(e)
		return false
	}
	if c.keypadPlay(e, true) || c.keyPlay(e, true) {
		return false
	}
	if c.arrowNudge(e) {
		return false
	}
	step := 40 * c.scale
	page := float64(c.rack.Dy()) * 0.9
	switch e.Key {
	case glterm.KeyUp:
		c.offset[1] -= step
	case glterm.KeyDown:
		c.offset[1] += step
	case glterm.KeyLeft:
		c.offset[0] -= step
	case glterm.KeyRight:
		c.offset[0] += step
	case glterm.KeyPageUp:
		c.offset[1] -= page
	case glterm.KeyPageDown:
		c.offset[1] += page
	case glterm.KeyEnter:
		c.editOpenHovered()
	case glterm.KeyHome:
		c.offset = [2]float64{}
	case glterm.KeyNone:
		// Plain letters the rack plays are its notes, as on the page; Alt reaches
		// these shortcuts under them.
		if e.Mods&(glterm.Ctrl|glterm.Meta) != 0 {
			return false
		}
		switch e.Rune {
		case 'q', 'Q':
			return true
		case 'm', 'M':
			c.sceneOn = !c.sceneOn && c.sceneAvailable
		case 'l', 'L':
			c.pageLook = !c.pageLook
			c.hover, c.hoverControl = -1, -1
		case 'i', 'I':
			if i, ok := c.surf.Index(infoSwitch); ok && c.chrome != nil {
				c.set(i, controlsurface.Toggled(&c.surf.Controls[i]))
			}
		case 't', 'T':
			c.textNext()
		case '+', '=':
			c.zoomTo(c.zoom*1.25, 0, 0)
		case '-':
			c.zoomTo(c.zoom/1.25, 0, 0)
		case '0':
			c.zoomTo(1, 0, 0)
			c.zoomFit = true
		}
	}
	return false
}

// arrowNudge turns the knob under the pointer a wheel's step for an arrow
// key, up and right up, and reports whether it did: the page's arrows nudge
// the knob they point at (pkg/attractor knobkeys_js.go), and scroll only
// off a knob.
func (c *Canvas) arrowNudge(e glterm.KeyEvent) bool {
	if e.Mods&(glterm.Ctrl|glterm.Alt|glterm.Meta) != 0 || !c.pageOn() || !c.pointerOver {
		return false
	}
	var notches int
	switch e.Key {
	case glterm.KeyUp, glterm.KeyRight:
		notches = 1
	case glterm.KeyDown, glterm.KeyLeft:
		notches = -1
	default:
		return false
	}
	x, y := float64(c.pointerAt.X), float64(c.pointerAt.Y)
	i := c.hoverControl
	if i < 0 || !c.pageKnobAt(c.deviceToPage(x, y)) || c.surf.Controls[i].IsText || c.surf.Controls[i].IsSwitch ||
		controlsurface.HueRing(&c.surf.Controls[i]) { // which the page's arrows do not turn
		return false
	}
	if _, ok := c.angleKnobAt(&c.surf.Controls[i], x, y); ok {
		return false // nor the angle knobs
	}
	mark, _ := c.pageHandAt(x, y)
	c.knobNudge(i, notches, mark == "fine")
	return true
}

// clickLists reports whether a click at x, y of the selector pressed opens its
// list rather than stepping it: one on its display, or a finger's.
func (c *Canvas) clickLists(x, y float64) bool {
	return image.Pt(int(x), int(y)).In(c.selectorReadout(c.drag.control)) ||
		c.finger && len(c.surf.Controls[c.drag.control].Options) > 2
}
