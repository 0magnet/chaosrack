package attractor

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/videoin"
)

func TestRuttEtraFigureColorsOnlyForImage(t *testing.T) {
	knob := map[string]float64{RuttLines: 8, RuttDisplace: 1, RuttContrast: 1}
	scan := RuttEtraOf(func(id string) float64 { return knob[id] })
	l := scan.Scan(videoin.TestPicture(0, 64, 48, nil), nil)
	f, box := RuttEtraFigure(l, 1, false)
	if f.Kind != FigureLines || len(f.Points) == 0 || len(f.Edges) == 0 || f.Colors != nil {
		t.Fatalf("gradient figure: %d points, %d edges, %d colors", len(f.Points), len(f.Edges), len(f.Colors))
	}
	if box[0][2] != -0.5 || box[1][0] <= 1 {
		t.Errorf("box %v", box)
	}
	if f, _ = RuttEtraFigure(l, 1, true); len(f.Colors) != len(f.Points) {
		t.Errorf("image figure: %d colors for %d points", len(f.Colors), len(f.Points))
	}
}
