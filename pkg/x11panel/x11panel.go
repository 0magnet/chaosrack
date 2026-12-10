//go:build unix && !android && !ios

// Package x11panel is an experimental native preview of chaosrack's panel in
// an X11 window, spoken to over the X protocol in Go with jezek/xgb: no cgo
// and no X libraries, so the default pure-Go build has it, on an X server or
// XWayland. It follows progterm's x11term (github.com/0magnet/progterm).
//
// The panel is composed on the CPU by pkg/panelatlas, and only the dials that
// changed are sent, each with a PutImage.
package x11panel

import (
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/shm"
	"github.com/jezek/xgb/xproto"

	"github.com/0magnet/chaosrack/pkg/framestats"
	"github.com/0magnet/chaosrack/pkg/panelatlas"
)

// frameRate is how often a frame is drawn. PutImage has no vertical sync,
// so the window keeps the rate of the 60 Hz displays it is meant for.
const frameRate = 60

// Options are what Run needs besides the panel.
type Options struct {
	// Display is the X display to open, $DISPLAY when empty.
	Display string
	// SharedMemoryOff sends every frame over the connection with PutImage,
	// even where the server takes MIT-SHM images.
	SharedMemoryOff bool
	// BenchSeconds, when above 0, closes the window after that many seconds
	// past framestats.Warmup and writes the frame statistics to BenchOutput
	// as one JSON line.
	BenchSeconds float64
	BenchOutput  io.Writer
}

// Run opens a window on the panel and draws it until the window is closed,
// Q is pressed, or a benchmark ends.
func Run(p *panelatlas.Panel, opt Options) error {
	if opt.Display == "" && os.Getenv("DISPLAY") == "" {
		return errors.New("x11: no X display: $DISPLAY is not set; chaosrack x11 needs an X server or XWayland")
	}
	w, err := open(p, opt.Display)
	if err != nil {
		return err
	}
	w.sharedUnavailable = opt.SharedMemoryOff
	defer w.conn.Close()
	defer w.sharedClose()
	return w.run(opt)
}

// window is the X window and the canvas it shows.
type window struct {
	conn     *xgb.Conn
	setup    *xproto.SetupInfo
	screen   *xproto.ScreenInfo
	win      xproto.Window
	gc       xproto.Gcontext
	format   pixelFormat
	wmDelete xproto.Atom
	protocol xproto.Atom
	quitKeys map[xproto.Keycode]bool
	canvas   *panelatlas.Canvas
	size     image.Point
	buf      []byte
	changed  []image.Rectangle
	exposed  []image.Rectangle
	// shared is the window's image in MIT-SHM memory, nil where frames go
	// with PutImage: the server lacks the extension, is on another machine,
	// or this system has no SysV shared memory.
	shared            *sharedImage
	sharedUnavailable bool
}

func open(p *panelatlas.Panel, display string) (*window, error) {
	xgb.Logger.SetOutput(io.Discard) // it reports, on stderr, an X authority file that is not there
	conn, err := xgb.NewConnDisplay(display)
	if err != nil {
		return nil, fmt.Errorf("x11: cannot open the X display: %w", err)
	}
	w := &window{conn: conn, setup: xproto.Setup(conn), canvas: panelatlas.CanvasNew(p),
		size: image.Pt(panelatlas.Width, panelatlas.Height)}
	w.screen = w.setup.DefaultScreen(conn)
	if err := w.init(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("x11: %w", err)
	}
	return w, nil
}

func (w *window) init() error {
	var err error
	if w.format, err = pixelFormatOf(w.setup, w.screen); err != nil {
		return err
	}
	if w.protocol, err = atomIntern(w.conn, "WM_PROTOCOLS"); err != nil {
		return err
	}
	if w.wmDelete, err = atomIntern(w.conn, "WM_DELETE_WINDOW"); err != nil {
		return err
	}
	if err := w.quitKeysLoad(); err != nil {
		return err
	}
	w.size.X = min(w.size.X, int(w.screen.WidthInPixels))
	w.size.Y = min(w.size.Y, int(w.screen.HeightInPixels))
	return w.windowCreate()
}

func atomIntern(c *xgb.Conn, name string) (xproto.Atom, error) {
	r, err := xproto.InternAtom(c, false, uint16(len(name)), name).Reply() //nolint:gosec // a short name
	if err != nil {
		return 0, err
	}
	return r.Atom, nil
}

// Keysyms of q and Q (X11/keysymdef.h, XK_q and XK_Q).
const (
	keysymLowerQ = 0x71
	keysymUpperQ = 0x51
)

// quitKeysLoad finds the keycodes that type a Q.
func (w *window) quitKeysLoad() error {
	first, last := w.setup.MinKeycode, w.setup.MaxKeycode
	km, err := xproto.GetKeyboardMapping(w.conn, first, byte(int(last)-int(first)+1)).Reply() //nolint:gosec // keycodes are 8 to 255
	if err != nil {
		return err
	}
	w.quitKeys = map[xproto.Keycode]bool{}
	per := int(km.KeysymsPerKeycode)
	for i, s := range km.Keysyms {
		if s == keysymLowerQ || s == keysymUpperQ {
			w.quitKeys[first+xproto.Keycode(i/per)] = true //nolint:gosec // within the keycode range
		}
	}
	return nil
}

func (w *window) windowCreate() error {
	c := w.conn
	id, err := xproto.NewWindowId(c)
	if err != nil {
		return err
	}
	w.win = id
	mask := uint32(xproto.EventMaskExposure | xproto.EventMaskKeyPress | xproto.EventMaskStructureNotify)
	bg := w.format.pixel(panelatlas.ColorBackground.R, panelatlas.ColorBackground.G, panelatlas.ColorBackground.B)
	if err := xproto.CreateWindowChecked(c, w.screen.RootDepth, w.win, w.screen.Root, 0, 0,
		uint16(w.size.X), uint16(w.size.Y), 0, xproto.WindowClassInputOutput, w.screen.RootVisual, //nolint:gosec // a window size
		xproto.CwBackPixel|xproto.CwEventMask, []uint32{bg, mask}).Check(); err != nil {
		return err
	}
	if w.gc, err = xproto.NewGcontextId(c); err != nil {
		return err
	}
	xproto.CreateGC(c, w.gc, xproto.Drawable(w.win), 0, nil)
	const title = "chaosrack x11 panel (preview)"
	w.propertySet(xproto.AtomWmName, xproto.AtomString, 8, []byte(title))
	w.propertySet(xproto.AtomWmClass, xproto.AtomString, 8, []byte("chaosrack\x00Chaosrack\x00"))
	w.propertySet(w.protocol, xproto.AtomAtom, 32, u32(uint32(w.wmDelete)))
	return xproto.MapWindowChecked(c, w.win).Check()
}

func (w *window) propertySet(prop, typ xproto.Atom, format byte, value []byte) {
	xproto.ChangeProperty(w.conn, xproto.PropModeReplace, w.win, prop, typ, format, uint32(len(value)*8/int(format)), value) //nolint:gosec // a property's length
}

// u32 is vs in the byte order of this end of the connection.
func u32(vs ...uint32) []byte {
	b := make([]byte, 4*len(vs))
	for i, v := range vs {
		xgb.Put32(b[4*i:], v)
	}
	return b
}

func (w *window) run(opt Options) error {
	events := make(chan xgb.Event, 64)
	go func() {
		for {
			ev, xerr := w.conn.WaitForEvent()
			if ev == nil && xerr == nil {
				close(events)
				return
			}
			if ev != nil {
				events <- ev
			}
		}
	}()
	tick := time.NewTicker(time.Second / frameRate)
	defer tick.Stop()
	var (
		stats   framestats.Recorder
		started = time.Now()
	)
	for {
		select {
		case ev, ok := <-events:
			if !ok {
				return errors.New("x11: the X server closed the connection")
			}
			if w.eventQuits(ev) {
				return nil
			}
		case now := <-tick.C:
			if err := w.frame(now.Sub(started).Seconds()); err != nil {
				return err
			}
			if opt.BenchSeconds > 0 {
				done := time.Now()
				stats.Frame(done)
				if stats.Done(done, opt.BenchSeconds) {
					_, err := fmt.Fprintln(opt.BenchOutput, stats.Report(w.frontend()).JSON())
					return err
				}
			}
		}
	}
}

// eventQuits acts on an X event, and reports whether it ends the run.
func (w *window) eventQuits(ev xgb.Event) bool {
	switch e := ev.(type) {
	case xproto.ExposeEvent:
		w.exposed = append(w.exposed, image.Rect(int(e.X), int(e.Y), int(e.X)+int(e.Width), int(e.Y)+int(e.Height)))
	case xproto.ConfigureNotifyEvent:
		if e.Window == w.win {
			w.size = image.Pt(int(e.Width), int(e.Height))
		}
	case xproto.KeyPressEvent:
		return w.quitKeys[e.Detail]
	case xproto.ClientMessageEvent:
		return e.Type == w.protocol && e.Format == 32 && xproto.Atom(e.Data.Data32[0]) == w.wmDelete
	case xproto.DestroyNotifyEvent:
		return e.Window == w.win
	case xproto.MappingNotifyEvent:
		if e.Request == xproto.MappingKeyboard {
			if err := w.quitKeysLoad(); err != nil {
				fmt.Fprintln(os.Stderr, "x11: keymap:", err)
			}
		}
	}
	return false
}

// frame draws the panel at seconds, sends what changed and what the server
// asked for again, and waits for the server to have done it.
func (w *window) frame(seconds float64) error {
	w.changed = w.canvas.Draw(w.changed[:0], w.size, seconds)
	w.changed = rowsMerge(append(w.changed, w.exposed...))
	w.exposed = w.exposed[:0]
	bounds := w.canvas.Image.Bounds()
	w.sharedFit(bounds.Size())
	for _, r := range w.changed {
		if r = r.Intersect(bounds); r.Empty() {
			continue
		}
		if w.shared != nil {
			w.sharedSend(r)
		} else {
			w.send(r)
		}
	}
	// A round trip, so a frame is counted once the server has drawn it, the
	// next is not queued behind it, and shared memory is free to write again.
	_, err := xproto.GetInputFocus(w.conn).Reply()
	return err
}

// frontend names the way frames reach the server, for a benchmark's report.
func (w *window) frontend() string {
	if w.shared != nil {
		return "x11-shm"
	}
	return "x11-putimage"
}

// send puts r of the canvas in the window over the connection, in requests
// the server takes.
func (w *window) send(r image.Rectangle) {
	rows := max(1, (w.format.maxRequest-64)/w.format.stride(r.Dx()))
	for y := r.Min.Y; y < r.Max.Y; y += rows {
		part := image.Rect(r.Min.X, y, r.Max.X, min(r.Max.Y, y+rows))
		stride := w.format.stride(part.Dx())
		if n := stride * part.Dy(); cap(w.buf) < n {
			w.buf = make([]byte, n)
		} else {
			w.buf = w.buf[:n]
		}
		w.format.convert(w.buf, stride, w.canvas.Image, part, part.Min)
		xproto.PutImage(w.conn, xproto.ImageFormatZPixmap, xproto.Drawable(w.win), w.gc,
			uint16(part.Dx()), uint16(part.Dy()), int16(part.Min.X), int16(part.Min.Y), //nolint:gosec // window sizes
			0, w.format.depth, w.buf)
	}
}

// sharedFit gives the window a shared image of size, or none where the
// server will not take one.
func (w *window) sharedFit(size image.Point) {
	if w.sharedUnavailable || (w.shared != nil && w.shared.size == size) {
		return
	}
	w.sharedClose()
	s, err := sharedImageOpen(w.conn, size, w.format.stride(size.X))
	if err != nil {
		w.sharedUnavailable = true
		return
	}
	w.shared = s
}

func (w *window) sharedClose() {
	if w.shared != nil {
		if err := w.shared.close(w.conn); err != nil {
			fmt.Fprintln(os.Stderr, "x11: shared memory:", err)
		}
		w.shared = nil
	}
}

// sharedSend puts r of the canvas in the window through shared memory.
func (w *window) sharedSend(r image.Rectangle) {
	s := w.shared
	w.format.convert(s.pix, s.stride, w.canvas.Image, r, image.Point{})
	shm.PutImage(w.conn, xproto.Drawable(w.win), w.gc, uint16(s.size.X), uint16(s.size.Y), //nolint:gosec // window sizes
		uint16(r.Min.X), uint16(r.Min.Y), uint16(r.Dx()), uint16(r.Dy()), int16(r.Min.X), int16(r.Min.Y), //nolint:gosec // as above
		w.format.depth, xproto.ImageFormatZPixmap, 0, s.segment, 0)
}

// rowsMerge joins the rectangles that span the same rows into one, so a row
// of dials that changed goes as one request rather than twenty. The server
// spends more on a request than on the unchanged pixels between them.
func rowsMerge(rects []image.Rectangle) []image.Rectangle {
	out := rects[:0]
	for _, r := range rects {
		joined := false
		for i, o := range out {
			if o.Min.Y == r.Min.Y && o.Max.Y == r.Max.Y {
				out[i], joined = o.Union(r), true
				break
			}
		}
		if !joined {
			out = append(out, r)
		}
	}
	return out
}
