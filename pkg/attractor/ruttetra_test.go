package attractor

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/videoin"
)

func TestRuttEtraFigureColorsFollowTheColorsModule(t *testing.T) {
	knob := map[string]float64{RuttLines: 8, RuttDisplace: 1, RuttContrast: 1}
	scan := RuttEtraOf(func(id string) float64 { return knob[id] })
	l := scan.Scan(videoin.TestPicture(0, 64, 48, nil), nil)
	f, box := RuttEtraFigure(l, 1, 1, false)
	if f.Kind != FigureLines || len(f.Points) == 0 || len(f.Edges) == 0 || f.Colors != nil {
		t.Fatalf("gradient figure: %d points, %d edges, %d colors", len(f.Points), len(f.Edges), len(f.Colors))
	}
	if box[0][2] != -0.5 || box[1][0] <= 1 {
		t.Errorf("box %v", box)
	}
	if f, _ = RuttEtraFigure(l, 1, gradientSourceCamera, false); len(f.Colors) != len(f.Points) {
		t.Errorf("image figure: %d colors for %d points", len(f.Colors), len(f.Points))
	}
}

// Drawing the sound, the Colors module's note gives each line its own, and its
// video, which has no picture there, leaves the lines to the gradient.
func TestRuttEtraSoundColorsByNote(t *testing.T) {
	l := &videoin.RuttEtraLines{Vertices: make([]float32, 6), Indices: []uint16{0, 1}, Ages: []float32{0, 1}, Hues: []float32{0.25, 0.25}, Colors: make([][3]float32, 2), Aspect: 1}
	if f, _ := RuttEtraFigure(l, 1, gradientSourceNote, true); !f.Noted || f.Ages[0] != 0.25 || f.Colors != nil {
		t.Errorf("note: %v noted %v, %d colors", f.Ages, f.Noted, len(f.Colors))
	}
	if f, _ := RuttEtraFigure(l, 1, gradientSourceCamera, true); f.Noted || f.Ages[1] != 1 || f.Colors != nil {
		t.Errorf("video: %v noted %v, %d colors", f.Ages, f.Noted, len(f.Colors))
	}
}
