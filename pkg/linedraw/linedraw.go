// Package linedraw draws the model's lines with WebGL 2 or GL ES 3: the
// page's trace shader (VertexShader, FragmentShader), its uniforms as Go
// data (Uniforms), and a ring of lines kept in the model's own coordinates
// that fade with age (Ring, model persistence). The passes a line is drawn
// in are here too (passes.go): its width, the XY beam's halo, the
// phosphor's color and afterglow, the XY's GLOW, and a scene's frame
// effects (effects.go). The page and the Gio window each give it a GL, so
// the two pose, color, widen and fade a line the same way.
package linedraw

import (
	"fmt"

	"github.com/0magnet/chaosrack/pkg/colormap"
)

// Mode is how vertices are joined, by the GL enum both WebGL 2 and GL ES 3
// give it.
type Mode int

// The draw modes.
const (
	Points    Mode = 0x0000
	Lines     Mode = 0x0001
	LineStrip Mode = 0x0003
)

// GL is the little of WebGL 2 or GL ES 3 a Drawer needs. Handles are the
// front end's own.
type GL interface {
	// ProgramNew compiles and links vertex and fragment, or gives the log.
	ProgramNew(vertex, fragment string) (prog any, log string, ok bool)
	ProgramDelete(prog any)
	ProgramUse(prog any)
	// UniformLocation is a uniform's location, false where the program
	// has none by that name.
	UniformLocation(prog any, name string) (any, bool)
	Uniform1f(loc any, v float32)
	Uniform1i(loc any, v int)
	Uniform3f(loc any, a, b, c float32)
	// UniformMatrix4 sets a mat4, column-major.
	UniformMatrix4(loc any, m *[16]float32)
	BufferNew() any
	BufferDelete(b any)
	// ArrayData binds b as the array buffer and fills it with v.
	ArrayData(b any, v []float32)
	// ArrayAlloc binds b as the array buffer and makes it floats long.
	ArrayAlloc(b any, floats int)
	// ArraySubData binds b as the array buffer and writes v at offset floats.
	ArraySubData(b any, offset int, v []float32)
	// IndexData binds b as the bound vertex array's index buffer and fills it.
	IndexData(b any, idx []uint16)
	VertexArrayNew() any
	VertexArrayDelete(va any)
	// VertexArrayBind binds va, nil for none.
	VertexArrayBind(va any)
	// AttribFloats reads attribute loc from the bound array buffer: size
	// floats, every stride floats, from offset floats.
	AttribFloats(loc, size, stride, offset int)
	DrawArrays(mode Mode, first, count int)
	DrawElements(mode Mode, count int)
	TextureNew() any
	TextureDelete(t any)
	// TextureUpload fills t, w by h RGBA bytes, filtered linearly and clamped.
	TextureUpload(t any, w, h int, rgba []byte)
	TextureBind(unit int, t any)
	// BlendAdd adds what is drawn to what is there when on, and
	// overwrites it when off.
	BlendAdd(on bool)
}

// PaletteUnit is the texture unit the colormap is bound to, as the page's.
const PaletteUnit = 1

// CameraUnit is the texture unit the camera is bound to for CameraSource,
// as the page's.
const CameraUnit = 3

// CameraSource is the gradient source that colors a line by the camera
// (docs/camera.md): Uniforms.CameraMap says where each point reads it.
const CameraSource = 14

// MaskSource is the one that draws only where the lines are, for a picture to show there.
const MaskSource = 18

// OwnColorSource is the gradient source that has each vertex in its own color, given in
// place of its trail: red, green and blue, 0 to 255 each, as one number of 24 bits.
const OwnColorSource = 16

// OwnColorDot is how many times as wide a point of OwnColorSource is as another.
const OwnColorDot = 2

// Uniforms are what the shaders are told for a draw: the pose, the
// gradient, the dashes and points, the split plane, and persistence.
type Uniforms struct {
	// P, V and M are the projection, the camera and the model's pose,
	// column-major: a vertex lands at P·V·M·position.
	P, V, M [16]float32
	// The gradient (rasterview.Gradient, the page's style): what t
	// follows, the palette, its colors and the extents t is measured over.
	Source, Colors     int
	Reverse            bool
	Base, Mid, Top     [3]float32
	Min, Max           [3]float32
	Freq, Phase, Shift float32
	// Drift is how far the palette has turned with time, in crossings
	// (colormap.DriftStep).
	Drift                float32
	TrailHead            float32
	DashDuty, DashCount  float32
	SplitZ               float32
	SplitSide            int
	PointSize            float32
	DepthCue, DepthReach float32
	// Now, Life and Gain fade a persisted line (Ring): Life 0 draws it
	// at full strength.
	Now, Life, Gain float32
	// CameraMap and CameraShift are where CameraSource reads the camera:
	// at p times CameraMap's x and y plus CameraShift's, p the place on
	// the screen in pixels while CameraMap's z is 0, or the point's own x
	// and y while it is 1.
	CameraMap, CameraShift [3]float32
	// BackNegative inverts the colors of the half that is turned away.
	BackNegative bool
}

// UniformsDefault are the page's own at setup: a two-color gradient along
// Z over -1 to 1, solid lines, 2 pixel points, identity matrices.
func UniformsDefault() Uniforms {
	u := Uniforms{
		P: Identity(), V: Identity(), M: Identity(),
		Source: 2, Colors: 2,
		Base: [3]float32{1, 0, 0}, Mid: [3]float32{0, 1, 0}, Top: [3]float32{0, 0, 1},
		Min: [3]float32{-1, -1, -1}, Max: [3]float32{1, 1, 1},
		Freq: 1, DashDuty: 1, DashCount: 1, PointSize: 2, DepthReach: 1, Gain: 1,
	}
	return u
}

// uniformNames are every uniform Uniforms sets, in uniformsSet's order.
var uniformNames = []string{
	"Pmatrix", "Vmatrix", "Mmatrix",
	"uGradientSource", "uGradientColors", "uGradientReverse",
	"uBaseColor", "uMidColor", "uTopColor",
	"uMinX", "uMaxX", "uMinY", "uMaxY", "uMinZ", "uMaxZ",
	"uGradientFreq", "uGradientPhase", "uPaletteShift", "uPaletteDrift", "uTrailHead",
	"uDashDuty", "uDashCount", "uSplitZ", "uSplitSide",
	"uPointSize", "uDepthCue", "uDepthExtent",
	"uNow", "uLife", "uGain", "uPalette", "uCamera", "uCameraMap", "uCameraShift", "uBackNegative",
}

// Drawer draws lines with the page's shaders. Make one on the GL context
// and use it there.
type Drawer struct {
	gl      GL
	prog    any
	locs    map[string]any
	va      any
	vbuf    any
	ibuf    any
	staging []float32
	palette any
	palIdx  int
}

// New is a Drawer on gl, with nothing made yet.
func New(gl GL) *Drawer { return &Drawer{gl: gl, palIdx: -1} }

// Init compiles the shaders, once.
func (d *Drawer) Init() error {
	if d.prog != nil {
		return nil
	}
	prog, log, ok := d.gl.ProgramNew(VertexShader, FragmentShader)
	if !ok {
		return fmt.Errorf("the line shader does not compile: %s", log)
	}
	d.prog = prog
	d.locs = map[string]any{}
	for _, n := range uniformNames {
		if l, ok := d.gl.UniformLocation(prog, n); ok {
			d.locs[n] = l
		}
	}
	d.va = d.gl.VertexArrayNew()
	d.vbuf = d.gl.BufferNew()
	d.ibuf = d.gl.BufferNew()
	return nil
}

// Program is the linked program, nil before Init.
func (d *Drawer) Program() any { return d.prog }

// Close deletes what the Drawer made.
func (d *Drawer) Close() {
	if d.prog == nil {
		return
	}
	d.gl.ProgramDelete(d.prog)
	d.gl.VertexArrayDelete(d.va)
	d.gl.BufferDelete(d.vbuf)
	d.gl.BufferDelete(d.ibuf)
	if d.palette != nil {
		d.gl.TextureDelete(d.palette)
	}
	*d = Drawer{gl: d.gl, palIdx: -1}
}

// UniformsSet uses the program and sets u on it, binding the colormap
// u.Colors names.
func (d *Drawer) UniformsSet(u *Uniforms) {
	g := d.gl
	g.ProgramUse(d.prog)
	set1f := func(n string, v float32) {
		if l, ok := d.locs[n]; ok {
			g.Uniform1f(l, v)
		}
	}
	set1i := func(n string, v int) {
		if l, ok := d.locs[n]; ok {
			g.Uniform1i(l, v)
		}
	}
	set3f := func(n string, v [3]float32) {
		if l, ok := d.locs[n]; ok {
			g.Uniform3f(l, v[0], v[1], v[2])
		}
	}
	for n, m := range map[string]*[16]float32{"Pmatrix": &u.P, "Vmatrix": &u.V, "Mmatrix": &u.M} {
		if l, ok := d.locs[n]; ok {
			g.UniformMatrix4(l, m)
		}
	}
	colors := u.Colors
	if colors >= colormap.First && !d.paletteBind(colors) {
		colors = 2 // as the page falls back when the colormap cannot be built
	}
	set1i("uGradientSource", u.Source)
	set1i("uGradientColors", colors)
	set1i("uGradientReverse", boolInt(u.Reverse))
	set3f("uBaseColor", u.Base)
	set3f("uMidColor", u.Mid)
	set3f("uTopColor", u.Top)
	set1f("uMinX", u.Min[0])
	set1f("uMaxX", u.Max[0])
	set1f("uMinY", u.Min[1])
	set1f("uMaxY", u.Max[1])
	set1f("uMinZ", u.Min[2])
	set1f("uMaxZ", u.Max[2])
	set1f("uGradientFreq", u.Freq)
	set1f("uGradientPhase", u.Phase)
	set1f("uPaletteShift", u.Shift)
	set1f("uPaletteDrift", u.Drift)
	set1f("uTrailHead", u.TrailHead)
	set1f("uDashDuty", u.DashDuty)
	set1f("uDashCount", u.DashCount)
	set1f("uSplitZ", u.SplitZ)
	set1i("uSplitSide", u.SplitSide)
	set1f("uPointSize", u.PointSize)
	set1f("uDepthCue", u.DepthCue)
	set1f("uDepthExtent", u.DepthReach)
	set1f("uNow", u.Now)
	set1f("uLife", u.Life)
	set1f("uGain", u.Gain)
	set1i("uPalette", PaletteUnit)
	set1i("uCamera", CameraUnit)
	set3f("uCameraMap", u.CameraMap)
	set3f("uCameraShift", u.CameraShift)
	set1i("uBackNegative", boolInt(u.BackNegative))
}

// paletteBind binds the colormap for gradientColors, building its texture
// when it changes, and reports whether there is one.
func (d *Drawer) paletteBind(gradientColors int) bool {
	idx, ok := colormap.Index(gradientColors)
	if !ok {
		return false
	}
	if d.palette == nil {
		d.palette = d.gl.TextureNew()
	}
	if d.palIdx != idx {
		px := make([]byte, colormap.Texels*4)
		colormap.Fill(px, idx)
		d.gl.TextureUpload(d.palette, colormap.Texels, 1, px)
		d.palIdx = idx
	}
	d.gl.TextureBind(PaletteUnit, d.palette)
	return true
}

// Mesh is a figure to draw: vertices in the model's coordinates, each with
// its place along the trail, joined in pairs by Indices, or each a point.
type Mesh struct {
	// Vertices are x, y, z, Stride floats a vertex (3 when 0); with 4 or
	// more and no Ages, the fourth is the place along the trail.
	Vertices []float32
	// Ages are each vertex's place along the trail, 0 to 1; none, and a
	// vertex's place is its order.
	Ages []float32
	// Lights is how bright the beam is at each vertex, 1 as a trace is; none,
	// and every one is.
	Lights []float32
	// Dwells is a trail's dwell at each vertex (StepDwells); none, and it is 1. Lights
	// are used where there are both.
	Dwells []float32
	// Indices are pairs of vertices, a line each. With none, vertices
	// Points[0] up to Points[1] are each drawn as a point, or joined in
	// order when Strip is set.
	Indices []uint16
	Points  [2]int
	Strip   bool
	Stride  int
}

func (m *Mesh) stride() int {
	if m.Stride < 3 {
		return 3
	}
	return m.Stride
}

// MeshVertex is how many floats a vertex of a mesh takes on the GPU:
// position, trail place, dwell and birth, as the attributes are laid out.
const MeshVertex = 6

// MeshDraw draws m with the uniforms last set.
func (d *Drawer) MeshDraw(m *Mesh) {
	d.staging, _ = SegmentsAppend(d.staging[:0], &Mesh{Vertices: m.Vertices, Ages: m.Ages, Lights: m.Lights, Dwells: m.Dwells, Stride: m.Stride, Points: [2]int{0, len(m.Vertices) / m.stride()}}, Identity(), 0, 0, len(m.Vertices))
	if len(d.staging) == 0 {
		return
	}
	n := len(d.staging) / MeshVertex
	g := d.gl
	g.VertexArrayBind(d.va)
	g.ArrayData(d.vbuf, d.staging)
	meshAttribs(g)
	switch {
	case len(m.Indices) >= 2:
		g.IndexData(d.ibuf, m.Indices)
		g.DrawElements(Lines, len(m.Indices)/2*2)
	case m.Indices == nil && m.Strip:
		lo, hi := max(m.Points[0], 0), min(m.Points[1], n)
		if hi-lo >= 2 {
			g.DrawArrays(LineStrip, lo, hi-lo)
		}
	case m.Indices == nil:
		lo, hi := max(m.Points[0], 0), min(m.Points[1], n)
		if hi > lo {
			g.DrawArrays(Points, lo, hi-lo)
		}
	}
	g.VertexArrayBind(nil)
}

// meshAttribs points the attributes at a buffer of MeshVertex floats.
func meshAttribs(g GL) {
	g.AttribFloats(AttribPosition, 3, MeshVertex, 0)
	g.AttribFloats(AttribTrailT, 1, MeshVertex, 3)
	g.AttribFloats(AttribDwell, 1, MeshVertex, 4)
	g.AttribFloats(AttribBirth, 1, MeshVertex, 5)
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// UniformLocation is the program's uniform called name, false where it
// has none: for a front end that sets one of its own uniforms the
// Drawer's program also reads, such as the page's audio table.
func (d *Drawer) UniformLocation(name string) (any, bool) {
	if l, ok := d.locs[name]; ok {
		return l, true
	}
	if d.prog == nil {
		return nil, false
	}
	return d.gl.UniformLocation(d.prog, name)
}
