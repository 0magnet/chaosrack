//go:build gio && ((cgo && unix) || js)

package scenegl

import (
	"github.com/0magnet/gio/gpu/glimage"

	"github.com/0magnet/chaosrack/pkg/linedraw"
)

// More GL enums, from the GL ES 3.0 headers.
const (
	glDynamicDraw        glimage.Enum = 0x88E8
	glElementArrayBuffer glimage.Enum = 0x8893
	glUnsignedShort      glimage.Enum = 0x1403
)

// lineGL is linedraw's GL on Gio's Functions. It is made in DrawGL and
// used only there.
type lineGL struct {
	f *glimage.Functions
}

func (g *lineGL) ProgramNew(vertex, fragment string) (any, string, bool) {
	p, err := glimage.ProgramNew(g.f, vertex, fragment, nil)
	if err != nil {
		return nil, err.Error(), false
	}
	return p, "", true
}

func (g *lineGL) ProgramDelete(p any) { g.f.DeleteProgram(p.(glimage.Program)) }

func (g *lineGL) ProgramUse(p any) { g.f.UseProgram(p.(glimage.Program)) }

func (g *lineGL) UniformLocation(p any, name string) (any, bool) {
	u := g.f.GetUniformLocation(p.(glimage.Program), name)
	return u, u.Valid()
}

func (g *lineGL) Uniform1f(l any, v float32) { g.f.Uniform1f(l.(glimage.Uniform), v) }

func (g *lineGL) Uniform1i(l any, v int) { g.f.Uniform1i(l.(glimage.Uniform), v) }

func (g *lineGL) Uniform3f(l any, a, b, c float32) { g.f.Uniform3f(l.(glimage.Uniform), a, b, c) }

func (g *lineGL) UniformMatrix4(l any, m *[16]float32) {
	g.f.UniformMatrix4fv(l.(glimage.Uniform), m)
}

func (g *lineGL) BufferNew() any { return g.f.CreateBuffer() }

func (g *lineGL) BufferDelete(b any) { g.f.DeleteBuffer(b.(glimage.Buffer)) }

func (g *lineGL) ArrayData(b any, v []float32) {
	g.f.BindBuffer(glArrayBuffer, b.(glimage.Buffer))
	g.f.BufferData(glArrayBuffer, 4*len(v), glStreamDraw, floatBytes(v))
}

func (g *lineGL) ArrayAlloc(b any, floats int) {
	g.f.BindBuffer(glArrayBuffer, b.(glimage.Buffer))
	g.f.BufferData(glArrayBuffer, 4*floats, glDynamicDraw, nil)
}

func (g *lineGL) ArraySubData(b any, offset int, v []float32) {
	g.f.BindBuffer(glArrayBuffer, b.(glimage.Buffer))
	g.f.BufferSubData(glArrayBuffer, 4*offset, floatBytes(v))
}

func (g *lineGL) IndexData(b any, idx []uint16) {
	g.f.BindBuffer(glElementArrayBuffer, b.(glimage.Buffer))
	g.f.BufferData(glElementArrayBuffer, 2*len(idx), glStreamDraw, uint16Bytes(idx))
}

func (g *lineGL) VertexArrayNew() any { return g.f.CreateVertexArray() }

func (g *lineGL) VertexArrayDelete(va any) { g.f.DeleteVertexArray(va.(glimage.VertexArray)) }

func (g *lineGL) VertexArrayBind(va any) {
	if va == nil {
		g.f.BindVertexArray(glimage.VertexArray{})
		return
	}
	g.f.BindVertexArray(va.(glimage.VertexArray))
}

func (g *lineGL) AttribFloats(loc, size, stride, offset int) {
	g.f.EnableVertexAttribArray(glimage.Attrib(loc))
	g.f.VertexAttribPointer(glimage.Attrib(loc), size, glFloat, false, 4*stride, 4*offset)
}

func (g *lineGL) DrawArrays(m linedraw.Mode, first, count int) {
	g.f.DrawArrays(glimage.Enum(m), first, count)
}

func (g *lineGL) DrawElements(m linedraw.Mode, count int) {
	g.f.DrawElements(glimage.Enum(m), count, glUnsignedShort, 0)
}

func (g *lineGL) TextureNew() any { return g.f.CreateTexture() }

func (g *lineGL) TextureDelete(t any) { g.f.DeleteTexture(t.(glimage.Texture)) }

func (g *lineGL) TextureUpload(t any, w, h int, rgba []byte) {
	f := g.f
	f.ActiveTexture(glTexture0)
	f.BindTexture(glTexture2D, t.(glimage.Texture))
	f.TexImage2D(glTexture2D, 0, glRGBA8, w, h, glRGBA, glUnsignedByte)
	f.TexParameteri(glTexture2D, glTextureMinFilter, glLinear)
	f.TexParameteri(glTexture2D, glTextureMagFilter, glLinear)
	f.TexParameteri(glTexture2D, glTextureWrapS, glClampToEdge)
	f.TexParameteri(glTexture2D, glTextureWrapT, glClampToEdge)
	f.PixelStorei(glUnpackRowLength, 0)
	f.TexSubImage2D(glTexture2D, 0, 0, 0, w, h, glRGBA, glUnsignedByte, rgba)
}

func (g *lineGL) TextureBind(unit int, t any) {
	g.f.ActiveTexture(glTexture0 + glimage.Enum(unit))
	g.f.BindTexture(glTexture2D, t.(glimage.Texture))
	g.f.ActiveTexture(glTexture0)
}

func (g *lineGL) BlendAdd(on bool) {
	if !on {
		g.f.Disable(glBlend)
		return
	}
	g.f.Enable(glBlend)
	g.f.BlendFuncSeparate(glOne, glOne, glOne, glOne)
}
