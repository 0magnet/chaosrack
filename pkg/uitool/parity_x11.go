//go:build linux && !js

package uitool

import (
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"os/exec"
	"strconv"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
	"github.com/jezek/xgb/xtest"
)

// xDisplay is an Xvfb of the parity run's own, with the native window on it:
// its pictures read from the root window and its keys sent through XTest.
type xDisplay struct {
	name string
	conn *xgb.Conn
	root xproto.Window
	keys *xproto.GetKeyboardMappingReply
	min  xproto.Keycode
}

// xvfbStart starts Xvfb at w x h on the first free display from :90.
func xvfbStart(w, h int) (*xDisplay, error) {
	n := 90
	for ; n < 200; n++ {
		if _, err := os.Stat("/tmp/.X11-unix/X" + strconv.Itoa(n)); err != nil {
			if _, err := os.Stat("/tmp/.X" + strconv.Itoa(n) + "-lock"); err != nil {
				break
			}
		}
	}
	name := ":" + strconv.Itoa(n)
	cmd := exec.Command("Xvfb", name, "-screen", "0", fmt.Sprintf("%dx%dx24", w, h), "-nolisten", "tcp") //nolint:gosec // the harness's own display
	if err := childStart(cmd); err != nil {
		return nil, fmt.Errorf("Xvfb: %w", err)
	}
	xgb.Logger.SetOutput(io.Discard) // it complains of the Xvfb's missing authority
	var conn *xgb.Conn
	var err error
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(100 * time.Millisecond) {
		if conn, err = xgb.NewConnDisplay(name); err == nil {
			break
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("Xvfb %s never took a connection: %w", name, err)
		}
	}
	if err := xtest.Init(conn); err != nil {
		return nil, fmt.Errorf("XTest: %w", err)
	}
	setup := xproto.Setup(conn)
	d := &xDisplay{name: name, conn: conn, root: setup.DefaultScreen(conn).Root, min: setup.MinKeycode}
	d.keys, err = xproto.GetKeyboardMapping(conn, d.min, byte(setup.MaxKeycode-d.min+1)).Reply()
	if err != nil {
		return nil, err
	}
	atExit = append(atExit, conn.Close)
	return d, nil
}

// windowsFit moves every window shown on the root to 0, 0 at w x h. Xvfb has
// no window manager to do it, and Gio opens at a size of its own.
func (d *xDisplay) windowsFit(w, h int) int {
	tree, err := xproto.QueryTree(d.conn, d.root).Reply()
	if err != nil {
		return 0
	}
	n := 0
	for _, win := range tree.Children {
		a, err := xproto.GetWindowAttributes(d.conn, win).Reply()
		if err != nil || a.MapState != xproto.MapStateViewable {
			continue
		}
		xproto.ConfigureWindow(d.conn, win, xproto.ConfigWindowX|xproto.ConfigWindowY|xproto.ConfigWindowWidth|xproto.ConfigWindowHeight,
			[]uint32{0, 0, uint32(w), uint32(h)}) //nolint:gosec // a screen's size
		n++
	}
	d.conn.Sync()
	return n
}

// shot is the root window's picture, the whole parity screen.
func (d *xDisplay) shot() (*image.RGBA, error) {
	w, h := parityW, parityH
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	// In strips: one reply for the whole screen is 8 MB.
	const strip = 120
	for y := 0; y < h; y += strip {
		sh := min(strip, h-y)
		r, err := xproto.GetImage(d.conn, xproto.ImageFormatZPixmap, xproto.Drawable(d.root), 0, int16(y), uint16(w), uint16(sh), 0xffffffff).Reply() //nolint:gosec // a screen's size
		if err != nil {
			return nil, err
		}
		if len(r.Data) < w*sh*4 {
			return nil, errors.New("X GetImage: a short reply")
		}
		for i := range w * sh {
			o := (y*w + i) * 4
			m.Pix[o], m.Pix[o+1], m.Pix[o+2], m.Pix[o+3] = r.Data[i*4+2], r.Data[i*4+1], r.Data[i*4], 255
		}
	}
	return m, nil
}

func (d *xDisplay) keycode(sym xproto.Keysym) byte {
	per := int(d.keys.KeysymsPerKeycode)
	for i := 0; i*per < len(d.keys.Keysyms); i++ {
		for j := range per {
			if d.keys.Keysyms[i*per+j] == sym {
				return byte(int(d.min) + i) //nolint:gosec // a keycode, under 256
			}
		}
	}
	return 0
}

// pointerMove puts the pointer at x, y.
func (d *xDisplay) pointerMove(x, y int) {
	xtest.FakeInput(d.conn, xproto.MotionNotify, 0, xproto.TimeCurrentTime, d.root, int16(x), int16(y), 0) //nolint:gosec // a screen's size
	d.conn.Sync()
}

// keyTap presses and releases the key with keysym sym.
func (d *xDisplay) keyTap(sym xproto.Keysym) {
	k := d.keycode(sym)
	xtest.FakeInput(d.conn, xproto.KeyPress, k, xproto.TimeCurrentTime, d.root, 0, 0, 0)
	xtest.FakeInput(d.conn, xproto.KeyRelease, k, xproto.TimeCurrentTime, d.root, 0, 0, 0)
	d.conn.Sync()
}

// Keysyms the run sends (X11 keysymdef.h).
const (
	keysymPageDown xproto.Keysym = 0xff56
	keysymHome     xproto.Keysym = 0xff50
)

// pointerButton presses or lets go the pointer's first button where it is.
func (d *xDisplay) pointerButton(down bool) {
	kind := byte(xproto.ButtonRelease)
	if down {
		kind = xproto.ButtonPress
	}
	xtest.FakeInput(d.conn, kind, 1, xproto.TimeCurrentTime, d.root, 0, 0, 0)
	d.conn.Sync()
}
