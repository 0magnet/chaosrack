package attractor

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/rasterview"
)

// A trail and a cloud of points are brighter where they come slowly, and the lines of a
// solid are even.
func TestATrailIsBrightWhereItIsSlow(t *testing.T) {
	pts := [][3]float64{{0, 0, 0}, {0.01, 0, 0}, {0.02, 0, 0}, {1, 1, 0}, {2, 0, 1}}
	for _, f := range []Figure{{Kind: FigurePath, Points: pts}, {Kind: FigurePoints, Points: pts}, {Kind: FigureLines, Points: pts, Edges: []uint16{0, 1, 2, 3}}} {
		got := rasterview.Lines{ModelsWanted: true}
		o := DrawOptions{Width: 64, Height: 64}
		o.View.Record = &got
		DrawFigure(f, 0, len(pts), o)
		if len(got.Models) != 1 {
			t.Fatalf("%v is recorded as %d models", f.Kind, len(got.Models))
		}
		d := got.Models[0].Mesh.Dwells
		if f.Kind == FigureLines {
			if d != nil {
				t.Errorf("the lines have the dwells %v", d)
			}
			continue
		}
		if len(d) != len(pts) || d[1] <= d[3] {
			t.Errorf("%v has the dwells %v", f.Kind, d)
		}
	}
}
