//go:build cgo && !js

package giopanel

import (
	"os"
	"time"

	"github.com/0magnet/gio/app"
	"github.com/0magnet/gio/io/event"
	"github.com/0magnet/gio/io/key"
	"github.com/0magnet/gio/op"
	"github.com/0magnet/gio/unit"
)

// Run opens a window on the panel and draws it every frame until the window
// is closed or Q is pressed, then exits the process. It must be called from
// the main goroutine, which Gio's app.Main takes over. Gio's window needs cgo
// on Linux, so a build without it has no Run.
func Run(p *Panel) {
	w := new(app.Window)
	w.Option(app.Title("chaosrack gio panel (preview)"), app.Size(unit.Dp(Width), unit.Dp(Height)))
	go func() {
		windowLoop(w, p)
		os.Exit(0)
	}()
	app.Main()
}

func windowLoop(w *app.Window, p *Panel) {
	var (
		ops     op.Ops
		tag     = new(int)
		started = time.Now()
	)
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			for {
				ev, ok := gtx.Event(key.Filter{Name: "Q"})
				if !ok {
					break
				}
				if ke, ok := ev.(key.Event); ok && ke.State == key.Press {
					return
				}
			}
			event.Op(gtx.Ops, tag)
			p.Draw(gtx.Ops, gtx.Constraints.Max, time.Since(started).Seconds())
			gtx.Execute(op.InvalidateCmd{})
			e.Frame(gtx.Ops)
		}
	}
}
