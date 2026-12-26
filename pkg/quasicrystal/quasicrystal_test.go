package quasicrystal

import (
	"math"
	"math/rand/v2"
	"testing"
)

// Every place well inside the rim is in one tile and one only, wherever the slice
// is.
func TestTheTilesFitWithNoGapOrOverlap(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // the same places every time
	for form, name := range FormNames {
		of := &tilings[form]
		for _, shift := range []float64{0, 0.31, 0.77, 1} {
			s := Shape{Form: form, Cells: 8, Shift: shift}
			offsets, tiles := s.offsets(of), s.Tiles()
			for range 400 {
				var x point
				for k := range of.dims {
					x[k] = (2*random.Float64() - 1) * (s.cells() - 2) / math.Sqrt(float64(of.dims))
				}
				in := 0
				for _, tile := range tiles {
					if tile.holds(of, offsets, x) {
						in++
					}
				}
				if in != 1 {
					t.Fatalf("%s shifted %.2f: %v is in %d tiles of %d", name, shift, x, in, len(tiles))
				}
			}
		}
	}
}

func (t Tile) holds(of *tiling, offsets [waysMax]float64, x point) bool {
	x = added(x, scaled(of.corner(t.At, offsets), -1))
	ways := [3]point{2: {0, 0, 1}}
	for k := range of.dims {
		ways[k] = of.ways[t.Edges[k]]
	}
	volume := dot(ways[0], cross(ways[1], ways[2]))
	for k := range of.dims {
		if along := dot(x, cross(ways[(k+1)%3], ways[(k+2)%3])) / volume; along < 0 || along >= 1 {
			return false
		}
	}
	return true
}

// size is a tile's area or volume, which tells the kinds apart.
func (t Tile) size(of *tiling) float64 {
	c := point{0, 0, 1}
	if of.dims == 3 {
		c = of.ways[t.Edges[2]]
	}
	return math.Abs(dot(of.ways[t.Edges[0]], cross(of.ways[t.Edges[1]], c)))
}

func TestTheTilesAreTheKindsNamed(t *testing.T) {
	for form, want := range map[int]struct {
		kinds int
		ratio float64 // of the larger kind to the smaller
	}{
		Penrose: {2, math.Phi}, Octagonal: {2, math.Sqrt2 / 2}, Dodecagonal: {3, 0}, Icosahedral: {2, math.Phi},
	} {
		of := &tilings[form]
		s := Shape{Form: form, Cells: CellsMax}
		kinds := map[int]int{}
		for _, tile := range s.Tiles() {
			kinds[int(math.Round(1000*tile.size(of)))]++
		}
		t.Logf("%s: %v", FormNames[form], kinds)
		if len(kinds) != want.kinds {
			t.Errorf("%s has %d kinds of tile, want %d", FormNames[form], len(kinds), want.kinds)
		}
		if want.ratio == 0 {
			continue
		}
		large, small := 0, 0
		for size, n := range kinds {
			if size > 800 && form != Icosahedral || form == Icosahedral && size > 600 {
				large += n
			} else {
				small += n
			}
		}
		if got := float64(large) / float64(small); math.Abs(got-want.ratio) > 0.12 {
			t.Errorf("%s has %.3f of the larger tile to the smaller, want %.3f", FormNames[form], got, want.ratio)
		}
	}
}

// Penrose's tiling is the one whose corners are at four heights of the grid (de
// Bruijn), and it stays so as the slice is moved.
func TestPenrosesTilingHasFourHeights(t *testing.T) {
	for _, shift := range []float64{0, 0.4, 0.9} {
		heights := map[int]bool{}
		for _, tile := range (Shape{Form: Penrose, Cells: CellsMax, Shift: shift}).Tiles() {
			for c := range 4 {
				sum := 0
				for _, n := range tile.corner(c) {
					sum += int(n)
				}
				heights[sum] = true
			}
		}
		if len(heights) != 4 {
			t.Errorf("shifted %.1f, %d heights: %v", shift, len(heights), heights)
		}
	}
}

func TestTheyAreDrawn(t *testing.T) {
	for form, name := range FormNames {
		for _, cells := range []float64{1, 4, CellsMax} {
			for _, apart := range []float64{0, 0.2} {
				l := Draw(Shape{Form: form, Cells: cells, Apart: apart, Roof: 0.5})
				if len(l.Indices) == 0 || len(l.Vertices)/3 > 1<<16 {
					t.Fatalf("%s at %g cells: %d vertices", name, cells, len(l.Vertices)/3)
				}
				if apart == 0 {
					// All the tiles are one piece, so a corner shared is one vertex.
					t.Logf("%s at %g cells: %d vertices, %d edges", name, cells, len(l.Vertices)/3, len(l.Indices)/2)
				}
			}
		}
	}
}

func BenchmarkDraw(b *testing.B) {
	for form, cells := range map[int]float64{Penrose: 8, Icosahedral: 3} {
		b.Run(FormNames[form], func(b *testing.B) {
			for b.Loop() {
				Draw(Shape{Form: form, Cells: cells})
			}
		})
	}
}
