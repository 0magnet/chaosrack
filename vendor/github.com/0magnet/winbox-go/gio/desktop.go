// Package winboxgio draws winbox-go windows with Gio. The window rules come
// from package wm, the same ones the DOM package uses, so a window here
// drags, resizes, minimizes, maximizes, goes fullscreen and docks as it does
// in the browser, and its frame looks the same: the title bar, the white
// title, the min, max, full and close buttons, and the shadow.
//
// A Desktop holds the windows. Lay it out every frame over the area the
// windows live in; each window's content is a layout.Widget drawn into its
// body. Pointer events on a body go to the content's own handlers, and a
// window that takes focus can hand the key focus to its content.
package winboxgio

import (
	"image"
	"image/color"
	"time"

	"github.com/0magnet/gio/f32"
	"github.com/0magnet/gio/font/gofont"
	"github.com/0magnet/gio/io/event"
	"github.com/0magnet/gio/io/key"
	"github.com/0magnet/gio/io/pointer"
	"github.com/0magnet/gio/layout"
	"github.com/0magnet/gio/op"
	"github.com/0magnet/gio/op/clip"
	"github.com/0magnet/gio/op/paint"
	"github.com/0magnet/gio/text"
	"github.com/0magnet/gio/unit"
	"github.com/0magnet/gio/widget/material"

	"github.com/0magnet/winbox-go/wm"
)

// The colors winbox.css uses.
var (
	ColorTitleBar = color.NRGBA{R: 0x00, G: 0x50, B: 0xff, A: 0xff}
	ColorBody     = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	ColorTitle    = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	ColorBackdrop = color.NRGBA{R: 0x0d, G: 0x11, B: 0x17, A: 0xd9}
)

// Desktop is a set of windows drawn with Gio. Its geometry is in Dp.
type Desktop struct {
	// Manager holds the windows and their rules.
	Manager *wm.Manager
	// Theme draws the titles. Its shaper may be shared with the content.
	Theme *material.Theme

	windows     map[*wm.Window]*Window
	fullscreen  *Window
	focused     *wm.Window
	hover       wm.Part
	hoverWin    *wm.Window
	hoverButton bool
}

// NewDesktop returns a desktop of the given size in Dp. Layout updates the
// size every frame; the one given here is what windows opened before the
// first frame are placed in.
func NewDesktop(width, height float64) *Desktop {
	th := material.NewTheme()
	th.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))
	return &Desktop{
		Manager: wm.NewManager(width, height),
		Theme:   th,
		windows: map[*wm.Window]*Window{},
	}
}

// Window is one window on a Desktop.
type Window struct {
	*wm.Window

	// Content draws the body. The constraints are the body's size exactly.
	Content layout.Widget
	// Background is the frame and title bar color. When BackgroundEnd is
	// set too, the title bar is a left to right gradient between them.
	Background    color.NRGBA
	BackgroundEnd color.NRGBA
	// BodyColor fills the body under the content.
	BodyColor color.NRGBA
	// FocusTag, if set, is given the key focus whenever the window takes
	// focus, so typing goes to the content.
	FocusTag event.Tag

	// BodySeeThrough leaves the body unpainted and lets the pointer through
	// it, to whatever is drawn under the desktop. The content still lays out.
	BodySeeThrough bool

	// HeaderButtons are the page's own words and symbols in the title bar,
	// left of the standard buttons.
	HeaderButtons []HeaderButton
	// TitleSize is the title's size; 0 means winbox.css's 14.
	TitleSize unit.Sp

	desk *Desktop
}

// Options configures a new window: the rules in wm.Options and what Gio
// draws.
type Options struct {
	wm.Options
	Content        layout.Widget
	Background     color.NRGBA
	BackgroundEnd  color.NRGBA
	BodyColor      color.NRGBA
	FocusTag       event.Tag
	BodySeeThrough bool
	HeaderButtons  []HeaderButton
	TitleSize      unit.Sp
}

// Open creates a window. The dock button is shown unless the window has the
// no-dock class.
func (d *Desktop) Open(o *Options) *Window {
	if o == nil {
		o = &Options{}
	}
	w := &Window{
		Content:        o.Content,
		Background:     o.Background,
		BackgroundEnd:  o.BackgroundEnd,
		BodyColor:      o.BodyColor,
		FocusTag:       o.FocusTag,
		BodySeeThrough: o.BodySeeThrough,
		HeaderButtons:  o.HeaderButtons,
		TitleSize:      o.TitleSize,
		desk:           d,
	}
	if w.Background == (color.NRGBA{}) {
		w.Background = ColorTitleBar
	}
	if w.BodyColor == (color.NRGBA{}) {
		w.BodyColor = ColorBody
	}
	co := o.Options
	co.Host = w
	co.DockButton = true
	w.Window = d.Manager.Open(&co, (*surface)(d))
	d.windows[w.Window] = w
	return w
}

// Windows returns the open windows from the bottom of the screen to the top.
func (d *Desktop) Windows() []*Window {
	z := d.Manager.ZOrder()
	out := make([]*Window, 0, len(z))
	for _, c := range z {
		if w := d.windows[c]; w != nil {
			out = append(out, w)
		}
	}
	return out
}

// surface is what the manager tells the Desktop. Gio redraws everything
// every frame from the manager's state, so only removal and fullscreen need
// any work.
type surface Desktop

func (s *surface) Place(*wm.Window, float64, float64) {}
func (s *surface) Size(*wm.Window, float64, float64)  {}
func (s *surface) Class(*wm.Window, string, bool)     {}
func (s *surface) Raise(*wm.Window, int)              {}
func (s *surface) Remove(w *wm.Window) {
	if s.fullscreen != nil && s.fullscreen.Window == w {
		s.fullscreen = nil
	}
	delete(s.windows, w)
}
func (s *surface) FullscreenEnter(w *wm.Window) { s.fullscreen = s.windows[w] }
func (s *surface) FullscreenExit()              { s.fullscreen = nil }
func (s *surface) FullscreenActive() bool       { return s.fullscreen != nil }

// Layout handles the pointer and key events of the last frame and draws
// every window, filling the constraints.
func (d *Desktop) Layout(gtx layout.Context) layout.Dimensions {
	size := gtx.Constraints.Max
	scale := float64(gtx.Metric.PxPerDp)
	if scale == 0 {
		scale = 1
	}
	vw, vh := float64(size.X)/scale, float64(size.Y)/scale
	m := d.Manager
	if vw != m.Width || vh != m.Height {
		m.SetViewport(vw, vh)
	}

	d.events(gtx, scale)

	if f := m.Focused(); f != d.focused {
		d.focused = f
		if w := d.windows[f]; w != nil && w.FocusTag != nil {
			gtx.Execute(key.FocusCmd{Tag: w.FocusTag})
		}
	}

	for _, w := range d.Windows() {
		if w.Hidden {
			continue
		}
		if w.Modal {
			paint.FillShape(gtx.Ops, ColorBackdrop, clip.Rect{Max: size}.Op())
		}
		w.layout(gtx, scale)
	}

	if f := d.fullscreen; f != nil && !f.Closed() {
		d.layoutFullscreen(gtx, f, size)
	}

	// Last, so it sees every event first; PassOp lets each one carry on to
	// the window or content underneath.
	area := clip.Rect{Max: size}.Push(gtx.Ops)
	pass := pointer.PassOp{}.Push(gtx.Ops)
	event.Op(gtx.Ops, d)
	if c := d.cursor(); c != pointer.CursorDefault {
		c.Add(gtx.Ops)
	}
	pass.Pop()
	area.Pop()
	return layout.Dimensions{Size: size}
}

func (d *Desktop) events(gtx layout.Context, scale float64) {
	m := d.Manager
	for {
		ev, ok := gtx.Event(
			pointer.Filter{Target: d, Kinds: pointer.Press | pointer.Drag | pointer.Release | pointer.Move | pointer.Cancel},
			key.Filter{Name: key.NameEscape},
		)
		if !ok {
			break
		}
		switch e := ev.(type) {
		case pointer.Event:
			x, y := float64(e.Position.X)/scale, float64(e.Position.Y)/scale
			switch e.Kind {
			case pointer.Press:
				if e.Buttons == pointer.ButtonPrimary || e.Source == pointer.Touch {
					if b := d.headerButtonAt(x, y); b != nil {
						b.OnPress()
						break
					}
					m.PointerDown(x, y, time.Now())
				}
			case pointer.Drag:
				m.PointerMove(x, y)
			case pointer.Release:
				m.PointerUp(x, y)
			case pointer.Cancel:
				if g := m.Grabbing(); g != nil {
					g.GrabEnd()
				}
			case pointer.Move:
				d.hoverWin, d.hover = m.HitTest(x, y)
				d.hoverButton = d.headerButtonAt(x, y) != nil
			default:
			}
			if e.Kind != pointer.Move {
				d.hoverWin, d.hover = m.HitTest(x, y)
			}
		case key.Event:
			if e.State == key.Press {
				m.KeyPress(wm.KeyEscape)
			}
		}
	}
	// Each window's blocker area takes presses so the windows beneath do not.
	for c := range d.windows {
		for {
			if _, ok := gtx.Event(pointer.Filter{Target: c, Kinds: pointer.Press | pointer.Release | pointer.Drag}); !ok {
				break
			}
		}
	}
}

// headerButtonAt is the header button under x, y in Dp, on the topmost
// window there, or nil.
func (d *Desktop) headerButtonAt(x, y float64) *HeaderButton {
	c, p := d.Manager.HitTest(x, y)
	if w := d.windows[c]; w != nil && p == wm.PartTitle {
		return w.headerButtonAt(x, y)
	}
	return nil
}

// cursor is the one winbox.css gives the part under the pointer.
func (d *Desktop) cursor() pointer.Cursor {
	if g := d.Manager.Grabbing(); g != nil {
		return pointer.CursorGrabbing
	}
	switch d.hover {
	case wm.PartTitle:
		if d.hoverButton {
			return pointer.CursorPointer
		}
		if d.hoverWin != nil && !d.hoverWin.Max && !d.hoverWin.Min && !d.hoverWin.HasClass("no-move") {
			return pointer.CursorAllScroll
		}
	case wm.PartN, wm.PartS:
		return pointer.CursorNorthSouthResize
	case wm.PartE, wm.PartW:
		return pointer.CursorEastWestResize
	case wm.PartNW, wm.PartSE:
		return pointer.CursorNorthWestSouthEastResize
	case wm.PartNE, wm.PartSW:
		return pointer.CursorNorthEastSouthWestResize
	case wm.PartMin, wm.PartMax, wm.PartFull, wm.PartClose, wm.PartDock:
		return pointer.CursorPointer
	default:
	}
	return pointer.CursorDefault
}

// px converts a rectangle in Dp to pixels.
func px(r wm.Rect, scale float64) image.Rectangle {
	return image.Rect(
		int(r.X*scale+0.5), int(r.Y*scale+0.5),
		int((r.X+r.W)*scale+0.5), int((r.Y+r.H)*scale+0.5),
	)
}

func (d *Desktop) layoutFullscreen(gtx layout.Context, w *Window, size image.Point) {
	paint.FillShape(gtx.Ops, w.BodyColor, clip.Rect{Max: size}.Op())
	if w.Content == nil {
		return
	}
	cl := clip.Rect{Max: size}.Push(gtx.Ops)
	cgtx := gtx
	cgtx.Constraints = layout.Exact(size)
	w.Content(cgtx)
	cl.Pop()
}

func offset(gtx layout.Context, p image.Point) op.TransformStack {
	return op.Affine(f32.Affine2D{}.Offset(f32.Pt(float32(p.X), float32(p.Y)))).Push(gtx.Ops)
}
