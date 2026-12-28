//go:build gio && cgo && unix && !js && !android

// Package giooutput is the window that shows a projector the rack's picture and nothing
// else (OUTPUT in the Looks bay): a second Gio window beside the rack's own.
package giooutput

import (
	"image"
	"image/color"
	"time"

	"github.com/0magnet/gio/app"
	"github.com/0magnet/gio/f32"
	"github.com/0magnet/gio/io/event"
	"github.com/0magnet/gio/io/key"
	"github.com/0magnet/gio/io/pointer"
	"github.com/0magnet/gio/io/system"
	"github.com/0magnet/gio/op"
	"github.com/0magnet/gio/op/clip"
	"github.com/0magnet/gio/op/paint"
	"github.com/0magnet/gio/unit"

	"github.com/0magnet/chaosrack/pkg/lookdeck"
	"github.com/0magnet/chaosrack/pkg/rackhost"
)

// Open opens the window on picture. A double click or F11 has it fill the screen, and
// Escape shows it as a window again. closed shuts it.
func Open(picture rackhost.OutputPicture) (closed func(), err error) {
	w := new(app.Window)
	w.Option(app.Title("chaosrack output"), app.Size(unit.Dp(960), unit.Dp(540)))
	go run(w, picture)
	return func() { go w.Perform(system.ActionClose) }, nil
}

// doubleClick is the longest time between its two presses.
const doubleClick = 400 * time.Millisecond

// run is the window's loop until it is shut.
func run(w *app.Window, picture rackhost.OutputPicture) {
	var (
		ops   op.Ops
		whole bool // it fills the screen
		shown *image.RGBA
		img   paint.ImageOp
		// pressed is when the pointer last was.
		pressed = -doubleClick
	)
	wholeSet := func(on bool) {
		if whole = on; on {
			w.Option(app.Fullscreen.Option())
		} else {
			w.Option(app.Windowed.Option())
		}
	}
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			picture.Gone()
			return
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			size := gtx.Constraints.Max
			for {
				ev, ok := gtx.Event(pointer.Filter{Target: w, Kinds: pointer.Press}, key.Filter{Name: key.NameF11}, key.Filter{Name: key.NameEscape})
				if !ok {
					break
				}
				switch ev := ev.(type) {
				case pointer.Event:
					if again := ev.Time-pressed < doubleClick; ev.Kind == pointer.Press {
						pressed = ev.Time
						if again {
							pressed = -doubleClick
							wholeSet(!whole)
						}
					}
				case key.Event:
					if ev.State == key.Press && (ev.Name == key.NameF11 || whole) {
						wholeSet(ev.Name == key.NameF11 && !whole)
					}
				}
			}
			area := clip.Rect{Max: size}.Push(gtx.Ops)
			event.Op(gtx.Ops, w)
			if whole {
				pointer.CursorNone.Add(gtx.Ops)
			}
			paint.Fill(gtx.Ops, color.NRGBA{A: 255})
			m, dim := picture.Newest()
			if m != shown {
				shown = m
				if m != nil {
					img = paint.NewImageOp(m)
				}
			}
			if m != nil {
				pictureDraw(gtx.Ops, img, size, dim)
			}
			fw, fh := 0, 0
			if m != nil {
				fw, fh = lookdeck.Fit(float64(m.Rect.Dx()), float64(m.Rect.Dy()), float64(size.X), float64(size.Y))
			}
			picture.Sized(fw, fh)
			area.Pop()
			gtx.Execute(op.InvalidateCmd{})
			e.Frame(gtx.Ops)
		}
	}
}

// pictureDraw draws img as large as size lets it be, in the middle, darkened by dim.
func pictureDraw(ops *op.Ops, img paint.ImageOp, size image.Point, dim float64) {
	from := img.Size()
	fw, fh := lookdeck.Fit(float64(from.X), float64(from.Y), float64(size.X), float64(size.Y))
	if fw == 0 {
		return
	}
	defer op.Offset(image.Pt((size.X-fw)/2, (size.Y-fh)/2)).Push(ops).Pop()
	func() {
		defer op.Affine(f32.Affine2D{}.Scale(f32.Point{}, f32.Pt(float32(fw)/float32(from.X), float32(fh)/float32(from.Y)))).Push(ops).Pop()
		defer clip.Rect{Max: from}.Push(ops).Pop()
		img.Add(ops)
		paint.PaintOp{}.Add(ops)
	}()
	if dim > 0 {
		defer clip.Rect{Max: image.Pt(fw, fh)}.Push(ops).Pop()
		paint.Fill(ops, color.NRGBA{A: uint8(min(dim, 1)*255 + 0.5)})
	}
}
