//go:build unix || js

// Package scenelayer shows the model on the GPU over the rack's pane: it
// draws a pkg/sceneframe Frame for the pane at its full size each time the
// rack asks for the model and hands it to the window as an image over the
// tab (glterm.TabSurface.ImageSet), which the window draws on the GPU.
// Where the window cannot draw it, the rack gets the CPU picture instead.
package scenelayer

import (
	"context"
	"image"
	"slices"
	"sync"
	"time"

	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/eventloop"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

// Layer draws frames on the GPU: a kind of image a window draws (gioterm's
// glimage.Drawer) that takes each new frame.
type Layer interface {
	FrameSet(f *sceneframe.Frame)
	// Unavailable reports whether the window cannot draw the layer: it has
	// no OpenGL ES 3 or WebGL 2, or the layer's programs did not build.
	Unavailable() bool
	// Front is an image of what the last frame has in front of the panel (its
	// Front), of the kind the window draws, to be painted after the layer.
	Front() any
}

// Fronted is a chrome that paints an image over its windows (gio/giochrome).
type Fronted interface {
	// FrontSet has img painted over the panel, at being where it reaches in the
	// surface's pixels. A nil img takes it away.
	FrontSet(img any, at image.Rectangle)
}

// Source is the model, drawn for the GPU or on the CPU (rackhost.Rack).
type Source interface {
	SceneFrameAmong(w, h int, around image.Rectangle) (*sceneframe.Frame, error)
	Scene(w, h int, shape float64) (*rackpic.Image, error)
}

// paneGone is how long the rack goes without asking for the model before
// its pane is taken as closed.
const paneGone = 300 * time.Millisecond

// Scene is the model's frames for a layer on a tab.
type Scene struct {
	ts    *glterm.TabSurface
	layer Layer
	src   Source

	mu     sync.Mutex
	pane   image.Rectangle // the rack's pane, as rackcanvas reports it
	paneAt time.Time       // when the rack last asked for the model
	shown  bool
	last   *sceneframe.Frame // the frame shown, and where
	at     [2]image.Rectangle
	covers []image.Rectangle // what the rack has over the model
}

// New is the model src draws, for layer to draw over ts.
func New(ts *glterm.TabSurface, layer Layer, src Source) *Scene {
	return &Scene{ts: ts, layer: layer, src: src}
}

// ScenePaneSet is for rackcanvas.Options.ScenePaneSet: the rack's pane.
func (s *Scene) ScenePaneSet(pane image.Rectangle) {
	s.mu.Lock()
	s.pane = pane
	s.mu.Unlock()
}

// SceneCoversSet is for rackcanvas.Options.SceneCoversSet.
func (s *Scene) SceneCoversSet(covers []image.Rectangle) {
	s.mu.Lock()
	s.covers, s.last = slices.Clone(covers), nil // so that the next frame is shown anew
	s.mu.Unlock()
}

// CanvasScene is for rackcanvas.Options.Scene in the CPU picture's place:
// the rack asks for the model at half its pane's pixels, and this draws it
// at the pane's full size on the GPU and gives the rack no picture, so the
// pane stays black under the image. A model that fails gives the rack its
// error to show on the black pane, as the page shows it. Where the window
// cannot draw the layer, the rack gets the CPU picture, w by h.
func (s *Scene) CanvasScene(w, h int) (*rackpic.Image, error) {
	if s.layer.Unavailable() {
		s.hide()
		return s.src.Scene(w, h, 1)
	}
	size, _ := s.ts.Size()
	s.mu.Lock()
	pane := s.pane
	s.paneAt = time.Now()
	s.mu.Unlock()
	pane = pane.Intersect(image.Rectangle{Max: size})
	_, panel, _ := chromeAreas(s.ts, size)
	if pane.Dx() < 8 || pane.Dy() < 8 {
		s.hide()
		return nil, nil
	}
	around := pane
	fronted, _ := chromeOf(s.ts).(Fronted)
	if fronted != nil && !panel.Empty() {
		around = pane.Union(panel)
	}
	f, err := s.src.SceneFrameAmong(pane.Dx(), pane.Dy(), around.Sub(pane.Min))
	if err != nil || f == nil {
		s.hide()
		return nil, err
	}
	s.mu.Lock()
	covers := slices.Clone(s.covers)
	still := s.shown && s.last != nil && s.at == [2]image.Rectangle{pane, panel} && f.Still(s.last)
	s.last, s.at = f, [2]image.Rectangle{pane, panel}
	s.mu.Unlock()
	if still {
		return nil, nil // the window has this picture
	}
	s.layer.FrameSet(f)
	if fronted != nil {
		if f.Front != nil {
			fronted.FrontSet(s.layer.Front(), around)
		} else {
			fronted.FrontSet(nil, image.Rectangle{})
		}
	}
	img := glterm.TabSurfaceImage{At: pane, Image: s.layer}
	if !panel.Empty() {
		covers = append(covers, panel)
	}
	img.Covers = covers
	s.mu.Lock()
	s.shown = true
	s.ts.ImageSet(img)
	s.mu.Unlock()
	return nil, nil
}

// hide takes the image off the tab.
func (s *Scene) hide() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.shown {
		if fronted, ok := chromeOf(s.ts).(Fronted); ok {
			fronted.FrontSet(nil, image.Rectangle{})
		}
		s.ts.ImageSet(glterm.TabSurfaceImage{})
		s.shown = false
	}
}

// Run takes the image off the tab once the rack stops asking for the
// model, until ctx ends or the surface closes.
func (s *Scene) Run(ctx context.Context) {
	t := time.NewTicker(paneGone / 3)
	defer t.Stop()
	defer s.hide()
	for {
		eventloop.Yield()
		select {
		case <-ctx.Done():
			return
		case <-s.ts.Done():
			return
		case <-t.C:
		}
		s.mu.Lock()
		gone := time.Since(s.paneAt) > paneGone
		s.mu.Unlock()
		if gone {
			s.hide()
		}
	}
}

// RunBeside runs the scene while run draws the rack (with its Scene set to
// CanvasScene and its ScenePaneSet to ScenePaneSet), and stops it once run
// returns.
func (s *Scene) RunBeside(ctx context.Context, run func() error) error {
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.Run(ctx)
	}()
	err := run()
	cancel()
	<-done
	return err
}
