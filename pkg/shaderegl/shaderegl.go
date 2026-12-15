//go:build linux && !android && cgo && gio

// Package shaderegl draws shaders (pkg/shader) on the GPU with no window,
// through an EGL context with no surface, for chaosrack render. It is in
// the Gio build on Linux, which already loads EGL; elsewhere PainterNew
// says why there is none.
package shaderegl

import (
	"errors"
	"image"
	"runtime"
	"sync"

	"github.com/0magnet/chaosrack/pkg/sceneframe"
	"github.com/0magnet/chaosrack/pkg/shaderdraw"
)

// Painter is a GL context of its own on one locked thread, as GL wants.
// Each rack draws on a Canvas of it.
type Painter struct {
	jobs chan func()
	gl   *glES
	once sync.Once
}

// Canvas draws one rack's shader, keeping its buffers from frame to frame.
type Canvas struct {
	p    *Painter
	draw *shaderdraw.Drawer
}

// PainterNew starts a headless GL ES 3 context, or says why it cannot.
func PainterNew() (*Painter, error) {
	p := &Painter{jobs: make(chan func()), gl: &glES{}}
	started := make(chan error)
	go func() {
		runtime.LockOSThread()
		if err := eglStart(); err != nil {
			started <- err
			return
		}
		started <- nil
		for job := range p.jobs {
			job()
		}
		eglStop()
	}()
	if err := <-started; err != nil {
		return nil, err
	}
	return p, nil
}

func (p *Painter) run(job func()) {
	done := make(chan struct{})
	p.jobs <- func() {
		defer close(done)
		job()
	}
	<-done
}

// Canvas is a new canvas on p.
func (p *Painter) Canvas() *Canvas {
	return &Canvas{p: p, draw: shaderdraw.New(p.gl)}
}

// Paint draws s, w by h, as RGBA with row 0 at the top.
func (c *Canvas) Paint(s *sceneframe.Shader, w, h int) (img *image.RGBA, err error) {
	if s == nil || s.Program == nil || w <= 0 || h <= 0 {
		return nil, errors.New("no shader to draw")
	}
	c.p.run(func() { img, err = c.paint(s, w, h) })
	return img, err
}

func (c *Canvas) paint(s *sceneframe.Shader, w, h int) (*image.RGBA, error) {
	gl := c.p.gl
	if c.draw.Program() != s.Program {
		if err := c.draw.ProgramSet(s.Program); err != nil {
			return nil, err
		}
	}
	tex, fb, err := gl.outNew(w, h)
	if err != nil {
		return nil, err
	}
	defer gl.outDelete(tex, fb)
	gl.out = fb
	c.draw.CameraSet(s.Camera)
	if err := c.draw.Draw(&s.Frame, nil, w, h, s.Fade); err != nil {
		return nil, err
	}
	px := make([]byte, 4*w*h)
	gl.read(fb, px, w, h)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h { // GL's row 0 is the bottom
		copy(img.Pix[y*img.Stride:y*img.Stride+4*w], px[(h-1-y)*4*w:(h-y)*4*w])
	}
	return img, nil
}

// Close lets go of the canvas's programs and buffers.
func (c *Canvas) Close() { c.p.run(c.draw.Close) }

// Close stops the context.
func (p *Painter) Close() { p.once.Do(func() { close(p.jobs) }) }
