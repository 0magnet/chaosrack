//go:build !sceneplayer && !canvasonly

package racktui

import (
	"context"
	"io"
	"sync"
	"time"

	"github.com/0magnet/websh/shell"
	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/tty"
	"mvdan.cc/sh/v3/interp"
)

// WithShellScreen names, for a command typed into a websh embedded in this
// process (a window's tab), a screen on that shell's own stdio, and reports
// false and changes nothing for any other. Such a shell's terminal is not the
// process's /dev/tty, which tcell.NewScreen would open.
func WithShellScreen(ctx context.Context) (context.Context, bool) {
	sh := shell.FromContext(ctx)
	if sh == nil || sh.Size == nil {
		return ctx, false
	}
	hc := interp.HandlerCtx(ctx)
	return WithScreen(ctx, func() (tcell.Screen, error) {
		t := &shellTty{in: hc.Stdin, out: hc.Stdout, sh: sh}
		return tcell.NewTerminfoScreenFromTty(t, tcell.OptTerm("xterm-256color"), tcell.OptColors(1<<24))
	}), true
}

// shellTty is tcell's terminal on a shell's stdio. Raw mode is the shell's,
// taken at Start and given back at Stop, and the size is the shell's.
type shellTty struct {
	in   io.Reader
	out  io.Writer
	sh   *shell.Shell
	mu   sync.Mutex // guards stop
	stop chan struct{}
}

func (t *shellTty) Start() error {
	if t.sh.RawMode != nil {
		t.sh.RawMode(true)
	}
	return nil
}

func (t *shellTty) Stop() error {
	if t.sh.RawMode != nil {
		t.sh.RawMode(false)
	}
	return nil
}

func (t *shellTty) Drain() error { return nil }

func (t *shellTty) Close() error {
	t.resizeStop()
	return nil
}

// resizeStop ends the watch NotifyResize started, if one runs.
func (t *shellTty) resizeStop() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.stop != nil {
		close(t.stop)
		t.stop = nil
	}
}

// NotifyResize tells tcell when the shell's size changes, which a terminal
// that is not the process's own sends no signal for.
func (t *shellTty) NotifyResize(ch chan<- bool) {
	t.resizeStop()
	if ch == nil {
		return
	}
	stop := make(chan struct{})
	t.mu.Lock()
	t.stop = stop
	t.mu.Unlock()
	go func() {
		w, h := t.sh.Size()
		tick := time.NewTicker(250 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tick.C:
			}
			if nw, nh := t.sh.Size(); nw != w || nh != h {
				w, h = nw, nh
				select {
				case ch <- true:
				default:
				}
			}
		}
	}()
}

func (t *shellTty) Read(p []byte) (int, error)  { return t.in.Read(p) }
func (t *shellTty) Write(p []byte) (int, error) { return t.out.Write(p) }

// WindowSize is the shell's size in cells.
func (t *shellTty) WindowSize() (tty.WindowSize, error) {
	w, h := t.sh.Size()
	return tty.WindowSize{Width: w, Height: h}, nil
}
