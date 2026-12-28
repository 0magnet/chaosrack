package framegl

import (
	"image"

	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/scenemask"
)

// crossVertex is one triangle over the whole target, with its texture coordinates, 0 to 1
// over the target.
const crossVertex = `#version 300 es
out vec2 vUV;
void main() {
	vec2 p = vec2(float((gl_VertexID << 1) & 2), float(gl_VertexID & 2));
	vUV = p;
	gl_Position = vec4(p * 2.0 - 1.0, 0.0, 1.0);
}
`

// crossCopyFragment is a picture as it is, or the other way up for uTurned 1.
const crossCopyFragment = `#version 300 es
precision highp float;
uniform sampler2D uFrame;
uniform int uTurned;
in vec2 vUV;
out vec4 fragColor;
void main() { fragColor = vec4(texture(uFrame, vec2(vUV.x, uTurned == 1 ? 1.0 - vUV.y : vUV.y)).rgb, 1.0); }
`

// crossColumnsFragment copies a picture pixel for pixel into the viewport it is drawn
// over, for the slit scan's columns.
const crossColumnsFragment = `#version 300 es
precision highp float;
uniform sampler2D uFrame;
out vec4 fragColor;
void main() { fragColor = vec4(texelFetch(uFrame, ivec2(gl_FragCoord.xy), 0).rgb, 1.0); }
`

// TransitionPass draws a transition or a crossfade (linedraw.TransitionFragment) of a
// picture held over another one, both textures.
type TransitionPass struct {
	// TopFirst says row 0 of the pictures is the top, as this package's own passes and
	// the Gio window's have it, and not the bottom as on a canvas.
	TopFirst bool

	gl                        GL
	fade, columns, copied     Program
	empty                     any
	held, scan, mixed, turned drawTarget
	size                      image.Point
	filled                    bool // held has a picture
	scanned                   int  // columns of the slit scan, from the left
	images                    map[*scenemask.Image]any
	blank                     any
}

// TransitionPassNew compiles the pass's programs.
func TransitionPassNew(gl GL) (*TransitionPass, error) {
	p := &TransitionPass{gl: gl, images: map[*scenemask.Image]any{}}
	var err error
	link := func(dst *Program, fragment string, samplers []string, uniforms ...string) {
		if err == nil {
			*dst, err = ProgramNew(gl, crossVertex, fragment, samplers, uniforms)
		}
	}
	link(&p.copied, crossCopyFragment, []string{"uFrame"}, "uTurned")
	link(&p.columns, crossColumnsFragment, []string{"uFrame"})
	link(&p.fade, linedraw.TransitionFragment, linedraw.TransitionSamplers, linedraw.TransitionUniformNames...)
	if err != nil {
		return nil, err
	}
	p.blank = gl.TextureNew()
	gl.TextureAlloc(p.blank, 1, 1)
	gl.TextureSubUpload(p.blank, 0, 0, 1, 1, []byte{0, 0, 0, 255})
	p.empty = gl.VertexArrayNew()
	return p, nil
}

// ImageTexture is img's texture, uploaded the first time, or a blank one for nil.
func (p *TransitionPass) ImageTexture(img *scenemask.Image) any {
	if img == nil {
		return p.blank
	}
	if t, ok := p.images[img]; ok {
		return t
	}
	g := p.gl
	t := g.TextureNew()
	g.TextureAlloc(t, img.W, img.H)
	g.TextureSubUpload(t, 0, 0, img.W, img.H, img.RGBA())
	g.TextureLinear(t)
	p.images[img] = t
	return t
}

// Sized makes the pass draw size pixels, and forgets the picture held at another size.
func (p *TransitionPass) Sized(size image.Point) {
	if size == p.size {
		return
	}
	p.size, p.filled, p.scanned = size, false, 0
	for _, t := range []*drawTarget{&p.held, &p.scan, &p.mixed, &p.turned} {
		t.ensure(p.gl, size)
		p.gl.TextureLinear(t.tex)
	}
}

// Hold keeps picture, stretched to the pass's size, as the one the next frames give up.
func (p *TransitionPass) Hold(picture any) {
	p.copyDraw(&p.held, picture)
	p.filled, p.scanned = true, 0
}

// copyDraw copies picture into t, the pass's way up, or back from it.
func (p *TransitionPass) copyDraw(t *drawTarget, picture any) {
	p.bind(&p.copied, t.fb, picture)
	p.gl.Uniform1i(p.copied.Uniforms["uTurned"], intOf(p.TopFirst))
	p.gl.DrawArrays(Triangles, 0, 3)
}

// bind readies program pr to draw into fb with textures on its samplers in order.
func (p *TransitionPass) bind(pr *Program, fb any, textures ...any) {
	g := p.gl
	g.FramebufferBind(fb)
	g.Viewport(0, 0, p.size.X, p.size.Y)
	g.ProgramUse(pr.Prog)
	for unit, t := range textures {
		g.TextureBind(unit, t)
	}
	g.VertexArrayBind(p.empty)
}

// Draw lays the transition u, with a mask's image if it has one, over picture, and is the
// texture it drew into: picture itself while nothing is held.
func (p *TransitionPass) Draw(picture any, u linedraw.TransitionUniforms, mask *scenemask.Image) any {
	if !p.filled {
		return picture
	}
	g, w, h := p.gl, p.size.X, p.size.Y
	if p.TopFirst {
		p.copyDraw(&p.turned, picture)
		picture = p.turned.tex
	}
	if u.Kind == linedraw.TransitionKindSlitscan {
		if upTo := min(int(float64(u.Edge)+0.5), w); upTo > p.scanned {
			p.bind(&p.columns, p.scan.fb, picture)
			g.Viewport(p.scanned, 0, upTo-p.scanned, h)
			g.DrawArrays(Triangles, 0, 3)
			p.scanned = upTo
		}
	}
	if u.Kind != linedraw.TransitionKindMask {
		mask = nil
	}
	t := &p.fade
	p.bind(t, p.mixed.fb, p.held.tex, picture, p.scan.tex, p.ImageTexture(mask))
	g.Uniform1i(t.Uniforms["uKind"], int(u.Kind))
	g.Uniform1f(t.Uniforms["uMix"], u.Mix)
	g.Uniform3f(t.Uniforms["uColor"], u.Color[0], u.Color[1], u.Color[2])
	g.Uniform1f(t.Uniforms["uZoom"], u.Zoom)
	g.Uniform2f(t.Uniforms["uRes"], float32(w), float32(h))
	g.Uniform2f(t.Uniforms["uDir"], u.Dir[0], u.Dir[1])
	g.Uniform1f(t.Uniforms["uEdge"], u.Edge)
	g.Uniform1f(t.Uniforms["uSoft"], u.Soft)
	g.Uniform1f(t.Uniforms["uBlock"], u.Block)
	g.Uniform1f(t.Uniforms["uAmp"], u.Amp)
	g.Uniform1f(t.Uniforms["uWave"], u.Wave)
	g.Uniform1f(t.Uniforms["uPhase"], u.Phase)
	g.Uniform1i(t.Uniforms["uStep"], int(u.Step))
	u.Mask.Set(MaskSetter(g, t), u.MaskThreshold)
	g.DrawArrays(Triangles, 0, 3)
	if !p.TopFirst {
		return p.mixed.tex
	}
	p.copyDraw(&p.turned, p.mixed.tex)
	return p.turned.tex
}

// MaskSetter sets a mask's uniforms on program pr.
func MaskSetter(g GL, pr *Program) scenemask.UniformSetter {
	return scenemask.UniformSetter{
		Int: func(name string, v int32) {
			if l, ok := pr.Uniforms[name]; ok {
				g.Uniform1i(l, int(v))
			}
		},
		Float: func(name string, v float32) {
			if l, ok := pr.Uniforms[name]; ok {
				g.Uniform1f(l, v)
			}
		},
		Float2: func(name string, a, b float32) {
			if l, ok := pr.Uniforms[name]; ok {
				g.Uniform2f(l, a, b)
			}
		},
	}
}
