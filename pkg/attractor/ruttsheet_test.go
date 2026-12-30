package attractor

import (
	"flag"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/videoin"
)

// ruttSheetFile is what the Rutt-Etra makes of ruttSheetSound: on this package's page and,
// in pkg/rackhost, on the native rack.
const ruttSheetFile = "testdata/ruttsheet.txt"

var ruttSheetWrite = flag.Bool("ruttsheet", false, "write "+ruttSheetFile)

// ruttSheetSound is frame n of the sound, a chord that swells and stops.
func ruttSheetSound(n int) []float32 {
	x := make([]float32, 800)
	for i := range x {
		at := float64(n*len(x)+i) / 48000
		for k, hz := range []float64{220, 1330, 5210, 12100} {
			x[i] += float32(0.2 * math.Mod(at*3+0.25*float64(k), 1) * math.Sin(2*math.Pi*hz*at))
		}
	}
	return x
}

// ruttSheetText is where each point is and how it is colored.
func ruttSheetText(l *videoin.RuttEtraLines) string {
	var b strings.Builder
	for i, c := range l.Colors {
		fmt.Fprintf(&b, "%.4f %.4f %.4f %.3f %.3f %.3f\n", l.Vertices[3*i], l.Vertices[3*i+1], l.Vertices[3*i+2], c[0], c[1], c[2])
	}
	return b.String()
}

// ruttSheetPlayed is the spectrogram inside after eight seconds of it, on MAP heat.
func ruttSheetPlayed(t *testing.T) *GridModel {
	t.Helper()
	g := NewInsideModel(modelSpectrogram.Key)
	for n := range 480 {
		x := ruttSheetSound(n)
		g.Set(InsideKnob(g.Model))
		g.Hear(&GridModelFrame{Seconds: 1. / 60, Rate: 48000, Trail: 2, Steps: 1, Scale: 1, Fresh: [4][]float32{x, x, nil, nil}})
		g.Sheet().Listen(1. / 60)
	}
	return g
}

func ruttSheetCheck(t *testing.T, got string) {
	t.Helper()
	if *ruttSheetWrite {
		if err := os.WriteFile(ruttSheetFile, []byte(got), 0o644); err != nil { //nolint:gosec // a test's picture
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(ruttSheetFile)
	if err != nil {
		t.Fatal(err)
	}
	a, b := strings.Split(got, "\n"), strings.Split(string(want), "\n")
	if len(a) != len(b) {
		t.Fatalf("%d points, want %d", len(a)-1, len(b)-1)
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("point %d is %q, want %q", i, a[i], b[i])
		}
	}
}

// The same sound makes the same lines wherever the rack runs.
func TestTheReliefOfASoundIsTheFiles(t *testing.T) {
	scan := RuttEtraOf(func(id string) float64 {
		return map[string]float64{RuttLines: 16, RuttDisplace: 0.8, RuttContrast: 1}[id]
	})
	ruttSheetCheck(t, ruttSheetText(ruttSheetPlayed(t).Sheet().Scan(scan, false, nil)))
}
