package linemesh

import (
	"bytes"
	"encoding/binary"
	"math"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/linedraw"
)

// swept is the figure lines kept by persistence, turned by turn(k) for
// each of n pushes, as linedraw.Persistence keeps them.
func swept(lines [][2]V3, n int, turn func(k int) [16]float32) []linedraw.KeptPush {
	var out []linedraw.KeptPush
	for k := range n {
		s := turn(k)
		var pos []float32
		for _, l := range lines {
			for _, p := range l {
				x, y, z := linedraw.Apply(s, float32(p[0]), float32(p[1]), float32(p[2]))
				pos = append(pos, x, y, z)
			}
		}
		out = append(out, linedraw.KeptPush{Birth: float32(k), Sweep: s, Positions: pos})
	}
	return out
}

// aboutY turns 72 steps round Y, after a fixed tilt about X, as auto-rotate
// turns the Y knob under a still X.
func aboutY() func(int) [16]float32 {
	const n = 72
	return func(k int) [16]float32 {
		return linedraw.Rotation(0.4, 2*math.Pi*float64(k)/float64(n), 0)
	}
}

func cubeEdges(s float64) [][2]V3 {
	h := s / 2
	var c []V3
	for _, x := range []float64{-h, h} {
		for _, y := range []float64{-h, h} {
			for _, z := range []float64{-h, h} {
				c = append(c, V3{x, y, z})
			}
		}
	}
	var out [][2]V3
	for i := range c {
		for j := i + 1; j < len(c); j++ {
			if d := c[i].Sub(c[j]).Len(); math.Abs(d-s) < 1e-9 {
				out = append(out, [2]V3{c[i], c[j]})
			}
		}
	}
	return out
}

func torusEdges(big, small float64, nu, nv int) [][2]V3 {
	at := func(i, j int) V3 {
		u, v := 2*math.Pi*float64(i)/float64(nu), 2*math.Pi*float64(j)/float64(nv)
		r := big + small*math.Cos(v)
		return V3{r * math.Cos(u), small * math.Sin(v), r * math.Sin(u)}
	}
	var out [][2]V3
	for i := range nu {
		for j := range nv {
			out = append(out, [2]V3{at(i, j), at(i+1, j)}, [2]V3{at(i, j), at(i, j+1)})
		}
	}
	return out
}

// stlEdgesOpen counts the edges of a binary STL not shared by exactly two
// triangles, telling vertices apart by their float32 coordinates as a
// slicer reads them.
func stlEdgesOpen(t *testing.T, b []byte) (open, tris int) {
	t.Helper()
	n := int(binary.LittleEndian.Uint32(b[80:84]))
	if len(b) != 84+50*n {
		t.Fatalf("STL is %d bytes for %d triangles", len(b), n)
	}
	type v3 [3]uint32
	count := map[[2]v3]int{}
	for i := range n {
		rec := b[84+50*i:]
		var c [3]v3
		for k := range 3 {
			for d := range 3 {
				c[k][d] = binary.LittleEndian.Uint32(rec[12+12*k+4*d:])
			}
		}
		for k := range 3 {
			a, z := c[k], c[(k+1)%3]
			if z[0] < a[0] || (z[0] == a[0] && (z[1] < a[1] || (z[1] == a[1] && z[2] < a[2]))) {
				a, z = z, a
			}
			count[[2]v3{a, z}]++
		}
	}
	for _, c := range count {
		if c != 2 {
			open++
		}
	}
	return open, n
}

func TestRevolvedCubeIsAClosedCylinder(t *testing.T) {
	const s = 2.0
	ex, err := Build(linedraw.Lines, swept(cubeEdges(s), 72, aboutY()), OptionsDefault())
	if err != nil {
		t.Fatal(err)
	}
	if ex.Method != "revolution" {
		t.Fatalf("method %q, want a revolution", ex.Method)
	}
	if open := ex.Mesh.EdgesOpen(); open != 0 {
		t.Errorf("%d edges are not shared by two triangles", open)
	}
	// Every edge of the cube stays s/√2 from the axis at every height it
	// spans: a cylinder of that radius as tall as the cube's height along
	// the tilted axis.
	r := s / math.Sqrt2
	want := math.Pi * r * r * s
	got := ex.Mesh.Volume()
	if got <= 0 {
		t.Fatalf("volume %v: the faces face in", got)
	}
	if math.Abs(got-want)/want > 0.01 {
		t.Errorf("volume %v, want a cylinder's %v", got, want)
	}
	if ex.Scale != 1 {
		t.Errorf("scale %v, want the model's units", ex.Scale)
	}
	far := 0.0
	for _, v := range ex.Mesh.Vertices {
		h := v.Dot(ex.Axis)
		far = math.Max(far, v.Sub(ex.Axis.Mul(h)).Len())
	}
	if math.Abs(far-r) > 1e-6 {
		t.Errorf("farthest from the axis %v, want %v in the model's units", far, r)
	}
}

func TestRevolvedTorusKeepsItsHole(t *testing.T) {
	const big, small = 1.0, 0.3
	ex, err := Build(linedraw.Lines, swept(torusEdges(big, small, 24, 48), 72, aboutY()), OptionsDefault())
	if err != nil {
		t.Fatal(err)
	}
	if ex.Method != "revolution" || ex.Mesh.EdgesOpen() != 0 {
		t.Fatalf("method %q with %d open edges", ex.Method, ex.Mesh.EdgesOpen())
	}
	want := 2 * math.Pi * math.Pi * big * small * small
	if got := ex.Mesh.Volume(); math.Abs(got-want)/want > 0.03 {
		t.Errorf("volume %v, want a torus's %v", got, want)
	}
	for _, v := range ex.Mesh.Vertices {
		h := v.Dot(ex.Axis)
		// The wire's chords dip in by their sagitta, no further.
		if d := v.Sub(ex.Axis.Mul(h)).Len(); d < (big-small)*math.Cos(math.Pi/24)-1e-6 {
			t.Fatalf("a vertex %v from the axis, inside the hole", d)
		}
	}
}

func TestOutwardNormals(t *testing.T) {
	ex, err := Build(linedraw.Lines, swept(cubeEdges(1), 72, aboutY()), OptionsDefault())
	if err != nil {
		t.Fatal(err)
	}
	// On the side, a face's normal points away from the axis.
	side, out := 0, 0
	for _, f := range ex.Mesh.Faces {
		a, b, c := ex.Mesh.Vertices[f[0]], ex.Mesh.Vertices[f[1]], ex.Mesh.Vertices[f[2]]
		n := b.Sub(a).Cross(c.Sub(a))
		mid := a.Add(b).Add(c).Mul(1.0 / 3)
		radial := mid.Sub(ex.Axis.Mul(mid.Dot(ex.Axis)))
		if math.Abs(n.Norm().Dot(ex.Axis)) > 0.5 {
			continue
		}
		side++
		if n.Dot(radial) > 0 {
			out++
		}
	}
	if side == 0 || out != side {
		t.Errorf("%d of %d side faces face out", out, side)
	}
}

func TestOtherSweepsAreClosedTubes(t *testing.T) {
	tumble := func(k int) [16]float32 { return linedraw.Rotation(0.3*float64(k), 0.2*float64(k), 0) }
	ex, err := Build(linedraw.Lines, swept(cubeEdges(1), 80, tumble), OptionsDefault())
	if err != nil {
		t.Fatal(err)
	}
	if ex.Method != "tubes" {
		t.Fatalf("method %q, want tubes", ex.Method)
	}
	if ex.Mesh.EdgesOpen() != 0 || ex.Mesh.Volume() <= 0 {
		t.Errorf("%d open edges, volume %v", ex.Mesh.EdgesOpen(), ex.Mesh.Volume())
	}
	// Part of a turn is not a revolution either.
	part := func(k int) [16]float32 { return linedraw.Rotation(0, float64(k)*0.01, 0) }
	if ex, err := Build(linedraw.Lines, swept(cubeEdges(1), 80, part), OptionsDefault()); err != nil || ex.Method != "tubes" {
		t.Errorf("a part turn made %q", ex.Method)
	}
	o := OptionsDefault()
	o.TubeMax = 50
	ex, err = Build(linedraw.Lines, swept(cubeEdges(1), 80, tumble), o)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(ex.Note, "50 of 960 lines") {
		t.Errorf("note %q, want 50 of the 960 lines", ex.Note)
	}
}

func TestPointsAreClosedOctahedra(t *testing.T) {
	push := linedraw.KeptPush{Sweep: linedraw.Identity(), Positions: []float32{0, 0, 0, 1, 1, 1, 2, 0, 1}}
	ex, err := Build(linedraw.Points, []linedraw.KeptPush{push}, OptionsDefault())
	if err != nil {
		t.Fatal(err)
	}
	if ex.Method != "points" || len(ex.Mesh.Faces) != 24 || ex.Mesh.EdgesOpen() != 0 || ex.Mesh.Volume() <= 0 {
		t.Errorf("method %q, %d faces, %d open, volume %v", ex.Method, len(ex.Mesh.Faces), ex.Mesh.EdgesOpen(), ex.Mesh.Volume())
	}
}

func TestFitMMScalesTheLongestSide(t *testing.T) {
	o := OptionsDefault()
	o.FitMM = 100
	ex, err := Build(linedraw.Lines, swept(cubeEdges(2), 72, aboutY()), o)
	if err != nil {
		t.Fatal(err)
	}
	lo, hi := bounds(ex.Mesh.Vertices)
	s := hi.Sub(lo)
	if big := math.Max(s[0], math.Max(s[1], s[2])); math.Abs(big-100) > 1e-6 {
		t.Errorf("longest side %v mm, want 100", big)
	}
}

func TestSTLAndOBJ(t *testing.T) {
	ex, err := Build(linedraw.Lines, swept(torusEdges(1, 0.3, 12, 24), 72, aboutY()), OptionsDefault())
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := ex.Mesh.STLWrite(&b, "test"); err != nil {
		t.Fatal(err)
	}
	if open, n := stlEdgesOpen(t, b.Bytes()); open != 0 || n != len(ex.Mesh.Faces) {
		t.Errorf("the STL has %d open edges in %d triangles", open, n)
	}
	b.Reset()
	if err := ex.Mesh.OBJWrite(&b, ex.Note); err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(b.String(), "\nf "); got != len(ex.Mesh.Faces) {
		t.Errorf("the OBJ has %d faces, want %d", got, len(ex.Mesh.Faces))
	}
	b.Reset()
	if err := LinesOBJWrite(&b, ex.Lines, "lines"); err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(b.String(), "\nl "); got != len(ex.Lines) {
		t.Errorf("the lines OBJ has %d lines, want %d", got, len(ex.Lines))
	}
}

func TestNothingKept(t *testing.T) {
	if _, err := Build(linedraw.Lines, nil, OptionsDefault()); err != ErrNothingKept {
		t.Errorf("err %v, want ErrNothingKept", err)
	}
}

func TestFilesAreMillimetersAndModelUnits(t *testing.T) {
	ex, err := Build(linedraw.Lines, swept(cubeEdges(2), 72, aboutY()), OptionsDefault())
	if err != nil {
		t.Fatal(err)
	}
	stl, obj, err := ex.Files(FitMMDefault)
	if err != nil {
		t.Fatal(err)
	}
	if open, _ := stlEdgesOpen(t, stl); open != 0 {
		t.Errorf("the STL has %d open edges", open)
	}
	n := int(binary.LittleEndian.Uint32(stl[80:84]))
	lo, hi := [3]float32{1e9, 1e9, 1e9}, [3]float32{-1e9, -1e9, -1e9}
	for i := range n {
		for k := range 3 {
			for d := range 3 {
				v := math.Float32frombits(binary.LittleEndian.Uint32(stl[84+50*i+12+12*k+4*d:]))
				lo[d], hi[d] = min(lo[d], v), max(hi[d], v)
			}
		}
	}
	big := max(hi[0]-lo[0], hi[1]-lo[1], hi[2]-lo[2])
	if math.Abs(float64(big)-FitMMDefault) > 1e-3 {
		t.Errorf("the STL's longest side is %v, want %v mm", big, FitMMDefault)
	}
	s := string(obj)
	if !strings.Contains(s, "\no mesh\n") || !strings.Contains(s, "\no lines\n") || strings.Count(s, "\nl ") != len(ex.Lines) {
		t.Error("the OBJ lacks its mesh or its lines")
	}
}

// pyramidEdges is a square pyramid, its apex at y = 1 on the Y axis and
// its base, half a side wide, at y = -1.
func pyramidEdges(half float64) [][2]V3 {
	apex := V3{0, 1, 0}
	base := []V3{{-half, -1, -half}, {half, -1, -half}, {half, -1, half}, {-half, -1, half}}
	var out [][2]V3
	for i, b := range base {
		out = append(out, [2]V3{apex, b}, [2]V3{b, base[(i+1)%4]})
	}
	return out
}

// tipRadius is how far from the axis the export's highest vertices are,
// and how far below the highest the next ones are.
func tipRadius(ex Export) (r, below, top float64) {
	top = math.Inf(-1)
	for _, v := range ex.Mesh.Vertices {
		top = math.Max(top, v.Dot(ex.Axis))
	}
	below = math.Inf(1)
	for _, v := range ex.Mesh.Vertices {
		h := v.Dot(ex.Axis)
		if top-h < 1e-9 {
			r = math.Max(r, v.Sub(ex.Axis.Mul(h)).Len())
		} else {
			below = math.Min(below, top-h)
		}
	}
	return r, below, top
}

// A pyramid turning about its own axis is a cone: its apex stays one point
// on the axis, so the export keeps the sharp tip the swept lines show.
func TestRevolvedPyramidKeepsItsTip(t *testing.T) {
	const half = 1.0
	ex, err := Build(linedraw.Lines, swept(pyramidEdges(half), 72, aboutY()), OptionsDefault())
	if err != nil {
		t.Fatal(err)
	}
	if ex.Method != "revolution" || ex.Mesh.EdgesOpen() != 0 {
		t.Fatalf("method %q with %d open edges", ex.Method, ex.Mesh.EdgesOpen())
	}
	r, below, top := tipRadius(ex)
	if r != 0 {
		t.Errorf("the top is %v from the axis, want the apex on it", r)
	}
	// The cone widens from the apex by the base corner's distance over the
	// height: the next ring down is no wider than that.
	slope := half * math.Sqrt2 / 2
	ring := math.Inf(1)
	for _, v := range ex.Mesh.Vertices {
		h := v.Dot(ex.Axis)
		if d := v.Sub(ex.Axis.Mul(h)).Len(); d > 0 && math.Abs(h-(top-below)) < 1e-9 {
			ring = math.Min(ring, d)
		}
	}
	if ring > slope*below*1.01 {
		t.Errorf("the ring %v below the tip is %v wide, want at most %v", below, ring, slope*below)
	}
	want := math.Pi * 2 * half * half * 2 / 3
	if got := ex.Mesh.Volume(); math.Abs(got-want)/want > 0.01 {
		t.Errorf("volume %v, want a cone's %v", got, want)
	}
}

// The same pyramid turned about Z before the spin turns about an axis that
// misses its apex: the swept lines and the export both end in a flat top.
func TestRevolvedPyramidOffItsAxisIsBlunt(t *testing.T) {
	turn := func(k int) [16]float32 {
		return linedraw.Rotation(0.4, 2*math.Pi*float64(k)/72, 0.3)
	}
	ex, err := Build(linedraw.Lines, swept(pyramidEdges(1), 72, turn), OptionsDefault())
	if err != nil {
		t.Fatal(err)
	}
	if ex.Method != "revolution" || ex.Mesh.EdgesOpen() != 0 {
		t.Fatalf("method %q with %d open edges", ex.Method, ex.Mesh.EdgesOpen())
	}
	// The apex circles at sin(0.3) from the axis.
	if r, _, _ := tipRadius(ex); math.Abs(r-math.Sin(0.3)) > 1e-3 {
		t.Errorf("the top is %v from the axis, want the apex's circle %v", r, math.Sin(0.3))
	}
}
