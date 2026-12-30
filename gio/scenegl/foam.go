//go:build gio && ((cgo && unix) || js)

package scenegl

import (
	"image"

	"github.com/0magnet/gio/gpu/glimage"

	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

// foamBend draws what w's bubbles bend into l.foam, size pixels, and reports whether
// there are any.
func (l *Layer) foamBend(f *glimage.Functions, w *sceneframe.Water, size image.Point) bool {
	if len(w.Foam) == 0 || l.bubblesOff {
		return false
	}
	if l.lgl == nil {
		l.lgl = &lineGL{}
	}
	l.lgl.f = f
	if l.bubbles == nil {
		l.bubbles = linedraw.FoamNew(l.lgl)
		if l.bubbles.Init() != nil {
			l.bubblesOff = true
			return false
		}
	}
	l.foam.ensure(f, size)
	f.BindFramebuffer(glFramebuffer, l.foam.fbo)
	f.Viewport(0, 0, size.X, size.Y)
	f.ClearColor(0, 0, 0, 0)
	f.Clear(glColorBufferBit)
	l.bubbles.BendDraw(w.Foam, size, w.FoamBend(), w.FoamCapillary(size.Y))
	return true
}

// surfaceSet tells the display program, in use, what the water of g mirrors and how its
// bubbles bend it. p is g's pipe.
func (l *Layer) surfaceSet(f *glimage.Functions, g *frameGL, p *pipe, foamed bool) {
	d := l.gl.display
	bend, mirror, foam, above := float32(0), float32(0), p.lines, p.lines
	if foamed {
		bend, foam = linedraw.FoamBendMax, l.foam
	}
	if w := g.f.Water; w != nil && g.front != nil {
		mirror, above = w.Mirror, l.front.out[l.front.cur]
		f.Uniform1f(d.u["uMirrorScale"], w.MirrorScale)
		f.Uniform2f(d.u["uAboveAt"], float32(g.f.FrontAt.X), float32(g.f.FrontAt.Y))
	}
	f.Uniform1f(d.u["uFoamBend"], bend)
	f.Uniform1f(d.u["uMirror"], mirror)
	bindTex(f, 4, above, d.u["uAbove"])
	bindTex(f, 5, foam, d.u["uFoam"])
}

// foamShine adds the bubbles' films to the picture just drawn, lit by the model under
// the water and over it.
func (l *Layer) foamShine(f *glimage.Functions, g *frameGL, under target, back [3]float32) {
	l.lgl.f = f
	l.lgl.TextureBind(0, under.tex)
	light := linedraw.FoamLight{Back: back, AboveOK: g.front != nil, AboveAt: g.f.FrontAt}
	if light.AboveOK {
		under = l.front.out[l.front.cur]
	}
	l.lgl.TextureBind(1, under.tex)
	l.bubbles.ShineDraw(g.f.Water.Foam, g.f.Size, light)
}
