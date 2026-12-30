package subcmds

import (
	"math"
	"path/filepath"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// Every model render lists has to draw something, in every output it
// writes. This is --check plus the writers the check does not exercise.
func TestEveryDrawableModelDraws(t *testing.T) {
	old := renderPts
	renderPts = 2000
	t.Cleanup(func() { renderPts = old })
	for _, k := range drawableKeys() {
		f, err := figureFor(k)
		if err != nil {
			t.Fatalf("%s: listed by models but not drawable: %v", k, err)
		}
		dx, dy, dz := attractor.Extent(f.Points)
		if math.Max(dx, math.Max(dy, dz)) == 0 {
			t.Errorf("%s: no extent", k)
		}
	}
}

func TestFigureWriters(t *testing.T) {
	old := [3]int{renderW, renderH, renderFrames}
	renderW, renderH, renderFrames = 64, 64, 3
	t.Cleanup(func() { renderW, renderH, renderFrames = old[0], old[1], old[2] })
	dir := t.TempDir()
	for _, k := range []string{"henon", "polyhedron", "globe", "lissajou"} {
		f, err := figureFor(k)
		if err != nil {
			t.Fatal(err)
		}
		for _, ext := range []string{".png", ".svg"} {
			if err := writeFigure(filepath.Join(dir, k+ext), f); err != nil {
				t.Errorf("%s%s: %v", k, ext, err)
			}
		}
		for _, ext := range []string{".gif", ".svg"} {
			if err := writeFigureAnimation(filepath.Join(dir, k+"-anim"+ext), f); err != nil {
				t.Errorf("%s animated %s: %v", k, ext, err)
			}
		}
	}
}

func TestMapRevealGrows(t *testing.T) {
	f, err := figureFor("henon")
	if err != nil {
		t.Fatal(err)
	}
	if a, b := figureReveal(f, 0, 4), figureReveal(f, 3, 4); a >= b || b != len(f.Points) {
		t.Errorf("reveal %d then %d of %d", a, b, len(f.Points))
	}
	w, err := figureFor("polyhedron")
	if err != nil {
		t.Fatal(err)
	}
	if figureReveal(w, 0, 4) != len(w.Points) {
		t.Error("a wireframe should be whole in every frame")
	}
}

// A figure that fills in only grows, and stands whole at the loop's end and
// across the seam.
func TestFillGrowsToTheWholeFigure(t *testing.T) {
	was, frames := renderFill, renderFrames
	t.Cleanup(func() { renderFill, renderFrames = was, frames })
	renderFill, renderFrames = true, 96
	last := 0
	for i := range 96 + seamFrames(96) {
		lo, hi := frameSpan(6000, i, 96+seamFrames(96))
		if lo != 0 || hi < last || hi < 2 {
			t.Fatalf("frame %d shows %d to %d after %d", i, lo, hi, last)
		}
		if i >= 72 && hi != 6000 {
			t.Fatalf("frame %d shows %d of 6000 points", i, hi)
		}
		last = hi
	}
}
