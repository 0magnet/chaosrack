//go:build gio && ((cgo && unix) || js)

package scenegl

import (
	"image"

	"github.com/0magnet/gio/gpu/glimage"

	"github.com/0magnet/chaosrack/pkg/shaderdraw"
)

// More GL enums, from the GL ES 3.0 headers.
const (
	glFramebufferComplete glimage.Enum = 0x8CD5
	glHalfFloat           glimage.Enum = 0x140B
	glRGBA16F             glimage.Enum = 0x881A
)

// shaderGL is shaderdraw's GL on Gio's Functions. It is made in DrawGL and
// used only there; out is the target the shader's frame is drawn into.
type shaderGL struct {
	f       *glimage.Functions
	empty   glimage.VertexArray
	out     target
	floatOK int // 0 not tried, 1 yes, 2 no
}

func (g *shaderGL) ProgramNew(fragment string) (any, string, bool) {
	p, err := glimage.ProgramNew(g.f, shaderdraw.VertexShader, fragment, nil)
	if err != nil {
		return nil, err.Error(), false
	}
	return p, "", true
}

func (g *shaderGL) ProgramDelete(p any) { g.f.DeleteProgram(p.(glimage.Program)) }

func (g *shaderGL) ProgramUse(p any) { g.f.UseProgram(p.(glimage.Program)) }

func (g *shaderGL) UniformLocation(p any, name string) (any, bool) {
	u := g.f.GetUniformLocation(p.(glimage.Program), name)
	return u, u.Valid()
}

func (g *shaderGL) Uniform1f(l any, v float32) { g.f.Uniform1f(l.(glimage.Uniform), v) }

func (g *shaderGL) Uniform1i(l any, v int) { g.f.Uniform1i(l.(glimage.Uniform), v) }

func (g *shaderGL) Uniform2f(l any, a, b float32) { g.f.Uniform2f(l.(glimage.Uniform), a, b) }

func (g *shaderGL) Uniform3f(l any, a, b, c float32) { g.f.Uniform3f(l.(glimage.Uniform), a, b, c) }

func (g *shaderGL) Uniform4f(l any, a, b, c, d float32) {
	g.f.Uniform4f(l.(glimage.Uniform), a, b, c, d)
}

func (g *shaderGL) TextureNew(w, h int, float bool) any {
	f := g.f
	t := f.CreateTexture()
	f.ActiveTexture(glTexture0)
	f.BindTexture(glTexture2D, t)
	if float {
		f.TexImage2D(glTexture2D, 0, glRGBA16F, w, h, glRGBA, glHalfFloat)
	} else {
		f.TexImage2D(glTexture2D, 0, glRGBA8, w, h, glRGBA, glUnsignedByte)
	}
	f.TexParameteri(glTexture2D, glTextureMinFilter, glLinear)
	f.TexParameteri(glTexture2D, glTextureMagFilter, glLinear)
	f.TexParameteri(glTexture2D, glTextureWrapS, glClampToEdge)
	f.TexParameteri(glTexture2D, glTextureWrapT, glClampToEdge)
	return t
}

func (g *shaderGL) TextureUpload(t any, w, h int, rgba []byte) {
	upload(g.f, target{tex: t.(glimage.Texture)}, rgba, image.Pt(w, h))
}

func (g *shaderGL) TextureDelete(t any) { g.f.DeleteTexture(t.(glimage.Texture)) }

func (g *shaderGL) TextureBind(unit int, t any) {
	g.f.ActiveTexture(glTexture0 + glimage.Enum(unit))
	g.f.BindTexture(glTexture2D, t.(glimage.Texture))
}

func (g *shaderGL) FramebufferNew(t any) any {
	f := g.f
	fb := f.CreateFramebuffer()
	f.BindFramebuffer(glFramebuffer, fb)
	f.FramebufferTexture2D(glFramebuffer, glColorAttachment0, glTexture2D, t.(glimage.Texture), 0)
	if f.CheckFramebufferStatus(glFramebuffer) != glFramebufferComplete {
		f.DeleteFramebuffer(fb)
		return nil
	}
	return fb
}

func (g *shaderGL) FramebufferDelete(fb any) { g.f.DeleteFramebuffer(fb.(glimage.Framebuffer)) }

func (g *shaderGL) DrawInto(fb any, w, h int) {
	if fb == nil {
		fb = g.out.fbo
	}
	g.f.BindFramebuffer(glFramebuffer, fb.(glimage.Framebuffer))
	g.f.Viewport(0, 0, w, h)
}

func (g *shaderGL) Clear() {
	g.f.ClearColor(0, 0, 0, 0)
	g.f.Clear(glColorBufferBit)
}

func (g *shaderGL) Fullscreen() {
	g.f.BindVertexArray(g.empty)
	g.f.DrawArrays(glTriangles, 0, 3)
	g.f.BindVertexArray(glimage.VertexArray{})
}

// FloatTargets tries a float target once: desktop GL ES 3 drivers mostly
// draw into one, and ES 3.0 alone need not.
func (g *shaderGL) FloatTargets() bool {
	if g.floatOK == 0 {
		g.floatOK = 2
		t := g.TextureNew(4, 4, true)
		if fb := g.FramebufferNew(t); fb != nil {
			g.floatOK = 1
			g.FramebufferDelete(fb)
		}
		g.TextureDelete(t)
	}
	return g.floatOK == 1
}
