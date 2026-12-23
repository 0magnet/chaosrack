package chairtiling

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

// The beam draws each edge of a chair once.
func TestChairStrokesAreItsEdges(t *testing.T) {
	left := map[[2]int]int{}
	for _, e := range chairEdges {
		left[e]++
	}
	for _, s := range chairStrokes {
		if left[s] == 0 {
			s[0], s[1] = s[1], s[0]
		}
		left[s]--
	}
	for e, n := range left {
		if n != 0 {
			t.Errorf("edge %v is drawn %d times", e, 1-n)
		}
	}
}

// At every setting the picture holds the figure from all sides, and one path is
// not too long to draw.
func TestBeamStaysInThePicture(t *testing.T) {
	var path beampath.Path
	for levels := 0; levels <= LevelsMax; levels++ {
		for lit := 0; lit <= levels; lit++ {
			for _, spread := range []float64{0, 1} {
				b := NewBlocks()
				b.Levels, b.Lit, b.Spread, b.Marks = levels, lit, spread, true
				b.Beam(&path)
				if n := path.Len(); n > 65535 || n < 21 {
					t.Errorf("levels %d, lit %d: %d places", levels, lit, n)
				}
				for i := range path.Len() {
					v := path.Vertices[4*i:]
					if r := math.Sqrt(float64(v[0]*v[0] + v[1]*v[1] + v[2]*v[2])); r > 1.15*Extent || !(v[3] >= 0 && v[3] <= 1) {
						t.Fatalf("levels %d, lit %d, spread %v: a place %v out, colored %v", levels, lit, spread, r, v[3])
					}
				}
			}
		}
	}
}

// Laid over itself, moved, the tiling meets its like at more solids after a step of
// a higher power of two, and never at all of them.
func TestShiftLightsWhatRepeats(t *testing.T) {
	b := NewBlocks()
	for shift, want := range map[int]int{0: 0, 1: 0, 4: 6, 8: 42} {
		b.Shift = shift
		if solids, repeating := b.Counts(); solids != 64 || repeating != want {
			t.Errorf("moved by %d, %d of %d lie on their like, want %d of 64", shift, repeating, solids, want)
		}
	}
}
