//go:build cgo && !js

package giosurface

import (
	"image"

	"github.com/0magnet/gio/f32"
	"github.com/0magnet/gio/io/event"
	"github.com/0magnet/gio/io/key"
	"github.com/0magnet/gio/io/pointer"
	"github.com/0magnet/gio/layout"
	"github.com/0magnet/gio/op/clip"

	"github.com/0magnet/chaosrack/gio/controlsurface"
)

// legendBand is the top of a dial's cell, its legend window, which a press
// on steps to the cell's next control rather than turning the knob.
const legendBand = 16

// pointer takes what the pointer did over the rack since the last frame,
// and listens over the rack area for the next.
func (rw *rackWindow) pointer(gtx layout.Context, surf *controlsurface.Surface) {
	const far = 1 << 20
	for {
		ev, ok := gtx.Event(pointer.Filter{
			Target:  rw,
			Kinds:   pointer.Press | pointer.Release | pointer.Drag | pointer.Move | pointer.Scroll | pointer.Cancel | pointer.Leave,
			ScrollX: pointer.ScrollRange{Min: -far, Max: far},
			ScrollY: pointer.ScrollRange{Min: -far, Max: far},
		})
		if !ok {
			break
		}
		if pe, ok := ev.(pointer.Event); ok {
			rw.pointerEvent(surf, pe)
		}
	}
	area := clip.Rect(rw.rack).Push(gtx.Ops)
	event.Op(gtx.Ops, rw)
	area.Pop()
}

func (rw *rackWindow) pointerEvent(surf *controlsurface.Surface, e pointer.Event) {
	p := e.Position.Sub(f32.Pt(float32(rw.rack.Min.X), float32(rw.rack.Min.Y)))
	at := rw.toSurface(p)
	switch e.Kind {
	case pointer.Move:
		rw.hoverAt(surf, at)
	case pointer.Leave, pointer.Cancel:
		rw.hover, rw.hoverControl = -1, -1
		rw.drag = dragState{}
	case pointer.Press:
		rw.press(surf, e, p, at)
	case pointer.Drag:
		rw.dragTo(surf, e, p)
	case pointer.Release:
		if rw.drag.active && !rw.drag.pan && !rw.drag.moved {
			// A click on a selector steps it on, as a press on the page's
			// rotary does.
			if c := &surf.Controls[rw.drag.control]; c.IsSelect {
				rw.set(surf, rw.drag.control, controlsurface.Toggled(c))
			}
		}
		rw.drag = dragState{}
		rw.hoverAt(surf, at)
	case pointer.Scroll:
		rw.scroll(surf, e, p, at)
	}
}

// hoverAt notes the cell, and the lamp or pin, under at.
func (rw *rackWindow) hoverAt(surf *controlsurface.Surface, at image.Point) {
	rw.hover = surf.Layout.CellAt(at)
	rw.hoverControl = rw.memberAt(surf, rw.hover, at)
}

// memberAt is the control under at in a cell of lamps or pins, or -1.
func (rw *rackWindow) memberAt(surf *controlsurface.Surface, cell int, at image.Point) int {
	if cell < 0 {
		return -1
	}
	c := surf.Layout.Cells[cell]
	switch c.Kind {
	case controlsurface.CellLamps:
		if k := (at.Y - c.Rect.Min.Y) / controlsurface.LampPitch; k >= 0 && k < len(c.Members) {
			return c.Members[k]
		}
	case controlsurface.CellPins:
		if row, col, ok := c.Pins.PinAt(c.Rect.Min.X, c.Rect.Min.Y, at.X, at.Y); ok {
			return c.Pins.At[row][col]
		}
	}
	return -1
}

func (rw *rackWindow) set(surf *controlsurface.Surface, i int, value string) {
	if i < 0 || value == surf.Controls[i].Value {
		return
	}
	rw.surf.err = ""
	if err := surf.Set(i, value); err != nil {
		rw.surf.err = err.Error()
	}
	rw.win.Invalidate()
}

func (rw *rackWindow) press(surf *controlsurface.Surface, e pointer.Event, p f32.Point, at image.Point) {
	rw.hoverAt(surf, at)
	cell := rw.hover
	panStart := dragState{active: true, pan: true, start: p, startOff: rw.offset}
	if cell < 0 || e.Buttons.Contain(pointer.ButtonTertiary) {
		rw.drag = panStart
		return
	}
	c := surf.Layout.Cells[cell]
	if c.Kind != controlsurface.CellDial {
		if i := rw.hoverControl; i >= 0 && e.Buttons.Contain(pointer.ButtonPrimary) {
			rw.set(surf, i, controlsurface.Toggled(&surf.Controls[i]))
		}
		return
	}
	if e.Buttons.Contain(pointer.ButtonSecondary) {
		surf.Cycle(cell, -1)
		return
	}
	if at.Y < c.Rect.Min.Y+legendBand {
		surf.Cycle(cell, 1)
		return
	}
	i := surf.Shown(cell)
	if i < 0 {
		return
	}
	ctl := &surf.Controls[i]
	switch {
	case e.Modifiers.Contain(key.ModCtrl):
		rw.set(surf, i, controlsurface.Default(ctl))
	case ctl.IsSwitch:
		rw.set(surf, i, controlsurface.Toggled(ctl))
	case ctl.IsText:
	default:
		rw.drag = dragState{active: true, cell: cell, control: i, from: controlsurface.Turn(ctl), start: p}
	}
}

func (rw *rackWindow) dragTo(surf *controlsurface.Surface, e pointer.Event, p f32.Point) {
	if !rw.drag.active {
		return
	}
	d := p.Sub(rw.drag.start)
	if d.X*d.X+d.Y*d.Y > 9 {
		rw.drag.moved = true
	}
	if rw.drag.pan {
		rw.offset = rw.drag.startOff.Sub(d)
		rw.win.Invalidate()
		return
	}
	ctl := &surf.Controls[rw.drag.control]
	s := float32(rw.scale)
	rw.set(surf, rw.drag.control, controlsurface.Dragged(ctl, rw.drag.from, float64(d.X/s), float64(d.Y/s), e.Modifiers.Contain(key.ModShift)))
}

// scroll turns the control under the wheel a step a notch, or scrolls the
// rack when there is none; with Ctrl held it zooms.
func (rw *rackWindow) scroll(surf *controlsurface.Surface, e pointer.Event, p f32.Point, at image.Point) {
	if e.Modifiers.Contain(key.ModCtrl) {
		if e.Scroll.Y < 0 {
			rw.zoomTo(rw.zoom*1.1, p)
		} else if e.Scroll.Y > 0 {
			rw.zoomTo(rw.zoom/1.1, p)
		}
		rw.win.Invalidate()
		return
	}
	rw.hoverAt(surf, at)
	i := rw.hoverControl
	if rw.hover >= 0 && surf.Layout.Cells[rw.hover].Kind == controlsurface.CellDial {
		i = surf.Shown(rw.hover)
	}
	if i >= 0 && e.Scroll.Y != 0 && !surf.Controls[i].IsText && !surf.Controls[i].IsSwitch {
		notches := 1
		if e.Scroll.Y > 0 {
			notches = -1
		}
		rw.set(surf, i, controlsurface.Stepped(&surf.Controls[i], notches))
		return
	}
	sc := e.Scroll
	if e.Modifiers.Contain(key.ModShift) {
		sc.X, sc.Y = sc.Y, sc.X
	}
	rw.offset = rw.offset.Add(sc.Mul(2))
	rw.win.Invalidate()
}
