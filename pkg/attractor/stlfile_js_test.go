//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/meshstl"
	"github.com/0magnet/chaosrack/pkg/stlmodels"
)

// stlWire is the path every model in the STL mode goes through, the built-ins
// and the files off disk both.

func triFn(tris [][3]meshstl.V3) func(int) [3]meshstl.V3 {
	return func(i int) [3]meshstl.V3 { return tris[i] }
}

func TestSTLWireCentersAndNormalizes(t *testing.T) {
	// A triangle far from the origin and much bigger than the target extent.
	tris := [][3]meshstl.V3{
		{{1000, 1000, 1000}, {1100, 1000, 1000}, {1000, 1100, 1000}},
	}
	w, err := stlWire(len(tris), triFn(tris))
	if err != nil {
		t.Fatal(err)
	}
	if w.Tris != 1 {
		t.Errorf("%d triangles, want 1", w.Tris)
	}
	if len(w.Verts) != 9 {
		t.Fatalf("%d floats, want 9", len(w.Verts))
	}
	// Centered: the mean of the bounding box is the origin, so no coordinate
	// may sit a long way from it.
	var maxAbs float32
	for _, v := range w.Verts {
		if a := float32(math.Abs(float64(v))); a > maxAbs {
			maxAbs = a
		}
	}
	if maxAbs > 1.51 {
		t.Errorf("largest coordinate %.3f — not normalized to the 1.5 half-extent", maxAbs)
	}
	if maxAbs < 1.4 {
		t.Errorf("largest coordinate %.3f — normalized to something smaller than the target", maxAbs)
	}
	// Edges, not faces: three pairs of indices per triangle.
	if len(w.Idx) != 6 {
		t.Errorf("%d indices, want 6 (three edges)", len(w.Idx))
	}
}

func TestSTLWireRejectsAnEmptyMesh(t *testing.T) {
	if _, err := stlWire(0, triFn(nil)); err == nil {
		t.Error("an empty mesh should be an error, not a blank model")
	}
}

// Anything over the budget is decimated by triangle stride. The guarantee
// that matters is the one the 16-bit index pipeline needs: never more than
// 65535 vertices, whatever comes in.
func TestSTLWireDecimatesToTheIndexBudget(t *testing.T) {
	const n = stlmodels.MaxTris * 4
	tris := make([][3]meshstl.V3, n)
	for i := range tris {
		f := float64(i)
		tris[i] = [3]meshstl.V3{{f, 0, 0}, {f + 1, 0, 0}, {f, 1, 0}}
	}
	w, err := stlWire(n, triFn(tris))
	if err != nil {
		t.Fatal(err)
	}
	if w.Tris > stlmodels.MaxTris {
		t.Errorf("kept %d triangles, over the %d budget", w.Tris, stlmodels.MaxTris)
	}
	if verts := len(w.Verts) / 3; verts > 65535 {
		t.Errorf("%d vertices — more than a uint16 index can reach", verts)
	}
	// Decimation should thin, not empty: a quarter of the budget would mean
	// the stride arithmetic had run away.
	if w.Tris < stlmodels.MaxTris/2 {
		t.Errorf("kept only %d of %d triangles", w.Tris, n)
	}
	for _, i := range w.Idx {
		if int(i)*3 >= len(w.Verts) {
			t.Fatalf("index %d points past the %d vertices", i, len(w.Verts)/3)
		}
	}
}

// A built-in has to survive the trip it actually takes in the app: generated
// as a mesh, fed straight to the viewer's buffers. This is the round trip the
// STL encode-and-parse used to hide.
func TestBuiltInsLoadThroughTheMeshPath(t *testing.T) {
	for _, name := range []string{"module-1slot", "rack-filled", "cube", "lorenz"} {
		m, ok := STLModelByName(name)
		if !ok {
			t.Errorf("no built-in %q", name)
			continue
		}
		if err := setSTLFileMesh(m.Build(stlmodels.ViewerSeg)); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if stlFileTris == 0 || len(stlFileVerts) == 0 {
			t.Errorf("%s: loaded empty", name)
		}
	}
}

// A solid chosen after another one had the colors spread over the one before.
func TestTheColorsAreFittedToTheSolidChosen(t *testing.T) {
	mode, pending, seq := run.selectedMode, gradientRangePending, gradientRangeSeq
	defer func() { run.selectedMode, gradientRangePending, gradientRangeSeq = mode, pending, seq }()
	for mode, want := range map[string]bool{"stlfile": true, "lorenz": false} {
		run.selectedMode, gradientRangePending = mode, false
		func() {
			defer func() { _ = recover() }() //nolint:errcheck // Node has no GL to upload to, which comes after
			stlFileShow()
		}()
		if gradientRangePending != want {
			t.Errorf("on %s the colors are to be fitted again: %v", mode, gradientRangePending)
		}
	}
}
