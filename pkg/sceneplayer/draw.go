package sceneplayer

import (
	"image"

	"github.com/0magnet/chaosrack/pkg/framegl"
	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// The picture's passes on the GPU, in the order render draws them and
// with the page's shaders (pkg/linedraw's Effects* and Transition*): the
// model's frame drawn by framegl into a texture the canvas's size, then
// the effects, feedback and mirror in one pass and bloom after it, then
// the transition over the picture held from before the switch, and last
// the picture onto the canvas. Every texture keeps GL's way up, row 0 the
// bottom, as the canvas does, which is how the page's passes read it.

// quadVertex is one triangle over the whole target, with its texture
// coordinates, 0 to 1 over the target.
const quadVertex = `#version 300 es
out vec2 vUV;
void main() {
	vec2 p = vec2(float((gl_VertexID << 1) & 2), float(gl_VertexID & 2));
	vUV = p;
	gl_Position = vec4(p * 2.0 - 1.0, 0.0, 1.0);
}
`

// copyFragment is a picture as it is.
const copyFragment = `#version 300 es
precision highp float;
uniform sampler2D uFrame;
in vec2 vUV;
out vec4 fragColor;
void main() { fragColor = vec4(texture(uFrame, vUV).rgb, 1.0); }
`

// drawTarget is a texture drawn into through its framebuffer.
type drawTarget struct{ tex, fb any }

// drawer is the player's GL objects.
type drawer struct {
	gl    GL
	model *framegl.Drawer // the model's frame
	size  image.Point
	empty any // a vertex array with nothing in it, for the quad

	copyPass, composite, bright, blur, add, transition framegl.Program

	pic, bloom, mix, held drawTarget
	fx                    [2]drawTarget
	fxCur                 int
	fxKept                bool
	glow                  [2]drawTarget
	glowSize              image.Point
	// last is the texture shown last frame, which a transition starting
	// holds.
	last any
}

// init compiles the programs.
func (d *drawer) init() error {
	if d.model != nil {
		return nil
	}
	g := d.gl
	var err error
	link := func(dst *framegl.Program, fragment string, samplers []string, uniforms ...string) {
		if err == nil {
			*dst, err = framegl.ProgramNew(g, quadVertex, fragment, samplers, uniforms)
		}
	}
	link(&d.copyPass, copyFragment, []string{"uFrame"})
	link(&d.composite, linedraw.EffectsCompositeFragment, []string{"uScene", "uLast"}, "uRes", "uKeep", "uZoom", "uTurn", "uFold")
	link(&d.bright, linedraw.EffectsBrightFragment, []string{"uFrame"}, "uTexel")
	link(&d.blur, linedraw.EffectsBlurFragment, []string{"uGlow"}, "uStep")
	link(&d.add, linedraw.EffectsAddFragment, []string{"uGlow"}, "uStrength")
	link(&d.transition, linedraw.TransitionFragment, []string{"uOld", "uNew"}, "uKind", "uMix", "uColor", "uZoom", "uRes", "uDir", "uEdge", "uSoft")
	if err != nil {
		return err
	}
	f, err := framegl.DrawerNew(g)
	if err != nil {
		return err
	}
	d.model, d.empty = f, g.VertexArrayNew()
	return nil
}

// targetSize makes t w by h, sampled linearly.
func (d *drawer) targetSize(t *drawTarget, w, h int) {
	g := d.gl
	if t.tex == nil {
		t.tex = g.TextureNew()
		g.TextureAlloc(t.tex, w, h)
		g.TextureLinear(t.tex)
		t.fb = g.FramebufferNew(t.tex)
		return
	}
	g.TextureAlloc(t.tex, w, h)
	g.TextureLinear(t.tex)
}

// resize fits the targets to a canvas size pixels. A new size has no
// last frame to keep or hold.
func (d *drawer) resize(size image.Point) {
	if size == d.size {
		return
	}
	d.size = size
	for _, t := range []*drawTarget{&d.pic, &d.bloom, &d.mix, &d.held, &d.fx[0], &d.fx[1]} {
		d.targetSize(t, size.X, size.Y)
	}
	gw, gh := linedraw.EffectsGlowSize(size.X, size.Y)
	d.glowSize = image.Pt(gw, gh)
	for i := range d.glow {
		d.targetSize(&d.glow[i], gw, gh)
	}
	d.fxKept, d.last = false, nil
	d.gl.FramebufferBind(d.held.fb)
	d.gl.Clear(0, 0, 0, 1)
}

// persistAdd keeps f's model persistence for the next frame drawn.
func (d *drawer) persistAdd(f *sceneframe.Frame) {
	if d.model != nil {
		d.model.PersistAdd(f)
	}
}

// pass draws program pr into target fb over a w by h viewport, with
// textures bound to its samplers' units in order.
func (d *drawer) pass(pr *framegl.Program, fb any, w, h int, textures ...any) {
	g := d.gl
	g.FramebufferBind(fb)
	g.Viewport(0, 0, w, h)
	g.ProgramUse(pr.Prog)
	for unit, t := range textures {
		g.TextureBind(unit, t)
	}
	g.VertexArrayBind(d.empty)
}

func (d *drawer) quad() { d.gl.DrawArrays(framegl.Triangles, 0, 3) }

// frame draws one frame on a canvas size pixels: f with the effects fx,
// and the transition step over it, if one plays. hold keeps the picture
// shown last frame for a transition starting now.
func (d *drawer) frame(size image.Point, f *sceneframe.Frame, fx *scenekit.Effects, step *scene.TransitionStep, hold bool) error {
	if err := d.init(); err != nil {
		return err
	}
	g := d.gl
	w, h := size.X, size.Y
	d.resize(size)
	if hold && d.last != nil {
		d.pass(&d.copyPass, d.held.fb, w, h, d.last)
		d.quad()
	}

	d.model.TargetSet(d.pic.fb)
	d.model.Compose(size, image.Rectangle{Max: size}, f, true)
	g.BlendAdd(false)
	pic := d.pic.tex

	if fx != nil && (fx.Feedback > 0 || fx.Mirror != "") {
		next := 1 - d.fxCur
		c := &d.composite
		d.pass(c, d.fx[next].fb, w, h, pic, d.fx[d.fxCur].tex)
		m := fx.Mirror
		cu := linedraw.EffectsCompositeOf(fx.Feedback, fx.Zoom, fx.Turn,
			m == scenekit.MirrorX || m == scenekit.MirrorXY, m == scenekit.MirrorY || m == scenekit.MirrorXY, d.fxKept)
		g.Uniform1f(c.Uniforms["uKeep"], cu.Keep)
		g.Uniform1f(c.Uniforms["uZoom"], cu.Zoom)
		g.Uniform1f(c.Uniforms["uTurn"], cu.Turn)
		g.Uniform2f(c.Uniforms["uFold"], cu.Fold[0], cu.Fold[1])
		g.Uniform2f(c.Uniforms["uRes"], float32(w), float32(h))
		d.quad()
		pic, d.fxCur = d.fx[next].tex, next
		d.fxKept = fx.Feedback > 0
	} else {
		d.fxKept = false
	}
	if fx != nil && fx.Bloom > 0 {
		d.glowDraw(pic, w, h, float32(fx.Bloom))
		pic = d.bloom.tex
	}

	if step != nil {
		t := &d.transition
		d.pass(t, d.mix.fb, w, h, d.held.tex, pic)
		u := scene.TransitionUniforms(*step, w, h)
		g.Uniform1i(t.Uniforms["uKind"], int(u.Kind))
		g.Uniform1f(t.Uniforms["uMix"], u.Mix)
		g.Uniform3f(t.Uniforms["uColor"], u.Color[0], u.Color[1], u.Color[2])
		g.Uniform1f(t.Uniforms["uZoom"], u.Zoom)
		g.Uniform2f(t.Uniforms["uRes"], float32(w), float32(h))
		g.Uniform2f(t.Uniforms["uDir"], u.Dir[0], u.Dir[1])
		g.Uniform1f(t.Uniforms["uEdge"], u.Edge)
		g.Uniform1f(t.Uniforms["uSoft"], u.Soft)
		d.quad()
		pic = d.mix.tex
	}

	d.pass(&d.copyPass, nil, w, h, pic)
	d.quad()
	g.VertexArrayBind(nil)
	d.last = pic
	return nil
}

// glowDraw draws pic with its bloom added into d.bloom: the bright part
// at a quarter of the size, blurred each way, added at strength.
func (d *drawer) glowDraw(pic any, w, h int, strength float32) {
	g := d.gl
	gw, gh := d.glowSize.X, d.glowSize.Y
	d.pass(&d.bright, d.glow[0].fb, gw, gh, pic)
	g.Uniform2f(d.bright.Uniforms["uTexel"], 1/float32(w), 1/float32(h))
	d.quad()
	for range linedraw.EffectsBlurRounds {
		for i, step := range [2][2]float32{{1 / float32(gw), 0}, {0, 1 / float32(gh)}} {
			d.pass(&d.blur, d.glow[1-i].fb, gw, gh, d.glow[i].tex)
			g.Uniform2f(d.blur.Uniforms["uStep"], step[0], step[1])
			d.quad()
		}
	}
	d.pass(&d.copyPass, d.bloom.fb, w, h, pic)
	d.quad()
	d.pass(&d.add, d.bloom.fb, w, h, d.glow[0].tex)
	g.Uniform1f(d.add.Uniforms["uStrength"], strength)
	g.BlendAdd(true)
	d.quad()
	g.BlendAdd(false)
}
