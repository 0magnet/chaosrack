// Package shaderdraw draws a pkg/shader Program with WebGL 2 or GL ES 3:
// its passes, its buffers kept from frame to frame, and the rack's sound
// as textures. The page and the Gio window each give it a GL; the drawing
// is this package's, so the two draw a shader the same way.
package shaderdraw

import (
	"fmt"
	"image"

	"github.com/0magnet/chaosrack/pkg/shader"
)

// GL is the little of WebGL 2 or GL ES 3 a Drawer needs. Handles are the
// front end's own. Every texture is RGBA, filtered linearly and clamped.
type GL interface {
	// ProgramNew compiles fragment with VertexShader and links them, or
	// gives the compiler's log.
	ProgramNew(fragment string) (prog any, log string, ok bool)
	ProgramDelete(prog any)
	ProgramUse(prog any)
	// UniformLocation is a uniform's location, false where the program
	// has none by that name.
	UniformLocation(prog any, name string) (any, bool)
	Uniform1f(loc any, v float32)
	Uniform1i(loc any, v int)
	Uniform2f(loc any, a, b float32)
	Uniform3f(loc any, a, b, c float32)
	Uniform4f(loc any, a, b, c, d float32)
	// TextureNew is a w by h texture, with 16 bit float channels if float
	// is set and the GPU can draw into them.
	TextureNew(w, h int, float bool) any
	TextureUpload(t any, w, h int, rgba []byte)
	TextureDelete(t any)
	TextureBind(unit int, t any)
	// FramebufferNew is a framebuffer drawing into t, nil if it cannot.
	FramebufferNew(t any) any
	FramebufferDelete(fb any)
	// DrawInto binds fb, nil for the output the caller drew into, and
	// sets the viewport to w by h.
	DrawInto(fb any, w, h int)
	Clear()
	// Fullscreen draws one triangle over the viewport.
	Fullscreen()
	// FloatTargets reports whether float textures can be drawn into.
	FloatTargets() bool
}

// VertexShader draws one triangle over the viewport from gl_VertexID alone,
// so a pass needs no vertex buffer. vUV is 0 to 1 across the viewport.
const VertexShader = `#version 300 es
out vec2 vUV;
void main() {
	vec2 p = vec2(float((gl_VertexID << 1) & 2), float(gl_VertexID & 2));
	vUV = p;
	gl_Position = vec4(p * 2.0 - 1.0, 0.0, 1.0);
}
`

// copyFragment shows the frame faded: rows flipped when flip is set, and
// its alpha kept when alpha is, for a buffer copied into another.
const copyFragment = `#version 300 es
precision highp float;
uniform sampler2D uFrame;
uniform vec2 uSize;
uniform float uFade;
uniform int uFlip;
uniform int uAlpha;
in vec2 vUV;
out vec4 fragColor;
void main() {
	vec2 uv = vUV;
	if (uFlip == 1) uv.y = 1.0 - uv.y;
	vec4 c = texture(uFrame, uv);
	fragColor = vec4(c.rgb * uFade, uAlpha == 1 ? c.a : 1.0);
}
`

// target is a texture and a framebuffer drawing into it.
type target struct {
	tex  any
	fb   any
	size image.Point
}

// buffer is a pass's target, two of them for reading last frame's while
// drawing this one's.
type buffer struct {
	spec  shader.Buffer
	t     [2]target
	cur   int // the one to read
	float bool
	fresh bool // not drawn yet: cleared before its first draw
}

// pass is a compiled pass and its uniform locations.
type pass struct {
	spec *shader.Pass
	prog any
	locs map[string]uniformLoc
}

type uniformLoc struct {
	loc any
	ok  bool
}

// Drawer draws a program. Make one on the GL context and use it there.
type Drawer struct {
	gl    GL
	prog  *shader.Program
	pass  []pass
	bufs  map[string]*buffer
	final [2]target
	cur   int
	copy  any
	cLocs map[string]uniformLoc
	black any

	snd sound
	cam cameraTexture

	// Camera, when set, is the camera as a texture of the front end's own
	// and its size, false while there is none: the page's video. Without
	// it, the frame given to CameraSet.
	Camera func() (tex any, size image.Point, ok bool)

	// Flip shows the frame upside down: for a front end whose texture
	// rows start at the top, as Gio's do.
	Flip bool
	// Notes say what the GPU made the rack change, such as float buffers
	// drawn as bytes.
	Notes []string
}

// New is a Drawer on gl, drawing nothing yet.
func New(gl GL) *Drawer { return &Drawer{gl: gl} }

// Program is the program drawn, nil for none.
func (d *Drawer) Program() *shader.Program { return d.prog }

// ProgramSet compiles p's passes and draws it from now on. A pass that
// does not compile is a *shader.CompileError in the file's lines, and
// the last program is kept.
func (d *Drawer) ProgramSet(p *shader.Program) error {
	if d.copy == nil {
		prog, log, ok := d.gl.ProgramNew(copyFragment)
		if !ok {
			return fmt.Errorf("the rack's copy pass does not compile: %s", log)
		}
		d.copy, d.cLocs = prog, map[string]uniformLoc{}
		d.black = d.gl.TextureNew(1, 1, false)
		d.gl.TextureUpload(d.black, 1, 1, []byte{0, 0, 0, 0})
	}
	var made []pass
	for i := range p.Passes {
		ps := &p.Passes[i]
		prog, log, ok := d.gl.ProgramNew(ps.Fragment)
		if !ok {
			for _, m := range made {
				d.gl.ProgramDelete(m.prog)
			}
			return &shader.CompileError{Pass: ps.Name, Log: ps.ErrorLines(log)}
		}
		made = append(made, pass{spec: ps, prog: prog, locs: map[string]uniformLoc{}})
	}
	d.release()
	d.prog, d.pass = p, made
	d.bufs = map[string]*buffer{}
	d.Notes = nil
	for _, b := range p.Buffers {
		fl := b.Float && d.gl.FloatTargets()
		if b.Float && !fl {
			d.Notes = append(d.Notes, "buffer "+b.Name+" asks for float channels, which this GPU cannot draw into: bytes")
		}
		d.bufs[b.Name] = &buffer{spec: b, float: fl, fresh: true}
	}
	return nil
}

// release deletes the program's GL objects.
func (d *Drawer) release() {
	for _, p := range d.pass {
		d.gl.ProgramDelete(p.prog)
	}
	for _, b := range d.bufs {
		for i := range b.t {
			d.targetDelete(&b.t[i])
		}
	}
	for i := range d.final {
		d.targetDelete(&d.final[i])
	}
	d.pass, d.bufs = nil, nil
}

// Close deletes everything the Drawer made.
func (d *Drawer) Close() {
	d.release()
	if d.copy != nil {
		d.gl.ProgramDelete(d.copy)
		d.gl.TextureDelete(d.black)
		d.copy = nil
	}
	d.snd.release(d.gl)
	d.cam.release(d.gl)
}

func (d *Drawer) targetDelete(t *target) {
	if t.fb != nil {
		d.gl.FramebufferDelete(t.fb)
	}
	if t.tex != nil {
		d.gl.TextureDelete(t.tex)
	}
	*t = target{}
}

// targetEnsure makes t size, reporting whether it was made anew.
func (d *Drawer) targetEnsure(t *target, size image.Point, float bool) (bool, error) {
	if t.tex != nil && t.size == size {
		return false, nil
	}
	d.targetDelete(t)
	t.tex = d.gl.TextureNew(size.X, size.Y, float)
	t.fb = d.gl.FramebufferNew(t.tex)
	t.size = size
	if t.fb == nil {
		return true, fmt.Errorf("cannot draw into a %dx%d texture", size.X, size.Y)
	}
	return true, nil
}

// Draw draws a frame of the program into out, nil for whatever the front
// end has bound, w by h, its colors times fade.
func (d *Drawer) Draw(f *shader.Frame, out any, w, h int, fade float64) error {
	if d.prog == nil || w <= 0 || h <= 0 {
		return nil
	}
	gl := d.gl
	d.snd.upload(gl, f.Sound)
	_, _, f.CameraOn = d.cameraOf()
	size := image.Pt(w, h)
	for i := range d.final {
		if fresh, err := d.targetEnsure(&d.final[i], size, false); err != nil {
			return err
		} else if fresh {
			gl.DrawInto(d.final[i].fb, w, h)
			gl.Clear()
		}
	}
	vars := map[string]float64{}
	for i, c := range d.prog.Controls {
		if c.Kind == shader.ControlFloat && i < len(f.Values) {
			vars[c.Name] = float64(f.Values[i].F[0])
		}
	}
	for _, b := range d.bufs {
		bw, bh, err := shader.BufferSize(b.spec, w, h, vars)
		if err != nil {
			return err
		}
		if err := d.bufferEnsure(b, image.Pt(bw, bh)); err != nil {
			return err
		}
	}
	next := 1 - d.cur
	for i := range d.pass {
		p := &d.pass[i]
		last := i == len(d.pass)-1
		var into *target
		var b *buffer
		if p.spec.Target != "" {
			b = d.bufs[p.spec.Target]
		}
		switch {
		case b != nil:
			into = &b.t[1-b.cur]
		case last:
			into = &d.final[next]
		default:
			continue
		}
		gl.DrawInto(into.fb, into.size.X, into.size.Y)
		if b != nil && !b.spec.Persistent {
			gl.Clear()
		}
		gl.ProgramUse(p.prog)
		d.uniforms(p, f, into.size)
		gl.Fullscreen()
		if b != nil {
			b.cur = 1 - b.cur
			if last {
				d.copyDraw(b.t[b.cur].tex, d.final[next].fb, size, 1, false, false)
			}
		}
	}
	d.cur = next
	gl.DrawInto(out, w, h)
	d.copyDraw(d.final[d.cur].tex, out, size, fade, d.Flip, false)
	return nil
}

// FrameCopy draws the frame Draw drew last into out, w by h, its colors
// times fade, without drawing a new one: a second place for the same
// frame, as a buffer that keeps its last frame must not be run twice.
func (d *Drawer) FrameCopy(out any, w, h int, fade float64) {
	if d.prog == nil || w <= 0 || h <= 0 || d.final[d.cur].tex == nil {
		return
	}
	d.copyDraw(d.final[d.cur].tex, out, image.Pt(w, h), fade, d.Flip, false)
}

// copyDraw draws tex into fb, faded, with its alpha where alpha is set.
func (d *Drawer) copyDraw(tex, fb any, size image.Point, fade float64, flip, alpha bool) {
	gl := d.gl
	gl.DrawInto(fb, size.X, size.Y)
	gl.ProgramUse(d.copy)
	gl.TextureBind(0, tex)
	set := func(name string, f func(loc any)) {
		if l := lookup(gl, d.copy, d.cLocs, name); l.ok {
			f(l.loc)
		}
	}
	set("uFrame", func(l any) { gl.Uniform1i(l, 0) })
	set("uSize", func(l any) { gl.Uniform2f(l, float32(size.X), float32(size.Y)) })
	set("uFade", func(l any) { gl.Uniform1f(l, float32(fade)) })
	flipI := 0
	if flip {
		flipI = 1
	}
	set("uFlip", func(l any) { gl.Uniform1i(l, flipI) })
	alphaI := 0
	if alpha {
		alphaI = 1
	}
	set("uAlpha", func(l any) { gl.Uniform1i(l, alphaI) })
	gl.Fullscreen()
}

func lookup(gl GL, prog any, locs map[string]uniformLoc, name string) uniformLoc {
	l, seen := locs[name]
	if !seen {
		loc, ok := gl.UniformLocation(prog, name)
		l = uniformLoc{loc, ok}
		locs[name] = l
	}
	return l
}

// uniforms sets pass p's uniforms and binds its textures, for a target of
// size.
func (d *Drawer) uniforms(p *pass, f *shader.Frame, size image.Point) {
	gl := d.gl
	at := func(name string) (any, bool) {
		l := lookup(gl, p.prog, p.locs, name)
		return l.loc, l.ok
	}
	f.FloatUniforms(func(name string, v float64) {
		if l, ok := at(name); ok {
			gl.Uniform1f(l, float32(v))
		}
	})
	if l, ok := at("rackFrame"); ok {
		gl.Uniform1i(l, f.Index)
	}
	if l, ok := at("rackPassIndex"); ok {
		gl.Uniform1i(l, p.spec.Index)
	}
	if l, ok := at("rackResolution"); ok {
		gl.Uniform2f(l, float32(size.X), float32(size.Y))
	}
	if l, ok := at("rackDate"); ok {
		gl.Uniform4f(l, float32(f.Date[0]), float32(f.Date[1]), float32(f.Date[2]), float32(f.Date[3]))
	}
	if l, ok := at("rackMouse"); ok {
		gl.Uniform4f(l, float32(f.Mouse[0]), float32(f.Mouse[1]), float32(f.Mouse[2]), float32(f.Mouse[3]))
	}
	sn, tr := f.BeatWaves()
	if l, ok := at("beatSin"); ok {
		gl.Uniform4f(l, sn[0], sn[1], sn[2], sn[3])
	}
	if l, ok := at("beatTri"); ok {
		gl.Uniform4f(l, tr[0], tr[1], tr[2], tr[3])
	}
	for i, c := range d.prog.Controls {
		l, ok := at(shader.UniformName(c.Name))
		if !ok {
			continue
		}
		v := c.DefaultValue()
		if i < len(f.Values) {
			v = f.Values[i]
		}
		switch c.Type {
		case "float":
			gl.Uniform1f(l, v.F[0])
			continue
		case "vec2":
			gl.Uniform2f(l, v.F[0], v.F[1])
			continue
		case "vec3":
			gl.Uniform3f(l, v.F[0], v.F[1], v.F[2])
			continue
		}
		switch c.Kind {
		case shader.ControlBool, shader.ControlEvent:
			b := 0
			if v.B {
				b = 1
			}
			gl.Uniform1i(l, b)
		case shader.ControlChoice:
			gl.Uniform1i(l, v.I)
		case shader.ControlColor:
			gl.Uniform4f(l, v.F[0], v.F[1], v.F[2], v.F[3])
		case shader.ControlPoint:
			gl.Uniform2f(l, v.F[0], v.F[1])
		default:
			gl.Uniform1f(l, v.F[0])
		}
	}
	for i, e := range d.prog.Extras {
		l, ok := at(shader.UniformName(e.Name))
		if !ok {
			continue
		}
		v := e.Default
		if i < len(f.Extras) {
			v = f.Extras[i]
		}
		switch e.Size {
		case 2:
			gl.Uniform2f(l, v[0], v[1])
		case 3:
			gl.Uniform3f(l, v[0], v[1], v[2])
		case 4:
			gl.Uniform4f(l, v[0], v[1], v[2], v[3])
		default:
			gl.Uniform1f(l, v[0])
		}
	}
	unit := 0
	bind := func(b shader.Binding) {
		l, ok := at(b.Uniform)
		if !ok {
			return
		}
		tex, sz := d.textureOf(b)
		gl.TextureBind(unit, tex)
		gl.Uniform1i(l, unit)
		if b.Channel >= 0 {
			if rl, ok := at(fmt.Sprintf("iChannelResolution[%d]", b.Channel)); ok {
				gl.Uniform3f(rl, float32(sz.X), float32(sz.Y), 1)
			}
		}
		unit++
	}
	for _, b := range shader.FixedBindings {
		bind(b)
	}
	for _, b := range p.spec.Bindings {
		bind(b)
	}
}

// textureOf is the texture b binds and its size.
func (d *Drawer) textureOf(b shader.Binding) (any, image.Point) {
	switch b.Texture {
	case shader.TextureBuffer:
		if buf := d.bufs[b.Buffer]; buf != nil && buf.t[buf.cur].tex != nil {
			return buf.t[buf.cur].tex, buf.t[buf.cur].size
		}
	case shader.TextureLastFrame:
		if t := d.final[d.cur]; t.tex != nil {
			return t.tex, t.size
		}
	case shader.TextureCamera:
		if t, sz, ok := d.cameraOf(); ok {
			return t, sz
		}
		if b.Fallback != shader.TextureCamera {
			return d.textureOf(shader.Binding{Texture: b.Fallback})
		}
	default:
		if t, sz := d.snd.texture(b.Texture); t != nil {
			return t, sz
		}
	}
	return d.black, image.Pt(1, 1)
}

// bufferEnsure makes b's targets size. A persistent buffer that had
// another size, as when the window is resized, keeps what it held,
// stretched to the new size, so a feedback or a scrolling history goes on.
func (d *Drawer) bufferEnsure(b *buffer, size image.Point) error {
	old := b.t[b.cur]
	keep := b.spec.Persistent && old.tex != nil && old.size != size
	if keep {
		b.t[b.cur] = target{} // kept until it is copied
	}
	for i := range b.t {
		fresh, err := d.targetEnsure(&b.t[i], size, b.float)
		if err != nil {
			return err
		}
		if !fresh {
			continue
		}
		if keep {
			d.copyDraw(old.tex, b.t[i].fb, size, 1, false, true)
		} else {
			d.gl.DrawInto(b.t[i].fb, size.X, size.Y)
			d.gl.Clear()
		}
	}
	if keep {
		d.targetDelete(&old)
	}
	return nil
}

// SkinSide is the side of the square frame SKIN wears for a view w by h:
// its short side, kept between 256 and 1024 pixels, so a cube's face shows
// the whole frame unstretched.
func SkinSide(w, h int) int { return min(max(min(w, h), 256), 1024) }

// FeedbackClear blackens every buffer the Drawer keeps from frame to frame,
// its persistent passes and the frames it fades from, so a new picture does
// not start on the last one's.
func (d *Drawer) FeedbackClear() {
	for _, b := range d.bufs {
		for i := range b.t {
			if b.t[i].fb != nil {
				d.gl.DrawInto(b.t[i].fb, b.t[i].size.X, b.t[i].size.Y)
				d.gl.Clear()
			}
		}
	}
	for i := range d.final {
		if d.final[i].fb != nil {
			d.gl.DrawInto(d.final[i].fb, d.final[i].size.X, d.final[i].size.Y)
			d.gl.Clear()
		}
	}
}
