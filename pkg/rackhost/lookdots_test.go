package rackhost

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// DOTS draws an embedding's path as points, as the page does.
func TestDotsDrawAnEmbeddingAsPoints(t *testing.T) {
	r, _ := toneRack(t, "takens")
	fig, _, _ := r.audioFigure("takens")
	if got, _ := r.look().dotted(fig, attractor.DrawOptions{}, true, false); got.Kind != attractor.FigurePath {
		t.Errorf("with DOTS off Takens is drawn as kind %v, not a path", got.Kind)
	}
	set(t, r, "use-points", "1")
	got, o := r.look().dotted(fig, attractor.DrawOptions{}, true, false)
	if got.Kind != attractor.FigurePoints || o.View.LineWidth != 2 {
		t.Errorf("with DOTS on Takens is drawn as kind %v, %d pixels across", got.Kind, o.View.LineWidth)
	}
	if len(got.Points) != len(fig.Points) {
		t.Errorf("DOTS draws %d of %d vertices", len(got.Points), len(fig.Points))
	}
}

// Line 1 is one pixel up to a full HD frame, as it is on the page.
func TestLineIsInThePagesPixelsUpToFullHD(t *testing.T) {
	for _, c := range []struct {
		line    float64
		w, want int
	}{{1, 640, 1}, {1, 1000, 1}, {1, 1920, 1}, {1, 3840, 2}, {4, 1920, 4}, {10, 200, 3}} {
		if got := lineWidth(c.line, c.w); got != c.want {
			t.Errorf("Line %v on a frame %d wide is %d pixels, not %d", c.line, c.w, got, c.want)
		}
	}
}

// A game's lines, and a model that is not drawn from sound, are left as they are.
func TestDotsLeaveAGameAndAFlowAlone(t *testing.T) {
	look, path := sceneLook{dots: true}, attractor.Figure{Kind: attractor.FigurePath}
	for _, of := range [][2]bool{{false, false}, {true, true}} {
		if got, _ := look.dotted(path, attractor.DrawOptions{}, of[0], of[1]); got.Kind != attractor.FigurePath {
			t.Errorf("audio %v, game %v: drawn as kind %v, not a path", of[0], of[1], got.Kind)
		}
	}
}
