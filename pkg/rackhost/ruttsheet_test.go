package rackhost

import (
	"fmt"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// The native rack's Rutt-Etra makes the lines that the page does of the same sound
// (attractor/ruttsheet_test.go), each point in the same color.
func TestTheReliefOfASoundIsThePages(t *testing.T) {
	want, err := os.ReadFile("../attractor/testdata/ruttsheet.txt")
	if err != nil {
		t.Fatal(err)
	}
	r, c := idleRack(t, "ruttetra")
	insideControls(r)
	r.grid.offline = true
	set(t, r, attractor.InsideModel, "spectrogram", "gradient-colors", "5",
		attractor.RuttLines, "16", attractor.RuttDisplace, "0.8", attractor.RuttThresh, "0")
	looks(t, r, c, 0.2)
	scenePicture(t, r, 80, 60)
	r.mu.Lock()
	defer r.mu.Unlock()
	n := &r.videoIn.inside
	n.run = attractor.NewInsideModel("spectrogram")
	n.framed(r, attractor.Turn{})
	n.run.Set(n.knob(r))
	n.run.Sheet().ColorsSet(n.sheetGradient(r))
	if r.insideSheet() != n.run.Sheet() {
		t.Fatal("the Rutt-Etra does not scan the levels")
	}
	for at := range 480 {
		x := make([]float32, 800)
		for i := range x {
			now := float64(at*len(x)+i) / 48000
			for k, hz := range []float64{220, 1330, 5210, 12100} {
				x[i] += float32(0.2 * math.Mod(now*3+0.25*float64(k), 1) * math.Sin(2*math.Pi*hz*now))
			}
		}
		n.run.Hear(&attractor.GridModelFrame{Seconds: 1. / 60, Rate: 48000, Trail: 2, Steps: 1, Scale: 1, Fresh: [4][]float32{x, x, nil, nil}})
		n.run.Sheet().Listen(1. / 60)
	}
	fig, _ := r.ruttFigure()
	lines := strings.Split(strings.TrimSpace(string(want)), "\n")
	if len(fig.Points) != len(lines) || len(fig.Colors) != len(lines) {
		t.Fatalf("%d points and %d colors, want %d", len(fig.Points), len(fig.Colors), len(lines))
	}
	for i, p := range fig.Points {
		c := fig.Colors[i]
		if got := fmt.Sprintf("%.4f %.4f %.4f %.3f %.3f %.3f", p[0], p[1], p[2], c[0], c[1], c[2]); got != lines[i] {
			t.Fatalf("point %d is %q, want %q", i, got, lines[i])
		}
	}
}
