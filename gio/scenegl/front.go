//go:build gio && ((cgo && unix) || js)

package scenegl

import (
	"image"

	"github.com/0magnet/gio/gpu/glimage"

	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

// frontDraw draws g's Front, what the Fore knob brings in front of the panel, and
// lays it over the picture just drawn where the frame says.
func (l *Layer) frontDraw(f *glimage.Functions, g *frameGL, skin target) {
	if g.front == nil {
		l.front.histOK, l.front.outOK = false, false
		return
	}
	l.passesDraw(f, g.front, &l.front, skin, false)
	if g.f.FrontOver {
		f.BindFramebuffer(glFramebuffer, l.out[l.cur].fbo)
		f.Viewport(0, 0, g.f.Size.X, g.f.Size.Y)
		l.gl.frontShow(f, l.front.out[l.front.cur], g.front.f, image.Point{}.Sub(g.f.FrontAt), false)
	}
}

// frontShow draws src, the picture of frame fr, over the bound framebuffer but where
// it is fr's background, its top left at at.
func (p *programs) frontShow(f *glimage.Functions, src target, fr *sceneframe.Frame, at image.Point, linear bool) {
	f.UseProgram(p.front.prog)
	bindTex(f, 0, src, p.front.u["uPic"])
	f.Uniform3f(p.front.u["uBack"], float32(fr.Background[0])/255, float32(fr.Background[1])/255, float32(fr.Background[2])/255)
	f.Uniform3f(p.front.u["uOrigin"], float32(at.X), float32(at.Y), 0)
	f.Uniform1i(p.front.u["uLinear"], boolInt(linear))
	p.fullscreen(f)
}

// Front is what of the layer's picture is in front of the panel, transparent
// elsewhere, for a window to paint over the panel once it has painted the layer.
type Front struct{ l *Layer }

// Front is the layer's Front.
func (l *Layer) Front() any { return Front{l} }

// DrawGL implements glimage.Drawer.
func (w Front) DrawGL(f *glimage.Functions, fbo glimage.Framebuffer, size image.Point) {
	f.BindFramebuffer(glFramebuffer, fbo)
	f.Viewport(0, 0, size.X, size.Y)
	f.ClearColor(0, 0, 0, 0)
	f.Clear(glColorBufferBit)
	l := w.l
	if l.gl == nil || l.shown == nil || l.shown.front == nil {
		return
	}
	f.Disable(glBlend)
	l.gl.frontShow(f, l.front.out[l.front.cur], l.shown.front.f, image.Point{}, true)
}
