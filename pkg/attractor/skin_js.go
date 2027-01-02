//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/glctx"
)

// Spectrogram "skin": paint the live spectrogram texture onto a surface
// model instead of its gradient wireframe. Enabled by a checkbox; applies
// to the parametric surfaces (sphere, globe, torus) whose UV mapping is
// natural — u = time (wraps around, scrolling), v = frequency. Flat-faced
// models (cube, polyhedra) would need per-face UV unwrapping and are left
// for later.
//
// The skinned model is a filled, UV-mapped triangle mesh drawn through
// texp.program, so it rotates/zooms/auto-rotates via the normal render path.

// skinSurface is the surface the spectrogram skin is painted on.
type skinSurface struct {
	// skin.source is WHICH picture is painted on the surface: "" for none, or
	// "spectrogram", "terminal", "termanim", "desk", "shader" or "camera".
	//
	// It was a switch, and a switch could only mean the spectrogram. But the skin
	// is one of three places a second picture can go — behind the model, ON it, or
	// as it — and the other two already take any of the sources. There was no
	// reason for this one to take only the audio: the mesh does not care what is on
	// it, and each of these already keeps a canvas that is a texture.
	source string
	dirty  bool
	// built is what the mesh on the GPU was built from: the model and its
	// knobs (skinMeshInputs), so turning one rebuilds it.
	built    skinMeshKey
	vBuf     js.Value
	iBuf     js.Value
	mesh     js.Value // the vertex array drawing vBuf by iBuf
	idxCount int
}

var skin = skinSurface{
	dirty: true,
}

// renderSkinnedMode keeps the spectrogram texture current and draws the
// current surface model as a filled, textured mesh. Called from
// generateForMode when the skin is on and the mode is skinnable.
func (s *skinSurface) renderSkinnedMode(mode string, nowMs float64) {
	tex, offset, ok := s.texture(mode, nowMs)
	if !ok {
		return // the source has nothing to give yet; it says why itself
	}
	if want := skinMeshInputs(mode); s.dirty || s.vBuf.IsUndefined() || want != s.built || linesDraft(mode) {
		if mode != modelVideoCube.Key { // its edges are drawn too
			s.record(mode)
		}
		s.buildSkinMesh(mode)
		s.dirty, s.built = false, want
	}
	draw := func() { texp.drawTexturedMesh(s.mesh, s.idxCount, tex, offset) }
	if mode == modelVideoCube.Key && videoCubeShows() == VideoCubeFree {
		texp.clearDraw(draw)
		return
	}
	texp.holesDraw(s.worn(mode) == "camera" && pictures.keyed(), draw)
}

// skinMeshKey is a skinned model and the knobs its mesh is built from.
type skinMeshKey struct {
	mode  string
	knobs [6]float32
	shape string // the Custom model's (ShapeKey)
	shows int    // what is on the faces of the Video Solids, and the turn that depends on
	turn  Turn
	solid VideoSolid
	// aspect is the shape of the picture there.
	aspect float64
}

// skinMeshInputs is what model mode's skin mesh is built from. The skinned
// path skips the wireframe's generator, whose own checks were the only ones
// that saw a knob turn.
func skinMeshInputs(mode string) skinMeshKey {
	k := skinMeshKey{mode: mode}
	switch {
	case mode == modelVideoCube.Key:
		k.solid = videoSolidNow()
		switch k.shows = videoCubeShows(); k.shows {
		case VideoCubeWindow:
			k.turn = insides.outer()
		case VideoCubeFree:
			k.turn = viewTurn()
		}
		k.aspect = 1
		if w, h := cam.size(); h > 0 {
			k.aspect = float64(w) / float64(h)
		}
	case mode == modelTorus.Key:
		k.knobs = [6]float32{torus.major, torus.minor, torus.stacksF, torus.slicesF, torus.rollPhi}
	case mode == modelGlobe.Key:
		k.knobs = [6]float32{globe.latF, globe.lonF}
	case mode == customKey:
		k.shape = custom.ShapeKey()
	case ModelOf(mode).Skinned != nil:
		for i, v := range panelKnobValues(mode) {
			k.knobs[i] = float32(v)
		}
	}
	return k
}

// skinnable reports whether SKIN can paint model mode as it stands.
func skinnable(mode string) bool {
	return ModelOf(mode).Skin || mode == customKey && custom.ShapeSkinned()
}

// skinned reports whether SKIN paints model mode now.
func (s *skinSurface) skinned(mode string) bool { return s.worn(mode) != "" && skinnable(mode) }

// worn is what is painted on model mode: the camera on the Video Solids, whatever SKIN has.
func (s *skinSurface) worn(mode string) string {
	if mode == modelVideoCube.Key {
		return "camera"
	}
	return s.source
}

// videoCubeEdgesBegin has the edges of the Video Solids drawn in their color until done, and
// reports whether any are.
func videoCubeEdgesBegin() (done func(), drawn bool) {
	color, drawn := VideoCubeEdgeColor(videoCubeKnob)
	if !drawn {
		return nil, false
	}
	tintWas, through := passTint, videoCubeKnob(VideoCubeEdges) >= 0.5
	if tintWas == nil {
		passTint = &GridTint{Colors: 1, Base: color, Mid: color, Top: color}
	}
	if through {
		glctx.GL.Call("depthFunc", glctx.GL.Get("ALWAYS"))
	}
	return func() {
		passTint = tintWas
		if through {
			glctx.GL.Call("depthFunc", glctx.GL.Get("LEQUAL"))
		}
	}, true
}

// videoCubeShows is what its faces have now.
func videoCubeShows() int {
	if run.selectedMode != modelVideoCube.Key {
		return VideoCubeSame
	}
	return VideoCubeShows(modelVideoCube.Key, insides.on, videoCubeKnob)
}

// record has the model draw its lines unseen, for what follows them: the camera
// fitted to them, the Equation module and Model Out.
func (s *skinSurface) record(mode string) {
	was := beam.capturing
	beam.capturing = true
	if generate := modeGenerate[mode]; generate != nil {
		generate()
	}
	beam.capturing = was
}

// linesDraft reports whether the lines recorded are the coarse ones of a knob
// that was moving.
func linesDraft(mode string) bool {
	if mode == customKey {
		return custom.surfDraft
	}
	m := lineModels[mode]
	return m != nil && m.draft
}

// texture is the picture to paint and how far it has scrolled.
//
// THE OFFSET IS THE SPECTROGRAM'S ALONE. Its texture is a ring buffer written
// one column at a time, so the seam has to be walked round as it fills;
// everything else is an ordinary picture that starts at its own left edge. That
// is the only thing the sources do differently here — the mesh, the
// program and the draw are identical, which is why this was worth generalising
// rather than writing twice more.
func (s *skinSurface) texture(mode string, nowMs float64) (js.Value, float32, bool) {
	switch s.worn(mode) {
	case "terminal":
		t, ok := termPane.terminalTexture()
		return t, 0, ok
	case "termanim":
		t, ok := anim.termAnimTexture()
		return t, 0, ok
	case "desk":
		t, ok := deskModelCanvas()
		return t, 0, ok
	case "camera":
		if mode == modelVideoCube.Key && VideoChannelled(videoCubeShows()) {
			return videoChannels.drawn(), 0, true
		}
		if mode == modelVideoCube.Key && videoCubeShows() == VideoCubeModels {
			return faceModels.drawn(), 0, true
		}
		t, ok := cam.texture()
		if !ok {
			if mode == modelVideoCube.Key {
				cam.offSay("Video Solids")
				return cam.testTexture(), 0, true
			}
			cam.offSay("SKIN")
		}
		return t, 0, ok
	case "shader":
		t, ok := shd.skinTexture()
		return t, 0, ok
	default:
		if !spect.ready {
			spect.initSpectrogram()
		}
		aud.ensureAudioSource()
		spect.updateSpectrogramTexture(nowMs)
		aud.maybeShowAudioStatus()
		return spect.texture, float32(spect.texCol) / float32(spectTexW), true
	}
}

// buildSkinMesh (re)generates and uploads the interleaved pos+uv vertex
// buffer and triangle index buffer for the current mode's surface.
func (s *skinSurface) buildSkinMesh(mode string) {
	var verts []float32
	var idx []uint16
	switch m := ModelOf(mode); {
	case mode == modelVideoCube.Key:
		k := skinMeshInputs(mode)
		mesh := k.solid.Skin(k.shows, k.turn, k.aspect)
		verts, idx = mesh.Vertices, mesh.Triangles
	case mode == modelTorus.Key:
		verts, idx = torusSkinMesh(torus.major, torus.minor, int(torus.stacksF), int(torus.slicesF), float64(torus.rollPhi))
	case mode == modelGlobe.Key:
		verts, idx = sphereSkinMesh(1.0, int(globe.latF)*2, int(globe.lonF))
	case mode == modelNestedCube.Key:
		verts, idx = cubeSkinMesh(verticesCube, indicesCube)
	case mode == customKey:
		mesh := custom.ShapeSkin()
		verts, idx = mesh.Vertices, mesh.Triangles
	case m.Skinned != nil:
		mesh := m.Skinned(panelKnobValues(mode))
		verts, idx = mesh.Vertices, mesh.Triangles
	default: // a figure that moves by itself
		if f, ok := surfaceModes[mode].figure.(SkinnedFigure); ok {
			mesh := f.Skin()
			verts, idx = mesh.Vertices, mesh.Triangles
		}
	}
	if len(idx) == 0 { // a bare curve has no surface
		s.idxCount = 0
		return
	}
	if s.vBuf.IsUndefined() {
		s.mesh = glctx.VertexArrayCreate()
		s.vBuf = glctx.GL.Call("createBuffer")
		s.iBuf = glctx.GL.Call("createBuffer")
		glctx.GL.Call("bindBuffer", glctx.Types.ArrayBuffer, s.vBuf)
		texp.pointAttributes()
	}
	// The index buffer's binding is the vertex array's, so it is bound with
	// the mesh's own array current.
	glctx.VertexArrayBind(s.mesh)
	glctx.GL.Call("bindBuffer", glctx.Types.ArrayBuffer, s.vBuf)
	glctx.GL.Call("bufferData", glctx.Types.ArrayBuffer, glctx.SliceToTypedArray(verts), glctx.Types.StaticDraw)
	glctx.GL.Call("bindBuffer", glctx.Types.ElementArrayBuffer, s.iBuf)
	glctx.GL.Call("bufferData", glctx.Types.ElementArrayBuffer, glctx.SliceToTypedArray(idx), glctx.Types.StaticDraw)
	s.idxCount = len(idx)
}
