package attractor

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/reveal"
)

func TestRevealBetweenWhichChannels(t *testing.T) {
	has := func(at ...int) func(int) bool {
		return func(i int) bool {
			for _, k := range at {
				if k == i {
					return true
				}
			}
			return false
		}
	}
	for _, c := range []struct {
		name, from, to string
		bay            int
		inside         bool
		has            func(int) bool
		first, second  int
	}{
		{"the bay's and the next", "video", "next", 0, false, has(0, 1, 4), 0, 1},
		{"one without a picture is passed over", "video", "next", 1, false, has(0, 1, 4), 1, 4},
		{"round to the first", "video", "next", 4, false, has(0, 1, 4), 4, 0},
		{"by number", "5", "2", 0, false, has(0, 1, 4), 4, 1},
		{"a number with nothing on", "3", "4", 0, false, has(0, 1, 4), 0, 1},
		{"a model inside has no window on itself", "1", "1", 0, true, has(0, 1, 4), 1, 4},
		{"only one", "video", "next", 0, false, has(0), 0, -1},
		{"none", "video", "next", 0, false, has(), -1, -1},
	} {
		if a, b := RevealBetween(c.from, c.to, c.bay, c.inside, c.has); a != c.first || b != c.second {
			t.Errorf("%s: %d and %d, want %d and %d", c.name, a, b, c.first, c.second)
		}
	}
}

func TestEveryRevealEffectHasItsPosition(t *testing.T) {
	if n := int(reveal.Brush) + 1; len(revealEffects) != n {
		t.Fatalf("%d positions and %d effects", len(revealEffects), n)
	}
	if RevealEffectOf("glass") != reveal.Glass || RevealEffectOf("") != reveal.Off {
		t.Error("the positions are not in order")
	}
}
