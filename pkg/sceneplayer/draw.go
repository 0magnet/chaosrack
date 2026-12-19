package sceneplayer

import (
	"image"

	"github.com/0magnet/chaosrack/pkg/framegl"
	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
	"github.com/0magnet/chaosrack/pkg/scenekit"
	"github.com/0magnet/chaosrack/pkg/scenemask"
)

// The picture's passes on the GPU, in the order render draws them and
// with the page's shaders (pkg/linedraw's Layer*, Effects* and
// Transition*): each layer's model drawn by its own framegl into a
// texture the canvas's size and laid on the scene's background by its
// blend, fade and mask, then the effects, feedback and mirror in one pass
// and bloom after it, then the transition over the picture held from
// before the switch, and last the picture onto the canvas. Every texture
// keeps GL's way up, row 0 the bottom, as the canvas does, which is how
// the page's passes read it.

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

// columnsFragment copies a picture pixel for pixel into the viewport it
// is drawn over, for the slit scan's columns.
const columnsFragment = `#version 300 es
precision highp float;
uniform sampler2D uFrame;
out vec4 fragColor;
void main() { fragColor = vec4(texelFetch(uFrame, ivec2(gl_FragCoord.xy), 0).rgb, 1.0); }
`

// drawTarget is a texture drawn into through its framebuffer.
type drawTarget struct{ tex, fb any }

// layerFrame is one layer of a frame to draw: the model's frame and how
// it lies on the layers below, as scenekit.Layer says.
type layerFrame struct {
	f     *sceneframe.Frame
	alpha float32 // 1 less the layer's Fade
	blend string
	mask  *scenekit.Mask
	image *scenemask.Image // the mask's image, for an image mask
}

// drawer is the player's GL objects.
type drawer struct {
	gl     GL
	models []*framegl.Drawer // each layer's model frame
	size   image.Point
	empty  any // a vertex array with nothing in it, for the quad

	copyPass, columns, layerPass, composite, bright, blur, add, transition framegl.Program

	layer, pic, bloom, mix, held, scan drawTarget
	fx                                 [2]drawTarget
	fxCur                              int
	fxKept                             bool
	glow                               [2]drawTarget
	glowSize                           image.Point
	// last is the texture shown last frame, which a transition starting
	// holds.
	last any
	// scanned is how many columns from the left the slit scan holds.
	scanned int
	// images are the mask images' textures, and blank one for none.
	images map[*scenemask.Image]any
	blank  any
}

// init compiles the programs.
func (d *drawer) init() error {
	if d.empty != nil {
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
	link(&d.columns, columnsFragment, []string{"uFrame"})
	link(&d.layerPass, linedraw.LayerFragment, linedraw.LayerSamplers, linedraw.LayerUniformNames...)
	link(&d.composite, linedraw.EffectsCompositeFragment, []string{"uScene", "uLast"}, "uRes", "uKeep", "uZoom", "uTurn", "uFold")
	link(&d.bright, linedraw.EffectsBrightFragment, []string{"uFrame"}, "uTexel")
	link(&d.blur, linedraw.EffectsBlurFragment, []string{"uGlow"}, "uStep")
	link(&d.add, linedraw.EffectsAddFragment, []string{"uGlow"}, "uStrength")
	link(&d.transition, linedraw.TransitionFragment, linedraw.TransitionSamplers, linedraw.TransitionUniformNames...)
	if err != nil {
		return err
	}
	d.images = map[*scenemask.Image]any{}
	d.blank = g.TextureNew()
	g.TextureAlloc(d.blank, 1, 1)
	g.TextureSubUpload(d.blank, 0, 0, 1, 1, []byte{0, 0, 0, 255})
	d.empty = g.VertexArrayNew()
	return nil
}

// model is layer i's model drawer, made when a scene first draws that
// many.
func (d *drawer) model(i int) (*framegl.Drawer, error) {
	for len(d.models) <= i {
		f, err := framegl.DrawerNew(d.gl)
		if err != nil {
			return nil, err
		}
		d.models = append(d.models, f)
	}
	return d.models[i], nil
}

// imageTexture is img's texture, uploaded the first time, or a blank one
// for nil.
func (d *drawer) imageTexture(img *scenemask.Image) any {
	if img == nil {
		return d.blank
	}
	if t, ok := d.images[img]; ok {
		return t
	}
	t := d.gl.TextureNew()
	d.gl.TextureAlloc(t, img.W, img.H)
	d.gl.TextureSubUpload(t, 0, 0, img.W, img.H, img.RGBA())
	d.gl.TextureLinear(t)
	d.images[img] = t
	return t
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
	for _, t := range []*drawTarget{&d.layer, &d.pic, &d.bloom, &d.mix, &d.held, &d.scan, &d.fx[0], &d.fx[1]} {
		d.targetSize(t, size.X, size.Y)
	}
	gw, gh := linedraw.EffectsGlowSize(size.X, size.Y)
	d.glowSize = image.Pt(gw, gh)
	for i := range d.glow {
		d.targetSize(&d.glow[i], gw, gh)
	}
	d.fxKept, d.last, d.scanned = false, nil, 0
	d.gl.FramebufferBind(d.held.fb)
	d.gl.Clear(0, 0, 0, 1)
}

// persistAdd keeps layer i's f's model persistence for the next frame
// drawn.
func (d *drawer) persistAdd(i int, f *sceneframe.Frame) {
	if m, err := d.model(i); err == nil {
		m.PersistAdd(f)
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

// maskSetter sets a program's mask uniforms.
func (d *drawer) maskSetter(pr *framegl.Program) scenemask.UniformSetter {
	g := d.gl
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

// frame draws one frame on a canvas size pixels: the layers on back with
// the effects fx, and the transition step over them, if one plays. hold
// keeps the picture shown last frame for a transition starting now.
func (d *drawer) frame(size image.Point, layers []layerFrame, back [3]float32, fx *scenekit.Effects, step *scene.TransitionStep, hold bool) error {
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

	g.FramebufferBind(d.pic.fb)
	g.Viewport(0, 0, w, h)
	g.Clear(back[0], back[1], back[2], 1)
	for i, ly := range layers {
		if ly.alpha <= 0 || ly.f == nil {
			continue
		}
		m, err := d.model(i)
		if err != nil {
			return err
		}
		m.TargetSet(d.layer.fb)
		m.Compose(size, image.Rectangle{Max: size}, ly.f, true)
		lp := &d.layerPass
		d.pass(lp, d.pic.fb, w, h, d.layer.tex, d.imageTexture(ly.image))
		src, dst, over := linedraw.LayerBlend(ly.blend)
		g.Uniform1f(lp.Uniforms["uAlpha"], ly.alpha)
		g.Uniform1i(lp.Uniforms["uOver"], intOf(over))
		g.Uniform1i(lp.Uniforms["uMasked"], intOf(ly.mask != nil))
		if ly.mask != nil {
			u := scenemask.UniformsOf(*ly.mask, w, h)
			u.Set(d.maskSetter(lp), scenemask.Threshold(ly.mask.Phase, u.Soft))
		}
		g.BlendFactorsSet(src, dst)
		d.quad()
		g.BlendAdd(false)
	}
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
		pic = d.transitionDraw(pic, w, h, *step, hold)
	}

	d.pass(&d.copyPass, nil, w, h, pic)
	d.quad()
	g.VertexArrayBind(nil)
	d.last = pic
	return nil
}

// transitionDraw lays step over pic, the new picture, and answers the
// texture it drew into. A slit scan first copies the columns its slit
// passed since the last frame; start begins a new scan.
func (d *drawer) transitionDraw(pic any, w, h int, step scene.TransitionStep, start bool) any {
	g := d.gl
	u := scene.TransitionUniforms(step, w, h)
	if u.Kind == linedraw.TransitionKindSlitscan {
		if start {
			d.scanned = 0
		}
		upTo := min(int(float64(u.Edge)+0.5), w)
		if upTo > d.scanned {
			d.pass(&d.columns, d.scan.fb, w, h, pic)
			g.Viewport(d.scanned, 0, upTo-d.scanned, h)
			d.quad()
			d.scanned = upTo
		}
	}
	var maskImage *scenemask.Image
	if u.Kind == linedraw.TransitionKindMask {
		maskImage = step.MaskImage
	}
	t := &d.transition
	d.pass(t, d.mix.fb, w, h, d.held.tex, pic, d.scan.tex, d.imageTexture(maskImage))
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
	u.Mask.Set(d.maskSetter(t), u.MaskThreshold)
	d.quad()
	return d.mix.tex
}

func intOf(b bool) int {
	if b {
		return 1
	}
	return 0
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
