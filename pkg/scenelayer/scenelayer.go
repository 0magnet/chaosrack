//go:build unix || js

// Package scenelayer shows the model on the GPU over the rack's pane: it
// draws a pkg/sceneframe Frame for the pane at its full size about thirty
// times a second and hands it to the window as an image over the tab
// (glterm.TabSurface.ImageSet), which the window draws on the GPU.
package scenelayer

import (
	"context"
	"image"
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
}

// frameGap is the least time between two frames of the model.
const frameGap = time.Second / 30

// paneGone is how long the rack goes without asking for the model before
// its pane is taken as closed.
const paneGone = 300 * time.Millisecond

// Scene is the model's frames for a layer on a tab.
type Scene struct {
	ts    *glterm.TabSurface
	layer Layer
	draw  func(w, h int) *sceneframe.Frame

	mu     sync.Mutex
	pane   image.Rectangle
	panel  image.Rectangle // the panel's window over the pane, if any
	paneAt time.Time
}

// New is the model drawn by draw, for layer to draw over ts.
func New(ts *glterm.TabSurface, layer Layer, draw func(w, h int) *sceneframe.Frame) *Scene {
	return &Scene{ts: ts, layer: layer, draw: draw}
}

// CanvasScene is for rackcanvas.Options.Scene in the CPU picture's place:
// the rack asks it for the model at half its pane's pixels, from which it
// learns the pane is open, and gets no picture, so the pane stays black
// under the image. With windows over the rack (ChromeOpener) the pane and
// the panel's window are theirs. Without, the pane is the surface's full
// width at the top, as rackcanvas lays it out, and its height the one
// rackcanvas would halve to h.
func (s *Scene) CanvasScene(w, h int) (*rackpic.Image, error) {
	size, _ := s.ts.Size()
	pane, panel, ok := chromeAreas(s.ts, size)
	if !ok {
		ph := 2 * h
		if guess := size.Y * 35 / 100; guess/2 == h {
			ph = guess
		}
		pane = image.Rect(0, 0, size.X, min(ph, size.Y))
	}
	s.mu.Lock()
	s.pane, s.panel, s.paneAt = pane, panel, time.Now()
	s.mu.Unlock()
	return nil, nil
}

// Run draws the model until ctx ends or the surface closes.
func (s *Scene) Run(ctx context.Context) {
	t := time.NewTicker(frameGap)
	defer t.Stop()
	defer s.ts.ImageSet(glterm.TabSurfaceImage{})
	shown := false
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
		pane, panel, at := s.pane, s.panel, s.paneAt
		s.mu.Unlock()
		if pane.Dx() < 8 || pane.Dy() < 8 || time.Since(at) > paneGone {
			if shown {
				s.ts.ImageSet(glterm.TabSurfaceImage{})
				shown = false
			}
			continue
		}
		f := s.draw(pane.Dx(), pane.Dy())
		if f == nil {
			continue
		}
		s.layer.FrameSet(f)
		img := glterm.TabSurfaceImage{At: pane, Image: s.layer}
		if !panel.Empty() {
			img.Covers = []image.Rectangle{panel}
		}
		s.ts.ImageSet(img)
		shown = true
	}
}

// RunBeside runs the scene while run draws the rack (with its Scene set to
// CanvasScene), and stops it once run returns.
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
