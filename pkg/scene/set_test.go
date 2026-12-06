//go:build !js

package scene

import (
	"math"
	"testing"
)

// checkSetShares checks every frame's shares are one or two scenes that
// add up to the whole, and returns the scenes on each frame.
func checkSetShares(t *testing.T, s *Set, frames int) [][]setPart {
	t.Helper()
	var all [][]setPart
	for g := range frames {
		parts := s.parts(g)
		var sum float64
		for _, p := range parts {
			sum += p.share
		}
		if len(parts) > 2 || math.Abs(sum-1) > 1e-9 {
			t.Fatalf("frame %d: %+v", g, parts)
		}
		all = append(all, parts)
	}
	return all
}

func TestSetFadesEachSceneIntoTheNext(t *testing.T) {
	s, err := NewSet(make([]*Player, 3), []int{10, 10, 10}, 4, false)
	if err != nil {
		t.Fatal(err)
	}
	if s.Frames() != 22 {
		t.Fatalf("one pass is %d frames, not 22", s.Frames())
	}
	all := checkSetShares(t, s, 30)
	want := map[int][]int{0: {0}, 5: {0}, 6: {0, 1}, 9: {0, 1}, 10: {1}, 12: {1, 2}, 21: {2}, 29: {2}}
	for g, scenes := range want {
		var got []int
		for _, p := range all[g] {
			got = append(got, p.i)
		}
		if len(got) != len(scenes) || got[0] != scenes[0] || got[len(got)-1] != scenes[len(scenes)-1] {
			t.Errorf("frame %d plays %v, not %v", g, got, scenes)
		}
	}
	if a, b := all[6][0].share, all[9][0].share; a <= b {
		t.Errorf("the first scene went from %v to %v across its fade out", a, b)
	}
	if _, err := NewSet(make([]*Player, 2), []int{10, 5}, 4, false); err == nil {
		t.Error("a scene shorter than its fades was taken")
	}
}

func TestSetCyclesBackToTheFirst(t *testing.T) {
	s, err := NewSet(make([]*Player, 3), []int{10, 10, 10}, 4, true)
	if err != nil {
		t.Fatal(err)
	}
	all := checkSetShares(t, s, 60)
	if len(all[0]) != 1 || all[0][0].i != 0 || all[0][0].share != 1 {
		t.Errorf("the first frame is %+v, not the first scene alone", all[0])
	}
	// The period is 18: frame 18 starts the second pass, the last scene
	// fading out as the first fades in.
	if p := all[18]; len(p) != 2 || p[0].i != 2 || p[1].i != 0 {
		t.Errorf("frame 18 is %+v", p)
	}
	if p := all[22]; len(p) != 1 || p[0].i != 0 {
		t.Errorf("frame 22 is %+v", p)
	}
	one, err := NewSet(make([]*Player, 1), []int{10}, 4, true)
	if err != nil {
		t.Fatal(err)
	}
	checkSetShares(t, one, 30)
}
