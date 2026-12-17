package attractor

import "testing"

func TestAChordIsItsSmallWholeRatio(t *testing.T) {
	for _, c := range []struct {
		name    string
		notes   []int
		a, b, c int
	}{
		{"major triad", []int{60, 64, 67}, 4, 5, 6},
		{"minor triad", []int{57, 60, 64}, 10, 12, 15},
		{"major, any order and doubled", []int{67, 60, 64, 60}, 4, 5, 6},
		{"one note", []int{62}, 1, 1, 2},
		{"a fifth", []int{60, 67}, 2, 3, 4},
		{"an octave", []int{48, 60}, 1, 2, 2},
		{"a seventh chord keeps its lowest three", []int{60, 64, 67, 71}, 4, 5, 6},
	} {
		a, b, cc, ok := LissajousChord(c.notes)
		if !ok || a != c.a || b != c.b || cc != c.c {
			t.Errorf("%s %v is %d:%d:%d (%v), want %d:%d:%d", c.name, c.notes, a, b, cc, ok, c.a, c.b, c.c)
		}
	}
	if _, _, _, ok := LissajousChord(nil); ok {
		t.Error("no notes made a chord")
	}
	// A cluster has no small ratio: it still comes back, every number at most 20.
	a, b, c, ok := LissajousChord([]int{60, 61, 62})
	if !ok || a > LissajousChordMax || b > LissajousChordMax || c > LissajousChordMax || a < 1 {
		t.Errorf("a cluster is %d:%d:%d (%v)", a, b, c, ok)
	}
	// Notes four octaves apart fold under the cap.
	if a, b, c, ok := LissajousChord([]int{36, 100}); !ok || b > LissajousChordMax || c > LissajousChordMax {
		t.Errorf("a wide interval is %d:%d:%d", a, b, c)
	}
}

// The KEYS switch draws the chord, keeps it when the keys let go, and gives
// the knobs back when it is off.
func TestTheBeamFollowsTheKeys(t *testing.T) {
	l := NewLissajousBeam()
	l.Follow(true, nil)
	if a, b, c := l.Ratios(); a != 3 || b != 2 || c != 5 {
		t.Errorf("no chord yet draws %v:%v:%v, want the knobs' 3:2:5", a, b, c)
	}
	l.Follow(true, []int{57, 60, 64})
	l.Follow(true, nil)
	if a, b, c := l.Ratios(); a != 10 || b != 12 || c != 15 {
		t.Errorf("after a minor chord the beam draws %v:%v:%v", a, b, c)
	}
	l.Follow(false, []int{57, 60, 64})
	if a, b, c := l.Ratios(); a != 3 || b != 2 || c != 5 {
		t.Errorf("off, the beam draws %v:%v:%v", a, b, c)
	}
}
