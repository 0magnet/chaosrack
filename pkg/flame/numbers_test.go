package flame

import "testing"

// Every form on its way to the next has room for its maps on the card, and the
// variations are as many as its shader has numbers for, three times four.
func TestNumbersHaveRoom(t *testing.T) {
	for i := range Forms {
		s := ShapeDefault()
		s.Form, s.Morph = i, 0.5
		if g := gameOf(s); len(g.steps) > NumbersMaps {
			t.Errorf("%s has %d maps on its way", FormNames[i], len(g.steps))
		}
		if n := NumbersOf(s); n.Shift[4*NumbersMaps-1] <= 1 {
			t.Errorf("%s: the last map can be missed", FormNames[i])
		}
	}
	if variationCount != 12 {
		t.Errorf("%d variations", variationCount)
	}
}
