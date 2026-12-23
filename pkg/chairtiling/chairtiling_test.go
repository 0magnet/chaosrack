package chairtiling

import (
	"testing"
)

// cells are a solid's seven cubes, by their low corners.
func (c Chair) cells() (out []Cell) {
	for i := range 8 {
		var low Cell
		if i == 7 {
			continue
		}
		p, q := c.Frame.Turned(Cell{i & 1, i >> 1 & 1, i >> 2}), c.Frame.Turned(Cell{i&1 + 1, i>>1&1 + 1, i>>2 + 1})
		for k := range low {
			low[k] = c.At[k] + min(p[k], q[k])
		}
		out = append(out, low)
	}
	return out
}

// The solids of a patch fill the big chair, each cube of it once and nothing
// outside it.
func TestPatchHasNoGapAndNoOverlap(t *testing.T) {
	for level := range 5 {
		solids := Patch(level)
		big := Chair{Frame: frameStraight, Level: level}
		filled := map[Cell]bool{}
		for _, s := range solids {
			for _, c := range s.cells() {
				if filled[c] {
					t.Fatalf("level %d: two solids at %v", level, c)
				}
				if !big.Holds(c) || !s.Holds(c) {
					t.Fatalf("level %d: %v is out of its chair", level, c)
				}
				filled[c] = true
			}
		}
		side := 2 << level
		if want := side * side * side / 8 * 7; len(filled) != want {
			t.Fatalf("level %d: %d cubes, want %d", level, len(filled), want)
		}
	}
}

// Every pyramid in the patch that faces another solid goes into a dent as deep.
func TestPatchFits(t *testing.T) {
	type spot struct{ base, out Cell }
	for level := 1; level < 5; level++ {
		heights := map[spot]int{}
		solids := Patch(level)
		for _, s := range solids {
			for _, p := range s.Pyramids() {
				heights[spot{p.Base, p.Out}] = p.Height
			}
		}
		met := 0
		for s, h := range heights {
			if o, ok := heights[spot{s.base, Cell{-s.out[0], -s.out[1], -s.out[2]}}]; ok {
				met++
				if o != -h {
					t.Fatalf("level %d: a pyramid of %d meets one of %d at %v", level, h, o, s.base)
				}
			}
		}
		// 8 on each face, of which the big chair has 24 for each of its own.
		if want := 8 * (24*len(solids) - 24<<(2*level)); met != want {
			t.Errorf("level %d: %d pyramids meet another, want %d", level, met, want)
		}
	}
}

// Of the 2388 ways two bare chairs can meet along a face, mirrored ones too,
// the pyramids leave 44 (Tsiokos, section 3.1, and Flicker, arXiv:2609.23783v2).
func TestFortyFourWaysToMeet(t *testing.T) {
	first := Chair{Frame: frameStraight}
	ways, legal := 0, 0
	for _, axis := range [][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
		for signs := range 8 {
			f := Frame{axis, [3]int{1 - 2*(signs&1), 1 - 2*(signs>>1&1), 1 - 2*(signs>>2)}}
			for i := range 9 * 9 * 9 {
				second := Chair{Frame: f, At: Cell{i%9 - 3, i/9%9 - 3, i/81 - 3}}
				over := false
				for _, c := range second.cells() {
					over = over || first.Holds(c)
				}
				if over {
					continue
				}
				if touch, fit := Fits(first, second); touch {
					ways++
					if fit {
						legal++
					}
				}
			}
		}
	}
	if ways != 2388 || legal != 44 {
		t.Errorf("%d ways to meet, %d of them fit, want 2388 and 44", ways, legal)
	}
}

// The tiling round a patch has the patch's own solids, reaches far enough for
// every shift, and has one solid at each place.
func TestTilingAroundPatch(t *testing.T) {
	for level := range 4 {
		around := TilingAround(level)
		for _, s := range Patch(level) {
			for _, c := range s.cells() {
				if got, ok := around.SolidAt(c); !ok || got != s {
					t.Fatalf("level %d: %v at %v, want %v", level, got, c, s)
				}
				for k := range c {
					for _, d := range []int{-ShiftMax, ShiftMax} {
						to := c
						to[k] += d
						if _, ok := around.SolidAt(to); !ok {
							t.Fatalf("level %d: nothing at %v", level, to)
						}
					}
				}
			}
		}
	}
}

// Laid over itself, moved along x as the SHIFT knob does, the tiling never
// meets its like everywhere, though a step of a high power of two comes ever
// closer. (Along the diagonal a piece this small can match whole.)
func TestNoShiftRepeats(t *testing.T) {
	around := TilingAround(LevelsMax)
	solids := Patch(LevelsMax)
	for x := 0; x <= ShiftMax; x++ {
		n := 0
		for _, s := range solids {
			if around.Repeats(s, Cell{x}) {
				n++
			}
		}
		want := map[int]int{0: 512, 4: 38, 8: 354, 12: 43, 16: 462}[x]
		if n != want {
			t.Errorf("moved by %d, %d of %d solids lie on their like, want %d", x, n, len(solids), want)
		}
	}
}
