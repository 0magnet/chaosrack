//go:build gio && ((cgo && unix) || js)

package scenegl

import (
	"image"

	"github.com/0magnet/gio/gpu/glimage"

	"github.com/0magnet/chaosrack/pkg/framegl"
)

// The rest of framegl's GL on Gio's Functions, for the pass that draws a crossfade.

func (g *lineGL) Uniform2f(l any, a, b float32) { g.f.Uniform2f(l.(glimage.Uniform), a, b) }

func (g *lineGL) Viewport(x, y, w, h int) { g.f.Viewport(x, y, w, h) }

func (g *lineGL) Clear(r, gr, b, a float32) {
	g.f.ClearColor(r, gr, b, a)
	g.f.Clear(glColorBufferBit)
}

func (g *lineGL) textureAllocFiltered(t any, w, h, filter int) {
	f := g.f
	f.ActiveTexture(glTexture0)
	f.BindTexture(glTexture2D, t.(glimage.Texture))
	f.TexImage2D(glTexture2D, 0, glRGBA8, w, h, glRGBA, glUnsignedByte)
	f.TexParameteri(glTexture2D, glTextureMinFilter, filter)
	f.TexParameteri(glTexture2D, glTextureMagFilter, filter)
	f.TexParameteri(glTexture2D, glTextureWrapS, glClampToEdge)
	f.TexParameteri(glTexture2D, glTextureWrapT, glClampToEdge)
}

func (g *lineGL) TextureAlloc(t any, w, h int) { g.textureAllocFiltered(t, w, h, glNearest) }

func (g *lineGL) TextureSubUpload(t any, x, y, w, h int, rgba []byte) {
	f := g.f
	f.ActiveTexture(glTexture0)
	f.BindTexture(glTexture2D, t.(glimage.Texture))
	f.PixelStorei(glUnpackRowLength, 0)
	f.TexSubImage2D(glTexture2D, 0, x, y, w, h, glRGBA, glUnsignedByte, rgba)
}

func (g *lineGL) TextureLinear(t any) {
	f := g.f
	f.ActiveTexture(glTexture0)
	f.BindTexture(glTexture2D, t.(glimage.Texture))
	f.TexParameteri(glTexture2D, glTextureMinFilter, glLinear)
	f.TexParameteri(glTexture2D, glTextureMagFilter, glLinear)
}

func (g *lineGL) FramebufferNew(t any) any {
	fb := g.f.CreateFramebuffer()
	g.f.BindFramebuffer(glFramebuffer, fb)
	g.f.FramebufferTexture2D(glFramebuffer, glColorAttachment0, glTexture2D, t.(glimage.Texture), 0)
	return fb
}

// FramebufferBind draws into fb, or for nil into nothing of this layer's: DrawGL binds the
// window's own after.
func (g *lineGL) FramebufferBind(fb any) {
	if fb != nil {
		g.f.BindFramebuffer(glFramebuffer, fb.(glimage.Framebuffer))
	}
}

// crossfade is what the layer keeps of a crossfade.
type crossfade struct {
	pass   *framegl.TransitionPass
	gl     *lineGL
	off    bool // its programs did not build
	number int
	// picture is the last frame with the crossfade over it, made of no texture without one.
	picture target
}

// begin is told of a frame with a crossfade before it is drawn: with a new number the
// picture shown before it is kept, src if there is one.
func (x *crossfade) begin(f *glimage.Functions, number int, size image.Point, src *target) {
	if x.off {
		return
	}
	if x.pass == nil {
		x.gl = &lineGL{f: f}
		pass, err := framegl.TransitionPassNew(x.gl)
		if err != nil {
			x.off = true
			return
		}
		pass.TopFirst = true
		x.pass = pass
	}
	x.gl.f = f
	x.pass.Sized(size)
	if number != x.number {
		x.number = number
		if src != nil && src.size != (image.Point{}) {
			x.pass.Hold(src.tex)
		}
	}
}

// picture is the frame just drawn as it is shown: the CPU's, the passes', or either with
// its crossfade over it.
func (l *Layer) picture(g *frameGL) *target {
	if g.f.Crossfade != nil && l.crossed.picture.size != (image.Point{}) {
		return &l.crossed.picture
	}
	if g.f.Image != nil {
		return &l.pic
	}
	return &l.out[l.cur]
}

// crossfadeDraw lays g's crossfade over the frame just drawn.
func (l *Layer) crossfadeDraw(f *glimage.Functions, g *frameGL, size image.Point) {
	x := &l.crossed
	x.picture = target{}
	if g.f.Crossfade == nil || x.off || x.pass == nil {
		return
	}
	f.Disable(glBlend)
	drawn := l.picture(g)
	x.picture = target{tex: x.pass.Draw(drawn.tex, g.f.Crossfade.Uniforms, nil).(glimage.Texture), size: size}
	f.ActiveTexture(glTexture0)
}
