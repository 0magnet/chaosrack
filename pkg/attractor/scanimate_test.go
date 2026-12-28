package attractor

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// scanimateDrawn is the machine's figure after seconds at its knobs' rests, but for
// those set.
func scanimateDrawn(seconds float64, source int, set map[string]float64) Figure {
	knob := func(id string) float64 {
		if v, ok := set[id]; ok {
			return v
		}
		v, _ := gridModelDefault(modelScanimate.Key, id)
		return v
	}
	s := &Scanimate{}
	s.Step(seconds, knob)
	s.Draw(ScanimateFrame{
		Words: "TWO WORDS", Rate: 48000, Source: source,
		Picture: func() *videoin.Frame { return videoin.TestPicture(0, 160, 120, nil) },
		Sound:   func(n int) (l, r []float32) { return make([]float32, n), make([]float32, n) },
	}, knob)
	return s.Figure(source)
}

func scanimateSame(a, b Figure) bool {
	for i, p := range a.Points {
		if p != b.Points[i] {
			return false
		}
	}
	return true
}

// It opens bent, stands still until RATE is turned, and stays on the tube's face.
func TestTheScanimateOpensBentAndStill(t *testing.T) {
	rest := scanimateDrawn(0, gradientSourceTrail, nil)
	for i, p := range rest.Points {
		if math.Abs(p[0]) > VideoPlaneHalfW || math.Abs(p[1]) > VideoPlaneHalfH {
			t.Fatalf("point %d is off the tube, at %v", i, p)
		}
	}
	straight := scanimateDrawn(0, gradientSourceTrail, map[string]float64{ScanimateAcross: 0, ScanimateUp: 0, ScanimateSize: 0})
	if scanimateSame(rest, straight) {
		t.Error("it opens straight")
	}
	if !scanimateSame(rest, scanimateDrawn(1.3, gradientSourceTrail, nil)) {
		t.Error("it moves by itself")
	}
	if scanimateSame(rest, scanimateDrawn(0.2, gradientSourceTrail, map[string]float64{ScanimateRate: 1})) {
		t.Error("RATE does not move it")
	}
	if !scanimateSame(straight, scanimateDrawn(0, gradientSourceTrail, map[string]float64{ScanimateWave: 3})) {
		t.Error("silence bends it")
	}
}

// The Colors module colors it: SRC's video has the picture's own colors, and its
// trail the brightness.
func TestTheScanimateIsColoredByTheColorsModule(t *testing.T) {
	video := map[string]float64{ScanimateArt: 1}
	if f := scanimateDrawn(0, linedraw.CameraSource, video); len(f.Colors) != len(f.Points) || len(f.Ages) != 0 {
		t.Errorf("%d colors and %d ages for %d points", len(f.Colors), len(f.Ages), len(f.Points))
	}
	f := scanimateDrawn(0, gradientSourceTrail, video)
	low, high := float32(1), float32(0)
	for i, a := range f.Ages {
		if f.Lights[i] > 0 && a != f.Lights[i] {
			t.Fatalf("point %d is as bright as %g and colored as %g", i, f.Lights[i], a)
		}
		low, high = min(low, a), max(high, a)
	}
	if high-low < 0.4 {
		t.Errorf("it is colored from %g to %g", low, high)
	}
}
