//go:build linux && !js

package uitool

import (
	"bufio"
	"errors"
	"fmt"
	"image"
	"math"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/jezek/xgb/xproto"
	"github.com/jezek/xgb/xtest"
)

// handNative is the Gio window on an Xvfb of the harness's own.
type handNative struct {
	handProbed
	x *xDisplay
}

var handKeysyms = map[string]xproto.Keysym{"left": 0xff51, "up": 0xff52, "right": 0xff53, "down": 0xff54}

func handNativeOpen(bin string) (handRig, error) {
	x, err := xvfbStart(handW, handH)
	if err != nil {
		return nil, err
	}
	home, err := os.MkdirTemp("", "hands-")
	if err != nil {
		return nil, err
	}
	atExit = append(atExit, func() { _ = os.RemoveAll(home) }) //nolint:errcheck // a temp dir
	socket := filepath.Join(home, "probe")
	cmd := exec.Command(bin, "gio", "start", "--set", "auto-rotate=0") //nolint:gosec // the binary under test
	cmd.Env = append(os.Environ(), "DISPLAY="+x.name, "WAYLAND_DISPLAY=", "HOME="+home,
		"XDG_CONFIG_HOME="+filepath.Join(home, ".config"), "XDG_CACHE_HOME="+filepath.Join(home, ".cache"),
		"XDG_DATA_HOME="+filepath.Join(home, ".local"), "LIBGL_ALWAYS_SOFTWARE=1", "CHAOSRACK_PROBE="+socket)
	if err := childStart(cmd); err != nil {
		return nil, err
	}
	var conn net.Conn
	for deadline := time.Now().Add(2 * time.Minute); ; time.Sleep(time.Second) {
		x.windowsFit(handW, handH)
		if conn, err = net.Dial("unix", socket); err == nil {
			break
		}
		if time.Now().After(deadline) {
			return nil, err
		}
	}
	answers := bufio.NewReaderSize(conn, 1<<20)
	g := &handNative{x: x}
	g.ask = func(line string) (string, error) {
		if err := conn.SetDeadline(time.Now().Add(time.Minute)); err != nil {
			return "", err
		}
		if _, err := fmt.Fprintln(conn, line); err != nil {
			return "", err
		}
		s, err := answers.ReadString('\n')
		return strings.TrimSuffix(s, "\n"), err
	}
	if err := g.handUp(); err != nil {
		return nil, err
	}
	if x.windowsFit(handW, handH) == 0 {
		return nil, errors.New("the rack answers, and has no window")
	}
	time.Sleep(2 * time.Second)
	return g, nil
}

func (g *handNative) whole() bool { return true }

// settle is handProbed's, and leaves a picture of a window that took nothing.
func (g *handNative) settle() (bool, error) {
	list, err := g.handProbed.settle()
	if err != nil && *handsOut != "" {
		if img, shot := g.x.shot(); shot == nil {
			savePNG(*handsOut+".png", img)
		}
	}
	return list, err
}

func (g *handNative) fake(kind, what byte) {
	xtest.FakeInput(g.x.conn, kind, what, xproto.TimeCurrentTime, g.x.root, 0, 0, 0)
	g.x.conn.Sync()
}

func (g *handNative) do(s handStep, x, y float64) {
	g.note(s)
	var mods []byte
	if s.mods&handShift != 0 {
		mods = append(mods, g.x.keycode(0xffe1))
	}
	if s.mods&handCtrl != 0 {
		mods = append(mods, g.x.keycode(0xffe3))
	}
	for _, k := range mods {
		g.fake(xproto.KeyPress, k)
	}
	g.x.pointerMove(int(math.Round(x)), int(math.Round(y)))
	button := byte(1)
	if s.mods&handRight != 0 {
		button = 3
	}
	switch s.kind {
	case "down":
		g.fake(xproto.ButtonPress, button)
	case "up":
		g.fake(xproto.ButtonRelease, button)
	case "wheel":
		n, button := s.n, byte(4)
		if n < 0 {
			n, button = -n, 5
		}
		for range n {
			g.fake(xproto.ButtonPress, button)
			g.fake(xproto.ButtonRelease, button)
			time.Sleep(60 * time.Millisecond)
		}
	case "key":
		g.x.keyTap(handKeysyms[s.key])
	}
	for _, k := range mods {
		g.fake(xproto.KeyRelease, k)
	}
}

func (g *handNative) screen() (image.Image, error) { return g.x.shot() }
