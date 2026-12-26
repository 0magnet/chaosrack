package attractor

import (
	"image"
	"math"

	"github.com/0magnet/chaosrack/pkg/chester"
	"github.com/0magnet/chaosrack/pkg/conway"
	"github.com/0magnet/chaosrack/pkg/geom"
	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// The meshes a skin is drawn on: a position and a place in the picture
// for each point (x, y, z, u, v), and triangles. The page draws them in
// skin_js.go and the native rack in rackhost.

// gridTriangles emits two triangles per (stacks x slices) grid quad for a
// vertex layout of (slices+1) columns per row.
func gridTriangles(stacks, slices int) []uint16 {
	idx := make([]uint16, 0, stacks*slices*6)
	row := slices + 1
	for i := range stacks {
		for j := range slices {
			a := uint16(i*row + j) //nolint:gosec // a mesh index, bounded by the stack/slice counts a few lines up
			b := a + 1
			c := uint16((i+1)*row + j) //nolint:gosec // a mesh index, bounded by the stack/slice counts a few lines up
			d := c + 1
			idx = append(idx, a, b, c, b, d, c)
		}
	}
	return idx
}

// sphereSkinMesh returns interleaved pos(xyz)+uv verts and triangle indices
// for a UV sphere. u = longitude (wraps, time axis), v = latitude
// (frequency axis, 0 Hz at the south pole so it matches the plane).
func sphereSkinMesh(radius float32, stacks, slices int) ([]float32, []uint16) {
	verts := make([]float32, 0, (stacks+1)*(slices+1)*5)
	for i := 0; i <= stacks; i++ {
		phi := float64(i) * math.Pi / float64(stacks)
		v := 1.0 - float32(i)/float32(stacks) // i=0 (north pole) → v=1 (high freq)
		for j := 0; j <= slices; j++ {
			theta := float64(j) * 2.0 * math.Pi / float64(slices)
			x := radius * float32(math.Sin(phi)*math.Cos(theta))
			y := radius * float32(math.Sin(phi)*math.Sin(theta))
			z := radius * float32(math.Cos(phi))
			u := float32(j) / float32(slices)
			verts = append(verts, x, y, z, u, v)
		}
	}
	return verts, gridTriangles(stacks, slices)
}

// torusSkinMesh returns interleaved pos+uv verts and triangle indices for a
// torus. u = around the main ring (time, wraps), v = around the tube.
func torusSkinMesh(major, minor float32, stacks, slices int, roll float64) ([]float32, []uint16) {
	verts := make([]float32, 0, (stacks+1)*(slices+1)*5)
	for i := 0; i <= stacks; i++ {
		theta := float64(i) * 2.0 * math.Pi / float64(stacks)
		u := float32(i) / float32(stacks)
		for j := 0; j <= slices; j++ {
			// The same poloidal roll the wireframe takes, so a skinned torus turns
			// with it rather than sitting still while its wireframe rolls. The UV
			// below deliberately does NOT take the roll: the texture stays put on
			// the surface, and it is the surface that moves under it.
			phi := float64(j)*2.0*math.Pi/float64(slices) + roll
			x := (float64(major) + float64(minor)*math.Cos(phi)) * math.Cos(theta)
			y := (float64(major) + float64(minor)*math.Cos(phi)) * math.Sin(theta)
			z := float64(minor) * math.Sin(phi)
			v := float32(j) / float32(slices)
			verts = append(verts, float32(x), float32(y), float32(z), u, v)
		}
	}
	return verts, gridTriangles(stacks, slices)
}

// cubeSkinMesh maps the whole picture onto each face of a cube whose vertices
// come in per-face quads of 4.
//
// THE UV COMES FROM WHICH WAY THE FACE LOOKS, not from the order of its
// corners. The corners were tagged BL,BR,TR,TL in the order they are listed,
// but the x faces list theirs going up first, so on those two the picture lay
// on its side: a terminal's rain fell sideways and the spectrogram's time ran
// up the wall. Now every side face has the picture's top at +y and its right
// where an eye outside the face would put it (up × normal), unmirrored; the top
// and bottom read as seen from the front, tipped over the edge.
func cubeSkinMesh(cubeVerts []float32, _ []uint16) ([]float32, []uint16) {
	n := len(cubeVerts) / 3
	out := make([]float32, 0, n*5)
	for f := range n / 4 {
		q := cubeVerts[f*12 : f*12+12]
		var c [3]float32 // the face's center: on an axis, so it is the normal times the half-size
		for k := range 4 {
			for a := range 3 {
				c[a] += q[k*3+a] / 4
			}
		}
		ax := 0
		for a := 1; a < 3; a++ {
			if abs32(c[a]) > abs32(c[ax]) {
				ax = a
			}
		}
		half, sign := abs32(c[ax]), float32(1)
		if c[ax] < 0 {
			sign = -1
		}
		var normal, up [3]float32
		normal[ax] = sign
		if ax == 1 {
			up[2] = -sign // the top reads from the front, the bottom from below it
		} else {
			up[1] = 1
		}
		right := [3]float32{
			up[1]*normal[2] - up[2]*normal[1],
			up[2]*normal[0] - up[0]*normal[2],
			up[0]*normal[1] - up[1]*normal[0],
		}
		for k := range 4 {
			p := q[k*3 : k*3+3]
			u := (p[0]*right[0]+p[1]*right[1]+p[2]*right[2])/half/2 + 0.5
			v := (p[0]*up[0]+p[1]*up[1]+p[2]*up[2])/half/2 + 0.5
			out = append(out, p[0], p[1], p[2], u, v)
		}
	}
	// Generate FILL triangulation from the 4-verts-per-face layout: (0,1,2)
	// + (0,2,3) tiles each quad. The cube's own index table is the WIREFRAME
	// pattern (0,1,2, 1,2,3) — fine for lines, where edges overdraw, but as
	// filled triangles abc+bcd don't tile the quad: the corner triangle at
	// vertex d is left uncovered (an unskinned triangular hole on every face).
	idx := make([]uint16, 0, (n/4)*6)
	for f := range n / 4 {
		b := uint16(f * 4)
		idx = append(idx, b, b+1, b+2, b, b+2, b+3)
	}
	return out, idx
}

func abs32(x float32) float32 { return float32(math.Abs(float64(x))) }

// SkinMesh is the mesh a skin is drawn on for model key, as the page builds
// it, with knob giving the model's knobs and roll the torus tube's phase;
// false for a model whose knobs alone do not make one.
func SkinMesh(key string, knob func(id string) float64, roll float64) ([]float32, []uint16, bool) {
	switch key {
	case "globe":
		v, i := sphereSkinMesh(1, max(int(knob("globe-lat"))*2, 2), max(int(knob("globe-lon")), 3))
		return v, i, true
	case "torus":
		v, i := torusSkinMesh(float32(knob("torus-R")), float32(knob("torus-r")), max(int(knob("torus-stacks")), 3), max(int(knob("torus-slices")), 3), roll)
		return v, i, true
	case "nestedcube":
		v, i := cubeSkinMesh(verticesCube, indicesCube)
		return v, i, true
	}
	if m := ModelOf(key); m.Skinned != nil {
		s := m.Skinned(m.knobValues(knob))
		return s.Vertices, s.Triangles, true
	}
	return nil, nil, false
}

// SkinDraw draws pic on the mesh verts and idx (SkinMesh) into dst, posed
// and framed as DrawFigure draws f under o, so the wireframe drawn after it
// lies on it.
func SkinDraw(dst *image.RGBA, f Figure, o DrawOptions, verts []float32, idx []uint16, pic *image.RGBA) {
	o = o.withDefaults()
	v, view := o.place(f.Points)
	view.RenderMesh(dst, skinShifted(f, o, verts), idx, pic, reach(v))
}

// SkinTriangles is the mesh verts and idx (SkinMesh) posed and framed as
// DrawFigure draws f under o, as a GPU paints it with a picture: x and y in
// o's pixels, u and v, the farthest triangle first
// (rasterview.View.MeshTriangles).
func SkinTriangles(f Figure, o DrawOptions, verts []float32, idx []uint16) []float32 {
	o = o.withDefaults()
	v, view := o.place(f.Points)
	return view.MeshTriangles(skinShifted(f, o, verts), idx, o.Width, o.Height, reach(v))
}

// skinShifted is verts moved as o.place moves f's points, so the skin lies
// on the wireframe.
func skinShifted(f Figure, o DrawOptions, verts []float32) []float32 {
	mid := BoundsMid(f.Points)
	if o.Fit != nil {
		mid = BoundsMid(o.Fit)
	}
	shifted := make([]float32, len(verts))
	copy(shifted, verts)
	for i := 0; i+4 < len(shifted); i += 5 {
		for a := range 3 {
			shifted[i+a] -= float32(mid[a])
		}
	}
	return shifted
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

// polyhedronSkinned is the Polyhedron's own faces, which MORPH and KIS can make
// anything but convex. A tiling is flat, and is mapped flat.
func polyhedronSkinned(k []float64) geom.Skin {
	p, q := knobInt(k[0]), knobInt(k[1])
	s, solid := PolyShape(p, q, k[2], knobInt(k[3]), k[4], knobInt(k[5]))
	verts := make([]float32, 0, len(s.Verts)*3)
	for _, v := range s.Verts {
		verts = append(verts, float32(v.X), float32(v.Y), float32(v.Z))
	}
	faces := s.Faces
	if !solid && len(faces) > 0 && conway.CurvatureOf(p, q) == conway.Hyperbolic {
		faces = faces[:len(faces)-1] // the disk's rim is drawn, not a face
	}
	v, i := faceSkinMesh(verts, faces, !solid)
	return geom.Skin{Vertices: v, Triangles: i}
}

// chestahedronSkinned is the solid that the form is built on.
func chestahedronSkinned(k []float64) geom.Skin {
	p := chester.Faces(knobInt(k[0]), k[1])
	verts := make([]float32, 0, len(p.V)*3)
	for _, v := range p.V {
		verts = append(verts, float32(v[0]), float32(v[1]), float32(v[2]))
	}
	v, i := faceSkinMesh(verts, p.F, false)
	return geom.Skin{Vertices: v, Triangles: i}
}

// SkinnedFigure is a SoundFigure that SKIN can paint.
type SkinnedFigure interface {
	// Skin is its surface as the figure stands.
	Skin() geom.Skin
}

// skinHole is how opaque a skin's picture is at the least to hide what is behind it.
const skinHole = rasterview.HoleAlpha / 255.0
