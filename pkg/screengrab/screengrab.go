//go:build !js

// Package screengrab lists the windows of an X server and has ffmpeg read one of
// them, or the whole screen, as a camera.
package screengrab

import (
	"errors"
	"io"
	"os"
	"strings"
	"sync"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"

	"github.com/0magnet/chaosrack/pkg/ffmpeg"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// Why there is no screen to show.
var (
	ErrWayland = errors.New("SCREEN needs X11: Wayland shows no program the screen")
	ErrNoX     = errors.New("SCREEN needs an X server")
)

// viewsMost is how many windows are listed.
const viewsMost = 100

// View is the whole screen, ID 0, or a window.
type View struct {
	ID   uint32
	Name string
}

var quiet = sync.OnceFunc(func() { xgb.Logger.SetOutput(io.Discard) })

// Missing is why nothing can be shown here, nil for no reason.
func Missing() error {
	switch {
	case os.Getenv("WAYLAND_DISPLAY") != "":
		return ErrWayland
	case os.Getenv("DISPLAY") == "":
		return ErrNoX
	}
	_, err := ffmpeg.Find()
	return err
}

// Views are the whole screen and the windows on it that have a name, by the window
// manager's list where there is one.
func Views() ([]View, error) {
	if err := Missing(); err != nil {
		return nil, err
	}
	quiet()
	conn, err := xgb.NewConn()
	if err != nil {
		return nil, ErrNoX
	}
	defer conn.Close()
	root := xproto.Setup(conn).DefaultScreen(conn).Root
	views := []View{{0, "whole screen"}}
	for _, w := range windows(conn, root) {
		if name := windowName(conn, w); name != "" && len(views) < viewsMost && seen(conn, w) {
			views = append(views, View{uint32(w), name})
		}
	}
	return views, nil
}

// Open reads view id at 30 frames a second, until it is closed or the window goes or
// changes its size.
func Open(id uint32) (videoin.Source, error) {
	if err := Missing(); err != nil {
		return nil, err
	}
	return videoin.OpenScreen(os.Getenv("DISPLAY"), id)
}

// windows are those of the programs, and with no window manager all under root.
func windows(conn *xgb.Conn, root xproto.Window) (list []xproto.Window) {
	if b := property(conn, root, "_NET_CLIENT_LIST"); len(b) > 0 {
		for ; len(b) >= 4; b = b[4:] {
			list = append(list, xproto.Window(xgb.Get32(b)))
		}
		return list
	}
	if tree, err := xproto.QueryTree(conn, root).Reply(); err == nil {
		return tree.Children
	}
	return nil
}

func windowName(conn *xgb.Conn, w xproto.Window) string {
	for _, title := range []string{"_NET_WM_NAME", "WM_NAME"} {
		if name := strings.TrimSpace(strings.ToValidUTF8(string(property(conn, w, title)), "")); name != "" {
			return name
		}
	}
	return ""
}

func seen(conn *xgb.Conn, w xproto.Window) bool {
	a, err := xproto.GetWindowAttributes(conn, w).Reply()
	return err == nil && a.MapState == xproto.MapStateViewable && a.Class == xproto.WindowClassInputOutput
}

// property is the value of w's property name, at most 4 KiB of it.
func property(conn *xgb.Conn, w xproto.Window, name string) []byte {
	atom, err := xproto.InternAtom(conn, true, uint16(len(name)), name).Reply() //nolint:gosec // a short name
	if err != nil || atom.Atom == 0 {
		return nil
	}
	p, err := xproto.GetProperty(conn, false, w, atom.Atom, xproto.GetPropertyTypeAny, 0, 1024).Reply()
	if err != nil {
		return nil
	}
	return p.Value
}
