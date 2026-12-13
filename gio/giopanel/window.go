//go:build gio && cgo && !js

package giopanel

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/0magnet/gio/app"
	"github.com/0magnet/gio/io/event"
	"github.com/0magnet/gio/io/key"
	"github.com/0magnet/gio/op"
	"github.com/0magnet/gio/unit"

	"github.com/0magnet/chaosrack/pkg/framestats"
	"github.com/0magnet/chaosrack/pkg/panelatlas"
)

// Options are what Run needs besides the panel.
type Options struct {
	// BenchSeconds, when above 0, closes the window after that many seconds
	// past framestats.Warmup and writes the frame statistics to BenchOutput
	// as one JSON line.
	BenchSeconds float64
	BenchOutput  io.Writer
}

// Run opens a window on the panel and draws it every frame until the window
// is closed, Q is pressed or a benchmark ends, then exits the process. It
// must be called from the main goroutine, which Gio's app.Main takes over.
// Gio's window needs cgo on Linux, so a build without it has no Run.
func Run(p *Panel, opt Options) {
	w := new(app.Window)
	w.Option(app.Title("chaosrack gio panel (preview)"), app.Size(unit.Dp(panelatlas.Width), unit.Dp(panelatlas.Height)))
	go func() {
		if err := windowLoop(w, p, opt); err != nil {
			fmt.Fprintln(os.Stderr, "chaosrack-gio:", err)
			os.Exit(1)
		}
		os.Exit(0)
	}()
	app.Main()
}

func windowLoop(w *app.Window, p *Panel, opt Options) error {
	var (
		ops     op.Ops
		tag     = new(int)
		started = time.Now()
		stats   framestats.Recorder
	)
	for {
		switch e := w.Event().(type) {
		case *app.ClosingEvent:
			// The title bar's close button: the fork asks first.
			return nil
		case app.DestroyEvent:
			return nil
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			for {
				ev, ok := gtx.Event(key.Filter{Name: "Q"})
				if !ok {
					break
				}
				if ke, ok := ev.(key.Event); ok && ke.State == key.Press {
					return nil
				}
			}
			if opt.BenchSeconds > 0 {
				stats.Frame(e.Now)
				if stats.Done(e.Now, opt.BenchSeconds) {
					_, err := fmt.Fprintln(opt.BenchOutput, stats.Report("gio").JSON())
					return err
				}
			}
			event.Op(gtx.Ops, tag)
			p.Draw(gtx.Ops, gtx.Constraints.Max, time.Since(started).Seconds())
			gtx.Execute(op.InvalidateCmd{})
			e.Frame(gtx.Ops)
		}
	}
}
