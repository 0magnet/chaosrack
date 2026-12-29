//go:build js && wasm && !canvasonly

package attractor

import (
	"image"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/beampath"
	"github.com/0magnet/chaosrack/pkg/glctx"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// The sound's surfaces (soundsurface.go) on the page: reading the tap, and
// drawing the triangles through the skins' own pipeline.

// surfaceMode is one such model, its place in the tap, its knobs and its
// buffers.
type surfaceMode struct {
	key    string
	figure SoundSurface // made when it is first drawn
	knobs  map[string]*float32
	cursor int
	buf    [4][]float32
	last   float64 // when the last frame was, in milliseconds
	reach  float64 // what the camera is fitted to, 0 to fit it

	path    beampath.Path // the beam's, for a BeamFigure
	strikes int           // the keys struck it was told of (strikeLog)
	layer   bool          // a layer of the looper's, which hears no keys but its own
	cell    bool          // a Grid cell's own, which is framed and told of the sound there

	mesh, vBuf, iBuf js.Value
	*surfaceTexture  // the one of the place that is drawn
	textures         map[int]*surfaceTexture

	// The palette of a surface with no picture of its own, and its picture.
	gradient       rasterview.Gradient
	gradientPic    *image.RGBA
	gradientChange int

	// The Painting in the texture, and as it was painted when.
	painting        *rasterview.Painting
	paintingPainted int
}

// surfaceTexture is a texture and what is in it.
type surfaceTexture struct {
	texture   js.Value
	bytes     js.Value // the picture on its way there
	size      image.Point
	picChange int
}

// surfaceModes are the models drawn this way.
var surfaceModes = func() map[string]*surfaceMode {
	out := map[string]*surfaceMode{}
	for _, key := range SoundFigures {
		if key == modelQuad.Key || key == modelCoupledPair.Key {
			continue // drawn by their own (quad_js.go, coupledpair_js.go)
		}
		m := ModelOf(key)
		s := &surfaceMode{key: m.Key, knobs: map[string]*float32{}, cursor: tapUnjoined}
		for _, k := range m.Knobs {
			v := k.Def
			s.knobs[k.ID] = &v
		}
		out[m.Key] = s
	}
	return out
}()

// surfaceKnob is where model key's knob id is kept.
func surfaceKnob(key, id string) *float32 { return surfaceModes[key].knobs[id] }

// beamed reports whether the model is drawn by the beam, as its knobs stand.
func (s *surfaceMode) beamed() bool {
	s.ready()
	b, ok := s.figure.(BeamFigure)
	return ok && b.beamed()
}

// ready makes the figure, if there is none yet, and sets it to the knobs.
func (s *surfaceMode) ready() {
	if s.figure == nil {
		s.figure, _ = NewSoundFigure(s.key).(SoundSurface)
		s.strikes = keys.strikes.Count()
		for c := range s.buf {
			s.buf[c] = make([]float32, 4096)
		}
	}
	for id, v := range s.knobs {
		s.figure.Set(id, *v)
	}
}

// draw is the model's frame.
func (s *surfaceMode) draw() {
	s.ready()
	for tap.ready() {
		n := tap.readFour(&s.cursor, s.buf)
		if n <= 0 {
			break
		}
		var fresh [4][]float32
		for c := range fresh {
			fresh[c] = s.buf[c][:n]
		}
		s.figure.Hear(fresh, takensSourceRate())
		if n < len(s.buf[0]) {
			break
		}
	}
	// No time at all for a second drawing of the same frame, a grid cell's.
	dt := max(frameNowMs-s.last, 0) / 1000
	s.last = frameNowMs
	if run.paused {
		dt = 0
	}
	if b, ok := s.figure.(BeamFigure); ok {
		if !s.layer {
			defer figureReadoutsWrite(b)
			b.Press(keys.sounding(), keys.strikes.Since(&s.strikes))
		}
	}
	s.frame(dt)
}

// frame draws the figure dt seconds on from what it has heard.
func (s *surfaceMode) frame(dt float64) {
	if b, ok := s.figure.(BeamFigure); ok && !s.cell && !s.layer && skin.skinned(s.key) {
		b.Advance(dt)
		skin.dirty = true // it is another shape each frame
		skin.renderSkinnedMode(s.key, frameNowMs)
		s.reachFit()
		return
	}
	if b, ok := s.figure.(BeamFigure); ok && b.beamed() {
		s.drawPath(b, dt)
		return
	}
	if e, ok := s.figure.(eyed); ok {
		away := float64(view.defaultDist)
		if view.cellScale > 0 {
			away /= float64(view.cellScale)
		}
		e.EyeAt(away)
	}
	surface := s.figure.SurfaceNext(dt)
	if s.cell && stageNow != nil {
		stageNow.solid = surface
	}
	s.reachFit()
	s.drawSurface(surface)
}

// textureOf has the texture be the one of a place (rasterview.Surface.Place). Those of
// a Grid's cells go when the model is seen alone.
func (s *surfaceMode) textureOf(place int) {
	gl, t := glctx.GL, &glctx.Types
	if place == 0 && len(s.textures) > 1 {
		for other, x := range s.textures {
			if other != 0 {
				gl.Call("deleteTexture", x.texture)
				delete(s.textures, other)
			}
		}
	}
	s.surfaceTexture = s.textures[place]
	if s.surfaceTexture != nil {
		return
	}
	if s.textures == nil {
		s.textures = map[int]*surfaceTexture{}
	}
	s.surfaceTexture = &surfaceTexture{texture: gl.Call("createTexture")}
	s.textures[place] = s.surfaceTexture
	gl.Call("bindTexture", t.Texture2D, s.texture)
	gl.Call("texParameteri", t.Texture2D, t.TextureMinFilter, t.Linear)
	gl.Call("texParameteri", t.Texture2D, t.TextureMagFilter, t.Linear)
	gl.Call("texParameteri", t.Texture2D, t.TextureWrapS, t.ClampToEdge)
	gl.Call("texParameteri", t.Texture2D, t.TextureWrapT, t.ClampToEdge)
}

// drawSurface draws surface through the skins' pipeline.
func (s *surfaceMode) drawSurface(surface *rasterview.Surface) {
	gl, t := glctx.GL, &glctx.Types
	s.textureOf(surface.Place)
	if s.mesh.IsUndefined() {
		s.mesh, s.vBuf, s.iBuf = glctx.VertexArrayCreate(), gl.Call("createBuffer"), gl.Call("createBuffer")
		glctx.VertexArrayBind(s.mesh)
		gl.Call("bindBuffer", t.ArrayBuffer, s.vBuf)
		texp.pointAttributes()
	}
	glctx.VertexArrayBind(s.mesh)
	gl.Call("bindBuffer", t.ArrayBuffer, s.vBuf)
	gl.Call("bufferData", t.ArrayBuffer, glctx.SliceToTypedArray(surface.Verts), t.DynamicDraw)
	gl.Call("bindBuffer", t.ElementArrayBuffer, s.iBuf)
	gl.Call("bufferData", t.ElementArrayBuffer, glctx.SliceToTypedArray(surface.Faces), t.DynamicDraw)
	if f, ok := s.figure.(*flamePicture); ok && flameDraw(f, s.mesh, len(surface.Faces)) {
		s.reachFit()
		return
	}
	switch {
	case surface.Paint != nil:
		s.upload(surface.Paint(surfaceGradient()))
	case surface.Pic != nil:
		rows := surface.PicRows
		if rows == [2]int{} || s.picChange != surface.PicChange-1 {
			rows = [2]int{0, surface.Pic.Rect.Dy()}
		}
		s.uploadRows(surface.Pic, surface.PicChange, rows)
	case surface.Painting != nil:
		s.paintingPaint(surface.Painting)
	default:
		s.gradientPaint(surface.Whitened)
		s.upload(s.gradientPic, s.gradientChange)
	}
	faces, over := surface.Layers()
	texp.holesDraw(surface.Clear, func() { texp.drawTexturedMesh(s.mesh, len(faces), s.texture, 0) })
	if len(over) > 0 {
		const bytesPerIndex = 2
		gl.Call("disable", t.DepthTest)
		gl.Call("drawElements", t.Triangles, len(over), t.UnsignedShort, len(faces)*bytesPerIndex)
		gl.Call("enable", t.DepthTest)
	}
}

// drawPath is the frame of a figure drawn by the beam, through the flows' own
// pipeline: the line, the gradient, persistence, the beam and Model Out.
func (s *surfaceMode) drawPath(b BeamFigure, dt float64) {
	if !s.layer && !s.cell && !viewSplit() {
		opening.flatFollow(s.key)
	}
	b.Advance(dt)
	if n, ok := b.(NotingFigure); ok && !s.layer && !s.cell {
		keys.figurePlay(n.NotesStruck())
	}
	b.SeenFrom(viewBeam())
	FigureCell(s.figure, viewPass+1)
	b.Beam(&s.path)
	if u, ok := b.(BackedBeam); ok {
		under := u.UnderBeam()
		if s.cell && stageNow != nil {
			stageNow.solid = under
		}
		s.drawSurface(under)
		glctx.GL.Call("useProgram", gpu.program)
	}
	// Its middle is the model's own, whatever is lit.
	sim.centerOffset, sim.centerReady = [3]float32{}, true
	r := float32(b.Reach())
	gpu.setGradientRange(-r, r, -r, r, -r, r)
	gpu.uploadPath(s.path.Vertices, s.path.Lights)
	s.reachFit()
}

// reachFit fits the camera to the figure's reach, once (framing.anew).
func (s *surfaceMode) reachFit() {
	if s.reach == 0 && !s.cell {
		s.reach = s.figure.Reach()
		view.autoFitCamera()
	}
}

// paintingPaint has the texture be p in the panel's palette.
func (s *surfaceMode) paintingPaint(p *rasterview.Painting) {
	pic := p.Picture(surfaceGradient(), true)
	rows := [2]int{0, pic.Rect.Dy()}
	if p != s.painting || p.Painted != s.paintingPainted {
		if p == s.painting && p.Painted == s.paintingPainted+1 && s.picChange == s.gradientChange {
			rows = p.Rows // the texture has all the others
		}
		s.painting, s.paintingPainted = p, p.Painted
		s.gradientChange++
	}
	s.uploadRows(pic, s.gradientChange, rows)
}

// surfaceGradient is the panel's palette, or that of the pass being drawn.
func surfaceGradient() rasterview.Gradient {
	if passTint != nil {
		return rasterview.Gradient{Colors: passTint.Colors, Base: passTint.Base, Mid: passTint.Mid, Top: passTint.Top}
	}
	return rasterview.Gradient{
		Colors: gradientColorsUniform(), Base: style.baseColor, Mid: style.midColor, Top: style.topColor,
		Freq: style.gradientFreq, Phase: style.gradientPhase, Shift: gradientShift, Reverse: style.gradientReverse,
		Drift: float32(paletteDrift.phase),
	}
}

// gradientPaint paints the panel's palette, if it is not the one painted.
func (s *surfaceMode) gradientPaint(whitened bool) {
	g := surfaceGradient()
	if s.gradientPic != nil && g == s.gradient {
		return
	}
	s.gradient, s.gradientPic = g, rasterview.GradientPicture(g, s.gradientPic, whitened)
	s.gradientChange++
}

// upload puts pic in the texture, its bottom row first, unless it is there.
func (s *surfaceMode) upload(pic *image.RGBA, change int) {
	s.uploadRows(pic, change, [2]int{0, pic.Rect.Dy()})
}

// uploadRows is upload where only the rows from one to before another have changed.
func (s *surfaceMode) uploadRows(pic *image.RGBA, change int, rows [2]int) {
	gl, t := glctx.GL, &glctx.Types
	gl.Call("activeTexture", t.Texture0)
	gl.Call("bindTexture", t.Texture2D, s.texture)
	size := pic.Rect.Size()
	made := size != s.size
	if !made && change == s.picChange {
		return
	}
	s.picChange = change
	if made {
		s.size, s.bytes, rows = size, js.Global().Get("Uint8Array").New(len(pic.Pix)), [2]int{0, size.Y}
	}
	bytes := s.bytes
	if !made {
		bytes = bytes.Call("subarray", rows[0]*pic.Stride, rows[1]*pic.Stride)
	}
	js.CopyBytesToJS(bytes, pic.Pix[rows[0]*pic.Stride:])
	gl.Call("pixelStorei", t.UnpackFlipYWebGL, true)
	if made {
		gl.Call("texImage2D", t.Texture2D, 0, t.RGBA, size.X, size.Y, 0, t.RGBA, t.UnsignedByte, s.bytes)
	} else {
		gl.Call("texSubImage2D", t.Texture2D, 0, 0, size.Y-rows[1], size.X, rows[1]-rows[0], t.RGBA, t.UnsignedByte, bytes)
	}
	gl.Call("pixelStorei", t.UnpackFlipYWebGL, false)
}

// surfacesFit makes the next frame frame the camera on the figure.
func surfacesFit() {
	for _, s := range surfaceModes {
		s.reach = 0
		if s.figure != nil {
			FigureRefit(s.figure)
		}
	}
}

// eyed is a model that writes in front of itself, and has to know how far off
// it is seen from for the writing to stand over what it is on. The native rack
// draws without perspective and never says.
type eyed interface{ EyeAt(dist float64) }
