//go:build gio && ((cgo && unix) || js)

package giochrome

import (
	"image"

	"github.com/0magnet/gio/io/event"
	"github.com/0magnet/gio/io/key"
	"github.com/0magnet/gio/io/pointer"
	"github.com/0magnet/gio/layout"
	"github.com/0magnet/gio/op"
	"github.com/0magnet/gio/op/clip"
	"github.com/0magnet/gio/op/paint"
	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/rackcanvas"
)

// floatPictures are the rack's menu and its editor, which are over the chrome's windows.
type floatPictures struct {
	shown   []floatPicture
	buttons pointer.Buttons // held on them
	// news is what the pointer did that the rack was not told of yet.
	news []glterm.MouseEvent
}

type floatPicture struct {
	pic paint.ImageOp
	at  image.Rectangle
}

// FloatSet is rackcanvas.Floated's.
func (c *Chrome) FloatSet(floats []rackcanvas.Float) {
	shown := make([]floatPicture, len(floats))
	for i, f := range floats {
		shown[i] = floatPicture{paint.NewImageOp(f.Image), f.At}
	}
	c.later(func(layout.Context) { c.floats.shown = shown })
}

// floatsLayout paints them, and sends the rack what the pointer does on them.
func (c *Chrome) floatsLayout(gtx layout.Context, keys event.Tag) {
	f := &c.floats
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: f, Kinds: pointer.Press | pointer.Release | pointer.Drag | pointer.Move | pointer.Scroll | pointer.Cancel | pointer.Leave,
			ScrollY: pointer.ScrollRange{Min: -1 << 16, Max: 1 << 16}})
		if !ok {
			break
		}
		if e, ok := ev.(pointer.Event); ok {
			if e.Kind == pointer.Press {
				gtx.Execute(key.FocusCmd{Tag: keys}) // the name of a setup is typed to the rack
			}
			f.take(e)
		}
	}
	for len(f.news) > 0 {
		e := f.news[0]
		select {
		case c.events <- rackcanvas.ChromeEvent{Pointer: &e}:
			f.news = f.news[1:]
			continue
		default:
		}
		gtx.Execute(op.InvalidateCmd{}) // the rack is behind: the next frame tries again
		break
	}
	for _, p := range f.shown {
		at := op.Offset(p.at.Min).Push(gtx.Ops)
		p.pic.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		at.Pop()
	}
	// One area for all of them, in the window's pixels: a drag goes on beyond them.
	for _, p := range f.shown {
		area := clip.Rect(p.at).Push(gtx.Ops)
		event.Op(gtx.Ops, f)
		area.Pop()
	}
}

// take notes a pointer event as the rack has them. Of moves it keeps the last in a row.
func (f *floatPictures) take(e pointer.Event) {
	m := glterm.MouseEvent{X: e.Position.X, Y: e.Position.Y}
	if e.Source == pointer.Touch {
		m.Mods = rackcanvas.ModFinger
	}
	add := func(b glterm.Button, a glterm.Action) {
		m.Button, m.Action = b, a
		f.news = append(f.news, m)
	}
	switch e.Kind {
	case pointer.Press, pointer.Release:
		f.buttonsTake(e, add)
	case pointer.Cancel:
		if f.buttons != 0 {
			m.X, m.Y = -1, -1 // let go beside all of it
			f.buttonsTake(pointer.Event{Kind: pointer.Release}, add)
		}
	case pointer.Drag, pointer.Move:
		if n := len(f.news); n > 0 && f.news[n-1].Action == glterm.Move {
			f.news = f.news[:n-1]
		}
		add(glterm.ButtonNone, glterm.Move)
	case pointer.Leave:
		add(glterm.ButtonNone, glterm.Move)
	case pointer.Scroll:
		if m.Scroll = e.Scroll.Y; m.Scroll < 0 {
			add(glterm.WheelUp, glterm.Press)
		} else if m.Scroll > 0 {
			add(glterm.WheelDown, glterm.Press)
		}
	}
}

// buttonsTake says which buttons e changed.
func (f *floatPictures) buttonsTake(e pointer.Event, add func(glterm.Button, glterm.Action)) {
	now, does := e.Buttons, glterm.Press
	if e.Kind == pointer.Release {
		does = glterm.Release
	}
	if e.Source == pointer.Touch {
		now = 0
		if does == glterm.Press {
			now = pointer.ButtonPrimary
		}
	}
	for _, b := range []struct {
		gio  pointer.Buttons
		term glterm.Button
	}{{pointer.ButtonPrimary, glterm.ButtonLeft}, {pointer.ButtonSecondary, glterm.ButtonRight}, {pointer.ButtonTertiary, glterm.ButtonMiddle}} {
		if (now^f.buttons)&b.gio != 0 {
			add(b.term, does)
		}
	}
	f.buttons = now
}
