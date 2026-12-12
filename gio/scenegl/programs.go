//go:build (cgo && unix) || js

package scenegl

import (
	"fmt"
	"image"

	"github.com/0magnet/gio/gpu/glimage"
)

// program is a linked program and its uniforms by name.
type program struct {
	prog glimage.Program
	u    map[string]glimage.Uniform
}

// programs are the layer's GL objects, made once on Gio's context.
type programs struct {
	lines, compose, display, show program
	linesArray, emptyArray        glimage.VertexArray
	buf                           glimage.Buffer
}

// The vertex shader of the passes over the whole frame: one triangle
// covering it, from gl_VertexID alone.
const fullscreenVertex = `#version 300 es
void main() {
	vec2 p = vec2(float((gl_VertexID << 1) & 2), float(gl_VertexID & 2));
	gl_Position = vec4(p * 2.0 - 1.0, 0.0, 1.0);
}
`

// Lines in the frame's pixels, row 0 the top, as Gio samples a texture.
const linesVertex = `#version 300 es
in vec2 aPos;
in vec3 aColor;
uniform vec2 uSize;
uniform vec2 uOffset;
uniform float uPointSize;
out vec3 vColor;
void main() {
	gl_Position = vec4((aPos + uOffset) / uSize * 2.0 - 1.0, 0.0, 1.0);
	gl_PointSize = uPointSize;
	vColor = aColor;
}
`

const linesFragment = `#version 300 es
precision highp float;
in vec3 vColor;
uniform float uAlpha;
out vec4 fragColor;
void main() {
	fragColor = vec4(vColor * uAlpha, uAlpha);
}
`

// The CPU scene's afterglow (rackhost.scene.afterglow): the last frame
// faded by uKeep added over the background, and with Persist kept where
// this one shows only the background.
const composeFragment = `#version 300 es
precision highp float;
uniform sampler2D uLines;
uniform sampler2D uOld;
uniform vec3 uBack;
uniform float uKeep;
uniform int uPersist;
uniform int uOldOK;
uniform int uAdd;
out vec4 fragColor;
bool isBack(vec3 c) { return all(lessThan(abs(c - uBack), vec3(0.5 / 255.0))); }
void main() {
	ivec2 p = ivec2(gl_FragCoord.xy);
	vec4 l = texelFetch(uLines, p, 0);
	vec3 m = uBack;
	if (l.a > 0.0) {
		m = uAdd == 1 ? min(uBack + l.rgb, 1.0) : l.rgb;
	}
	if (uOldOK == 1) {
		vec3 old = texelFetch(uOld, p, 0).rgb;
		if (uKeep > 0.0) {
			m = clamp(m + uKeep * (old - uBack), 0.0, 1.0);
		}
		if (uPersist == 1 && isBack(m)) {
			m = old;
		}
	}
	fragColor = vec4(m, 1.0);
}
`

// The CPU scene's backdrop and tint (rackhost's withBackdrop and toPixels)
// and its tube (rackhost.crtState.crt).
const displayFragment = `#version 300 es
precision highp float;
uniform sampler2D uM;
uniform sampler2D uBackdrop;
uniform sampler2D uCrtOld;
uniform int uBackdropOK;
uniform vec3 uBack;
uniform vec3 uTint;
uniform vec2 uSize;
uniform int uCrt;
uniform int uCrtOldOK;
uniform vec3 uPhColor;
uniform vec3 uPhKeep;
out vec4 fragColor;
bool isBack(vec3 c) { return all(lessThan(abs(c - uBack), vec3(0.5 / 255.0))); }
void main() {
	ivec2 p = ivec2(gl_FragCoord.xy);
	vec3 c = texelFetch(uM, p, 0).rgb;
	if (uBackdropOK == 1 && isBack(c)) {
		vec3 b = texelFetch(uBackdrop, p, 0).rgb;
		if (!isBack(b)) {
			c = b;
		}
	}
	if (isBack(c)) {
		c += min(uTint, 1.0 - c);
	}
	if (uCrt == 1) {
		float lum = isBack(c) ? 0.0 : max(c.r, max(c.g, c.b));
		vec2 d = (floor(gl_FragCoord.xy) - uSize * 0.5) / (uSize * 0.5);
		float vignette = 1.0 - 0.35 * min(dot(d, d), 1.0);
		vec3 v = uPhColor * lum * vignette;
		if (uCrtOldOK == 1) {
			v = max(v, texelFetch(uCrtOld, p, 0).rgb * uPhKeep);
		}
		c = max(v, uBack * vignette);
	}
	fragColor = vec4(c, 1.0);
}
`

// The picture into Gio's sRGB texture, stretched to it. Its colors are
// the page's, sRGB-encoded bytes, so they are decoded for the texture to
// encode them back.
const showFragment = `#version 300 es
precision highp float;
uniform sampler2D uPic;
uniform vec2 uDst;
out vec4 fragColor;
vec3 linear(vec3 c) {
	return mix(c / 12.92, pow((c + 0.055) / 1.055, vec3(2.4)), step(0.04045, c));
}
void main() {
	vec3 c = texture(uPic, gl_FragCoord.xy / uDst).rgb;
	fragColor = vec4(linear(c), 1.0);
}
`

func programsNew(f *glimage.Functions) (*programs, error) {
	p := &programs{}
	var err error
	link := func(dst *program, vs, fs string, attribs []string, uniforms ...string) {
		if err != nil {
			return
		}
		dst.prog, err = glimage.ProgramNew(f, vs, fs, attribs)
		if err != nil {
			err = fmt.Errorf("scenegl: %w", err)
			return
		}
		dst.u = map[string]glimage.Uniform{}
		for _, u := range uniforms {
			dst.u[u] = f.GetUniformLocation(dst.prog, u)
		}
	}
	link(&p.lines, linesVertex, linesFragment, []string{"aPos", "aColor"}, "uSize", "uOffset", "uPointSize", "uAlpha")
	link(&p.compose, fullscreenVertex, composeFragment, nil, "uLines", "uOld", "uBack", "uKeep", "uPersist", "uOldOK", "uAdd")
	link(&p.display, fullscreenVertex, displayFragment, nil, "uM", "uBackdrop", "uCrtOld", "uBackdropOK", "uBack", "uTint", "uSize", "uCrt", "uCrtOldOK", "uPhColor", "uPhKeep")
	link(&p.show, fullscreenVertex, showFragment, nil, "uPic", "uDst")
	if err != nil {
		return nil, err
	}
	p.buf = f.CreateBuffer()
	p.linesArray = f.CreateVertexArray()
	f.BindVertexArray(p.linesArray)
	f.BindBuffer(glArrayBuffer, p.buf)
	f.EnableVertexAttribArray(0)
	f.EnableVertexAttribArray(1)
	f.VertexAttribPointer(0, 2, glFloat, false, 20, 0)
	f.VertexAttribPointer(1, 3, glFloat, false, 20, 8)
	p.emptyArray = f.CreateVertexArray()
	f.BindVertexArray(glimage.VertexArray{})
	return p, nil
}

// fullscreen draws the bound program over the whole viewport.
func (p *programs) fullscreen(f *glimage.Functions) {
	f.BindVertexArray(p.emptyArray)
	f.DrawArrays(glTriangles, 0, 3)
	f.BindVertexArray(glimage.VertexArray{})
}

// haloPasses are the page's XY beam passes (pkg/attractor xyPasses): dim
// copies 1.4 pixels round the line, then the line itself.
var haloPasses = [][3]float32{
	{1.4, 0, 0.35}, {-1.4, 0, 0.35}, {0, 1.4, 0.35}, {0, -1.4, 0.35},
	{1.4, 1.4, 0.22}, {-1.4, -1.4, 0.22}, {1.4, -1.4, 0.22}, {-1.4, 1.4, 0.22},
	{0, 0, 1},
}

// linesDraw draws g's lines and points into the bound framebuffer, size
// pixels: each overwriting what is under it as rasterview's brush does, or
// with a halo added up as the page's XY scope adds its passes.
func (p *programs) linesDraw(f *glimage.Functions, g *frameGL, size image.Point, halo bool, width float32) {
	lp := p.lines
	f.UseProgram(lp.prog)
	f.Uniform2f(lp.u["uSize"], float32(size.X), float32(size.Y))
	f.Uniform1f(lp.u["uPointSize"], max(width, 1))
	f.BindVertexArray(p.linesArray)
	f.BindBuffer(glArrayBuffer, p.buf)
	passes := haloPasses[len(haloPasses)-1:]
	if halo {
		passes = haloPasses
		f.Enable(glBlend)
		f.BlendFuncSeparate(glOne, glOne, glOne, glOne)
	}
	for _, batch := range []struct {
		data []byte
		n    int
		mode glimage.Enum
	}{{g.segments, g.nSeg, glLines}, {g.triangles, g.nTri, glTriangles}, {g.points, g.nPoints, glPoints}} {
		if batch.n == 0 {
			continue
		}
		f.BufferData(glArrayBuffer, len(batch.data), glStreamDraw, batch.data)
		for _, pass := range passes {
			f.Uniform2f(lp.u["uOffset"], pass[0], pass[1])
			f.Uniform1f(lp.u["uAlpha"], pass[2])
			f.DrawArrays(batch.mode, 0, batch.n)
		}
	}
	if halo {
		f.Disable(glBlend)
	}
	f.BindVertexArray(glimage.VertexArray{})
}
