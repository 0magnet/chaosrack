//go:build gio && ((cgo && unix) || js)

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
	lines, quad, compose, display, show program
	linesArray, quadArray, emptyArray   glimage.VertexArray
	buf                                 glimage.Buffer
}

// The vertex shader of the passes over the whole frame: one triangle
// covering it, from gl_VertexID alone.
const fullscreenVertex = `#version 300 es
void main() {
	vec2 p = vec2(float((gl_VertexID << 1) & 2), float(gl_VertexID & 2));
	gl_Position = vec4(p * 2.0 - 1.0, 0.0, 1.0);
}
`

// Lines in the cell's pixels, row 0 the top, as Gio samples a texture.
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

// A picture on a plane, its corners in the cell's pixels.
const quadVertex = `#version 300 es
in vec2 aPos;
in vec2 aUV;
uniform vec2 uSize;
out vec2 vUV;
void main() {
	gl_Position = vec4(aPos / uSize * 2.0 - 1.0, 0.0, 1.0);
	vUV = aUV;
}
`

// The page's textured shader (pkg/attractor textured_js.go): uShift
// scrolls the picture round, and a pixel over several of its columns is
// their average, so scrolling detail does not flicker.
const quadFragment = `#version 300 es
precision highp float;
in vec2 vUV;
uniform sampler2D uPic;
uniform float uShift;
uniform float uAverageW;
out vec4 fragColor;
void main() {
	float u = mod(vUV.x + uShift, 1.0);
	vec4 c = texture(uPic, vec2(u, vUV.y));
	float span = (abs(dFdx(vUV.x)) + abs(dFdy(vUV.x))) * uAverageW;
	if (span > 1.0) {
		float n = min(ceil(span), 8.0);
		c = vec4(0.0);
		for (int i = 0; i < 8; i++) {
			if (float(i) >= n) { break; }
			float o = ((float(i) + 0.5) / n - 0.5) * span / uAverageW;
			c += texture(uPic, vec2(mod(vUV.x + uShift + o, 1.0), vUV.y));
		}
		c /= n;
	}
	fragColor = vec4(c.rgb, 1.0);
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
// down is c in whole bytes, rounded down as the CPU scene stores a fading
// pixel: a texture would round it up and leave a glow that never fades.
vec3 down(vec3 c) { return floor(c * 255.0 + 1e-3) / 255.0; }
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
			m = clamp(m + down(uKeep * (old - uBack)), 0.0, 1.0);
		}
		if (uPersist == 1 && isBack(m)) {
			m = old;
		}
	}
	fragColor = vec4(m, 1.0);
}
`

// The CPU scene's backdrop and tint (rackhost's withBackdrop and toPixels),
// its water (rackhost's refract, as the page's water_js.go bends its frame:
// the height packed in R and G, sampled smoothly) and its tube
// (rackhost.crtState.crt).
const displayFragment = `#version 300 es
precision highp float;
uniform sampler2D uM;
uniform sampler2D uBackdrop;
uniform sampler2D uCrtOld;
uniform sampler2D uHeight;
uniform int uBackdropOK;
uniform vec3 uBack;
uniform vec3 uTint;
uniform vec2 uSize;
uniform int uWater;
uniform float uAmount;
uniform float uAspect2;
uniform float uTexel;
uniform int uCrt;
uniform int uCrtOldOK;
uniform vec3 uPhColor;
uniform vec3 uPhKeep;
out vec4 fragColor;
bool isBack(vec3 c) { return all(lessThan(abs(c - uBack), vec3(0.5 / 255.0))); }
// down is c in whole bytes, rounded down as the CPU scene stores a fading
// pixel: a texture would round it up and leave a glow that never fades.
vec3 down(vec3 c) { return floor(c * 255.0 + 1e-3) / 255.0; }
float h(vec2 uv) {
	vec4 t = texture(uHeight, uv);
	return (t.r + t.g / 255.0) * 2.0 - 1.0;
}
vec3 shown(ivec2 q) {
	vec3 c = texelFetch(uM, q, 0).rgb;
	if (uBackdropOK == 1 && isBack(c)) {
		vec3 b = texelFetch(uBackdrop, q, 0).rgb;
		if (!isBack(b)) {
			c = b;
		}
	}
	if (isBack(c)) {
		c += min(uTint, 1.0 - c);
	}
	return c;
}
void main() {
	ivec2 p = ivec2(gl_FragCoord.xy);
	ivec2 q = p;
	if (uWater == 1) {
		// Central differences: the slope, which is what bends light.
		vec2 uv = gl_FragCoord.xy / uSize;
		float hx = h(uv + vec2(uTexel, 0.0)) - h(uv - vec2(uTexel, 0.0));
		float hy = h(uv + vec2(0.0, uTexel)) - h(uv - vec2(0.0, uTexel));
		vec2 off = vec2(hx / uAspect2, hy) * uAmount * uSize;
		q = clamp(ivec2(floor(gl_FragCoord.xy + off)), ivec2(0), ivec2(uSize) - 1);
	}
	vec3 c = shown(q);
	if (uCrt == 1) {
		float lum = isBack(c) ? 0.0 : max(c.r, max(c.g, c.b));
		vec2 d = (floor(gl_FragCoord.xy) - uSize * 0.5) / (uSize * 0.5);
		float vignette = 1.0 - 0.35 * min(dot(d, d), 1.0);
		vec3 v = uPhColor * lum * vignette;
		if (uCrtOldOK == 1) {
			v = max(v, down(texelFetch(uCrtOld, p, 0).rgb * uPhKeep));
		}
		c = max(v, uBack * vignette);
	}
	fragColor = vec4(c, 1.0);
}
`

// The picture stretched over the target. Its colors are the page's,
// sRGB-encoded bytes, so for Gio's sRGB texture (uLinear) they are decoded
// for the texture to encode them back.
const showFragment = `#version 300 es
precision highp float;
uniform sampler2D uPic;
uniform vec2 uDst;
uniform int uLinear;
out vec4 fragColor;
vec3 linear(vec3 c) {
	return mix(c / 12.92, pow((c + 0.055) / 1.055, vec3(2.4)), step(0.04045, c));
}
void main() {
	vec3 c = texture(uPic, gl_FragCoord.xy / uDst).rgb;
	fragColor = vec4(uLinear == 1 ? linear(c) : c, 1.0);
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
	link(&p.quad, quadVertex, quadFragment, []string{"aPos", "aUV"}, "uSize", "uPic", "uShift", "uAverageW")
	link(&p.compose, fullscreenVertex, composeFragment, nil, "uLines", "uOld", "uBack", "uKeep", "uPersist", "uOldOK", "uAdd")
	link(&p.display, fullscreenVertex, displayFragment, nil, "uM", "uBackdrop", "uCrtOld", "uHeight", "uBackdropOK", "uBack", "uTint", "uSize",
		"uWater", "uAmount", "uAspect2", "uTexel", "uCrt", "uCrtOldOK", "uPhColor", "uPhKeep")
	link(&p.show, fullscreenVertex, showFragment, nil, "uPic", "uDst", "uLinear")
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
	p.quadArray = f.CreateVertexArray()
	f.BindVertexArray(p.quadArray)
	f.BindBuffer(glArrayBuffer, p.buf)
	f.EnableVertexAttribArray(0)
	f.EnableVertexAttribArray(1)
	f.VertexAttribPointer(0, 2, glFloat, false, 16, 0)
	f.VertexAttribPointer(1, 2, glFloat, false, 16, 8)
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

// showDraw draws src stretched over the bound framebuffer, size pixels:
// decoded for an sRGB target when linear is set.
func (p *programs) showDraw(f *glimage.Functions, src target, size image.Point, linear bool) {
	s := p.show
	f.UseProgram(s.prog)
	f.ActiveTexture(glTexture0)
	f.BindTexture(glTexture2D, src.tex)
	f.Uniform1i(s.u["uPic"], 0)
	f.Uniform2f(s.u["uDst"], float32(size.X), float32(size.Y))
	f.Uniform1i(s.u["uLinear"], boolInt(linear))
	p.fullscreen(f)
}

// haloPasses are the page's XY beam passes (pkg/attractor xyPasses): dim
// copies 1.4 pixels round the line, then the line itself.
var haloPasses = [][3]float32{
	{1.4, 0, 0.35}, {-1.4, 0, 0.35}, {0, 1.4, 0.35}, {0, -1.4, 0.35},
	{1.4, 1.4, 0.22}, {-1.4, -1.4, 0.22}, {1.4, -1.4, 0.22}, {-1.4, 1.4, 0.22},
	{0, 0, 1},
}

// linesDraw draws c's lines and points into the bound framebuffer, whose
// viewport is the cell, size pixels: each overwriting what is under it as
// rasterview's brush does, or with a halo added up as the page's XY scope
// adds its passes.
func (p *programs) linesDraw(f *glimage.Functions, c *cellGL, size image.Point) {
	if c.nSeg == 0 && c.nTri == 0 && c.nPoints == 0 {
		return
	}
	lp := p.lines
	f.UseProgram(lp.prog)
	f.Uniform2f(lp.u["uSize"], float32(size.X), float32(size.Y))
	f.Uniform1f(lp.u["uPointSize"], c.width)
	f.BindVertexArray(p.linesArray)
	f.BindBuffer(glArrayBuffer, p.buf)
	passes := haloPasses[len(haloPasses)-1:]
	if c.halo {
		passes = haloPasses
		f.Enable(glBlend)
		f.BlendFuncSeparate(glOne, glOne, glOne, glOne)
	}
	for _, batch := range []struct {
		data []byte
		n    int
		mode glimage.Enum
	}{{c.segments, c.nSeg, glLines}, {c.triangles, c.nTri, glTriangles}, {c.points, c.nPoints, glPoints}} {
		if batch.n == 0 {
			continue
		}
		f.BufferData(glArrayBuffer, len(batch.data), glStreamDraw, batch.data)
		ps := passes
		if batch.mode == glLines && !c.halo && c.width > 1 {
			ps = brushPasses(c.width)
		}
		for _, pass := range ps {
			f.Uniform2f(lp.u["uOffset"], pass[0], pass[1])
			f.Uniform1f(lp.u["uAlpha"], pass[2])
			f.DrawArrays(batch.mode, 0, batch.n)
		}
	}
	if c.halo {
		f.Disable(glBlend)
	}
	f.BindVertexArray(glimage.VertexArray{})
}

// brushPasses draw one pixel lines w times across and down, a square brush
// w pixels wide as rasterview's, from one upload rather than a quad each.
func brushPasses(w float32) [][3]float32 {
	n := int(w)
	ps := make([][3]float32, 0, n*n)
	for i := range n {
		for j := range n {
			ps = append(ps, [3]float32{float32(i) - float32(n-1)/2, float32(j) - float32(n-1)/2, 1})
		}
	}
	return ps
}
