//go:build cgo && !js

// Package giosurface draws the rack's control surface with Gio and hands
// what a hand does to it back to the rack: chaosrack-gio's window.
//
// What goes where is controlsurface's business, and the parts come from one
// panelatlas atlas, each cut out by a whole-pixel clip: Gio stencils every
// path and frees a texture in the frame it goes unused, so a panel drawn
// from paths or from an image per part ran at 1 to 13 fps on an HD 4000.
package giosurface

import (
	"image"
	"image/color"
	"io"
	"sync"
	"time"

	"github.com/0magnet/gio/app"
	"github.com/0magnet/gio/font/gofont"
	"github.com/0magnet/gio/text"

	"github.com/0magnet/chaosrack/gio/controlsurface"
	"github.com/0magnet/chaosrack/pkg/panelatlas"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// Options are what Run needs besides the rack.
type Options struct {
	// Scene draws the model as w x h square pixels, for the pane over the
	// rack; nil leaves the pane out.
	Scene func(w, h int) (*rackpic.Image, error)
	// RefreshEvery is how often the rack's values are read again.
	RefreshEvery time.Duration
	// BenchSeconds, when above 0, draws every frame and closes the window
	// that many seconds after framestats.Warmup, writing the frame
	// statistics to BenchOutput as one JSON line.
	BenchSeconds float64
	BenchOutput  io.Writer
	// Title is the window's.
	Title string
}

// Colors of the rack's frame, from the page's (pkg/attractor/panel.css).
var (
	colorPlate      = color.NRGBA{R: 24, G: 27, B: 34, A: 255}
	colorPlateEdge  = color.NRGBA{R: 44, G: 48, B: 56, A: 255}
	colorTitle      = color.NRGBA{R: 210, G: 214, B: 220, A: 255}
	colorSilkscreen = color.NRGBA{R: 140, G: 144, B: 152, A: 255}
	colorHover      = color.NRGBA{R: 255, G: 255, B: 255, A: 40}
	colorActive     = color.NRGBA{R: 255, G: 59, B: 48, A: 200}
	colorScrollbar  = color.NRGBA{R: 255, G: 255, B: 255, A: 60}
	colorStatus     = color.NRGBA{R: 10, G: 12, B: 14, A: 255}
)

// surfaceLocked is the surface and the lock the window and the refresher
// share it under.
type surfaceLocked struct {
	mu   sync.Mutex
	surf *controlsurface.Surface
	err  string // the last refresh's error, for the status line
}

// sceneFrame is the latest picture of the model, and the size it was
// asked for.
type sceneFrame struct {
	mu    sync.Mutex
	img   *image.RGBA
	fresh bool
	want  image.Point
	err   string
}

// imageOfScene is a rackpic.Image as RGBA.
func imageOfScene(m *rackpic.Image, dst *image.RGBA) *image.RGBA {
	if dst == nil || dst.Rect.Dx() != m.W || dst.Rect.Dy() != m.H {
		dst = image.NewRGBA(image.Rect(0, 0, m.W, m.H))
	}
	n := min(m.W*m.H, len(m.Px)/3)
	for i := range n {
		dst.Pix[4*i] = m.Px[3*i]
		dst.Pix[4*i+1] = m.Px[3*i+1]
		dst.Pix[4*i+2] = m.Px[3*i+2]
		dst.Pix[4*i+3] = 255
	}
	return dst
}

// sceneRun draws the model whenever the window asks for a size, at most
// about 30 times a second, until done.
func sceneRun(draw func(w, h int) (*rackpic.Image, error), f *sceneFrame, w *app.Window, done <-chan struct{}) {
	const every = time.Second / 30
	var buf *image.RGBA
	for {
		select {
		case <-done:
			return
		default:
		}
		start := time.Now()
		f.mu.Lock()
		want := f.want
		f.mu.Unlock()
		if want.X < 8 || want.Y < 8 {
			time.Sleep(every)
			continue
		}
		m, err := draw(want.X, want.Y)
		f.mu.Lock()
		if err != nil {
			f.err = err.Error()
		} else if m != nil {
			// The window still holds the last frame: draw into a new one.
			buf = imageOfScene(m, nil)
			f.img, f.fresh, f.err = buf, true, ""
		}
		f.mu.Unlock()
		w.Invalidate()
		if d := every - time.Since(start); d > 0 {
			time.Sleep(d)
		}
	}
}

// refreshRun reads the rack's values again every so often until done.
func refreshRun(s *surfaceLocked, every time.Duration, w *app.Window, done <-chan struct{}) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-done:
			return
		case <-t.C:
		}
		s.mu.Lock()
		changed, err := s.surf.Refresh()
		if err != nil {
			s.err = err.Error()
		}
		s.mu.Unlock()
		if changed || err != nil {
			w.Invalidate()
		}
	}
}

// legendsOf is every legend the surface can show, for the atlas's glyphs.
func legendsOf(surf *controlsurface.Surface) []panelatlas.Control {
	out := make([]panelatlas.Control, 0, len(surf.Controls))
	for i := range surf.Controls {
		out = append(out, panelatlas.Control{Legend: controlsurface.Legend(&surf.Controls[i])})
	}
	return out
}

func shaperNew() *text.Shaper {
	return text.NewShaper(text.NoSystemFonts(), text.WithCollection(gofont.Collection()))
}
