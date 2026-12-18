//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/conway"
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

// spectroSkin reports whether anything is painted on the surface.
func (s *skinSurface) spectroSkin() bool { return s.source != "" }

// renderSkinnedMode keeps the spectrogram texture current and draws the
// current surface model as a filled, textured mesh. Called from
// generateForMode when the skin is on and the mode is skinnable.
func (s *skinSurface) renderSkinnedMode(mode string, nowMs float64) {
	tex, offset, ok := s.texture(nowMs)
	if !ok {
		return // the source has nothing to give yet; it says why itself
	}
	if want := skinMeshInputs(mode); s.dirty || s.vBuf.IsUndefined() || want != s.built {
		s.buildSkinMesh(mode)
		s.dirty, s.built = false, want
	}
	texp.drawTexturedMesh(s.mesh, s.idxCount, tex, offset)
}

// skinMeshKey is a skinned model and the knobs its mesh is built from.
type skinMeshKey struct {
	mode  string
	knobs [6]float32
}

// skinMeshInputs is what model mode's skin mesh is built from. The skinned
// path skips the wireframe's generator, whose own checks were the only ones
// that saw a knob turn.
func skinMeshInputs(mode string) skinMeshKey {
	k := skinMeshKey{mode: mode}
	switch mode {
	case "torus":
		k.knobs = [6]float32{torus.major, torus.minor, torus.stacksF, torus.slicesF, torus.rollPhi}
	case "globe":
		k.knobs = [6]float32{globe.latF, globe.lonF}
	case "polyhedron":
		k.knobs = [6]float32{poly.pF, poly.qF, poly.morphF, polyOpF, poly.kisF, poly.dimF}
	case "chestahedron":
		k.knobs = [6]float32{chest.formF, chest.morphF}
	}
	return k
}

// texture is the picture to paint and how far it has scrolled.
//
// THE OFFSET IS THE SPECTROGRAM'S ALONE. Its texture is a ring buffer written
// one column at a time, so the seam has to be walked round as it fills;
// everything else is an ordinary picture that starts at its own left edge. That
// is the only thing the sources do differently here — the mesh, the
// program and the draw are identical, which is why this was worth generalising
// rather than writing twice more.
func (s *skinSurface) texture(nowMs float64) (js.Value, float32, bool) {
	switch s.source {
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
		t, ok := cam.texture()
		if !ok {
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
	switch mode {
	case "torus":
		verts, idx = torusSkinMesh(torus.major, torus.minor, int(torus.stacksF), int(torus.slicesF), float64(torus.rollPhi))
	case "globe":
		verts, idx = sphereSkinMesh(1.0, int(globe.latF)*2, int(globe.lonF))
	case "nestedcube":
		verts, idx = cubeSkinMesh(verticesCube, indicesCube)
	case "polyhedron":
		verts, idx = polyhedronSkinMesh()
	case "chestahedron":
		verts, idx = chestahedronSkinMesh()
	default: // a round surface, for a mode with no skin of its own
		verts, idx = sphereSkinMesh(1.0, 30, 30)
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

// polyhedronSkinMesh wraps the spectrogram onto the Polyhedron model: its own
// faces, which morph and kis can make anything but convex, so they are taken
// from the solid rather than recovered from a hull. A tiling is flat, and is
// mapped flat.
func polyhedronSkinMesh() ([]float32, []uint16) {
	s, solid := polySolid()
	verts := make([]float32, 0, len(s.Verts)*3)
	for _, v := range s.Verts {
		verts = append(verts, float32(v.X), float32(v.Y), float32(v.Z))
	}
	faces := s.Faces
	if !solid && len(faces) > 0 && conway.CurvatureOf(int(poly.pF+0.5), int(poly.qF+0.5)) == conway.Hyperbolic {
		faces = faces[:len(faces)-1] // the disk's rim is drawn, not a face
	}
	return faceSkinMesh(verts, faces, !solid)
}

// faceSkinMesh wraps the spectrogram onto a polyhedron given its faces, each
// fan-triangulated. UVs use a spherical projection (u = longitude / time,
// v = latitude / frequency) matching the sphere skin, with a per-triangle
// seam fix so faces spanning the u-wrap don't smear — or, planar, the x and y
// of a flat figure. Vertices are duplicated per triangle (non-indexed soup)
// to keep UVs independent.
func faceSkinMesh(verts []float32, faces [][]int, planar bool) ([]float32, []uint16) {
	out := make([]float32, 0, 256)
	var idx []uint16
	emit := func(vi int, u, v float32) {
		out = append(out, verts[vi*3], verts[vi*3+1], verts[vi*3+2], u, v)
		idx = append(idx, uint16(len(idx))) //nolint:gosec // a mesh index, bounded by pkg/conway's patch cap
	}
	if planar {
		for _, face := range faces {
			for t := 1; t < len(face)-1; t++ {
				for _, vi := range [3]int{face[0], face[t], face[t+1]} {
					emit(vi, (verts[vi*3]+1)/2, (verts[vi*3+1]+1)/2)
				}
			}
		}
		return out, idx
	}
	for _, face := range faces {
		for t := 1; t < len(face)-1; t++ {
			tri := [3]int{face[0], face[t], face[t+1]}
			var us, vs [3]float32
			for a, vi := range tri {
				us[a], vs[a] = sphericalUV(verts[vi*3], verts[vi*3+1], verts[vi*3+2])
			}
			// Seam fix: if the triangle straddles the u=0/1 wrap, lift the
			// low-u corners by 1 so interpolation stays local.
			mn, mx := us[0], us[0]
			for _, u := range us {
				if u < mn {
					mn = u
				}
				if u > mx {
					mx = u
				}
			}
			if mx-mn > 0.5 {
				for a := range us {
					if us[a] < 0.5 {
						us[a]++
					}
				}
			}
			for a, vi := range tri {
				emit(vi, us[a], vs[a])
			}
		}
	}
	return out, idx
}

// sphericalUV projects a point onto the unit sphere and returns texture
// coordinates: u from longitude (atan2), v from latitude (z axis pole),
// matching sphereSkinMesh so all skins share one mapping convention.
func sphericalUV(x, y, z float32) (float32, float32) {
	r := math.Sqrt(float64(x*x + y*y + z*z))
	if r == 0 {
		return 0, 0
	}
	phi := math.Acos(math.Max(-1, math.Min(1, float64(z)/r))) // 0 at +z pole
	v := 1 - float32(phi/math.Pi)
	u := float32(math.Atan2(float64(y), float64(x))/(2*math.Pi)) + 0.5
	return u, v
}
