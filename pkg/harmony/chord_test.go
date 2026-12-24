package harmony

import (
	"math"
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/beampath"
)

func TestScaleChordsAreOfTheKey(t *testing.T) {
	c := Scale{}
	for _, want := range []struct {
		scale Scale
		key   int
		notes []int
	}{
		{c, 60, []int{60, 64, 67}},
		{c, 61, []int{60, 64, 67}}, // a black key is the one below
		{c, 62, []int{62, 65, 69, 72}},
		{c, 71, []int{71, 74, 77}},
		{Scale{Tonic: 9, Minor: true}, 57, []int{57, 60, 64, 67}},
		{Scale{Tonic: 7}, 62, []int{62, 66, 69, 72}},
	} {
		if got := want.scale.Chord(want.key, len(want.notes)); !slices.Equal(got, want.notes) {
			t.Errorf("%+v key %d: %v, want %v", want.scale, want.key, got, want.notes)
		}
	}
}

// TestNextChordsAreOfTheKey goes from every chord there is, in every key: what
// follows is a chord of the key, and another one.
func TestNextChordsAreOfTheKey(t *testing.T) {
	for tonic := range Classes {
		for _, minor := range [2]bool{false, true} {
			s := Scale{tonic, minor}
			for root := range Classes {
				for _, kind := range [2]bool{false, true} {
					c := Triad{root, kind}
					next := s.Next(c)
					if len(next) == 0 {
						t.Errorf("%+v: nothing follows %+v", s, c)
					}
					for _, n := range next {
						if _, ok := s.has(n); !ok || n == c {
							t.Errorf("%+v: %+v follows %+v", s, n, c)
						}
					}
				}
			}
		}
	}
	if got, want := (Scale{}).Next(Triad{7, false}), []Triad{{0, false}, {9, true}}; !slices.Equal(got, want) {
		t.Errorf("after G in C: %v, want %v", got, want)
	}
}

// TestTriadAtFindsTheTriangleSeen points at the middle of every triangle that
// faces the viewer.
func TestTriadAtFindsTheTriangleSeen(t *testing.T) {
	to := NewTorus()
	project := func(p [3]float64) (x, y, near float64) {
		q := tipped(p)
		return 100 + 30*q[0], 100 - 30*q[1], q[2]
	}
	seen := 0
	for root := range Classes {
		for _, minor := range [2]bool{false, true} {
			c := Triad{root, minor}
			k := c.corners()
			middle := [2]float64{(k[0][0] + k[1][0] + k[2][0]) / 3, (k[0][1] + k[1][1] + k[2][1]) / 3}
			if got := triadOver(middle); got != c {
				t.Fatalf("the middle of %+v is in %+v", c, got)
			}
			x, y, near := project(to.at(middle, 0))
			if _, _, lifted := project(to.at(middle, 0.1)); lifted-near < 0.12 {
				continue // turned away, or edge on
			}
			seen++
			if got, ok := to.TriadAt(project, x, y); !ok || got != c {
				t.Errorf("at %+v: %+v %v", c, got, ok)
			}
		}
	}
	if seen < 6 {
		t.Errorf("only %d triangles seen", seen)
	}
	if _, ok := to.TriadAt(project, -500, 0); ok {
		t.Error("a triangle far off the torus")
	}
}

func TestChordHandKeepsWhatAnotherKeyHolds(t *testing.T) {
	var h ChordHand
	h.Down(60, []int{60, 64, 67})
	h.Down(64, []int{64, 67, 71})
	if got := h.Up(60); !slices.Equal(got, []int{60}) {
		t.Errorf("let go %v", got)
	}
	if got := h.Up(64); !slices.Equal(got, []int{64, 67, 71}) {
		t.Errorf("let go %v", got)
	}
	if got := h.Up(50); !slices.Equal(got, []int{50}) {
		t.Errorf("a key it was not told of: %v", got)
	}
}

// TestMarksAreOffByDefault has the helper add nothing until it is on.
func TestMarksAreOffByDefault(t *testing.T) {
	points := func(h KeyChord) int {
		to := NewTorus()
		to.Keyed = h
		to.Press([]int{60, 64, 67}, nil)
		to.Advance(1.0 / 60)
		var p beampath.Path
		to.Beam(&p)
		return len(p.Lights)
	}
	off, on := points(KeyChord{}), points(KeyChord{Notes: 3})
	if off == on {
		t.Error("no marks while the helper is on")
	}
	if one := (on - off) / 3; one < 3*2*netParts || math.Abs(float64(on-off-3*one)) > 6 {
		t.Errorf("%d points for three marks", on-off)
	}
}
