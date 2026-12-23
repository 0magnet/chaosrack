package attractor

import "testing"

// A bent dial's ring is lit as far round as its pointer is, and its mark reads
// back as it was written.
func TestABentRingFollowsItsPointer(t *testing.T) {
	r, ok := ParseRing(RingSpec{turn: turnSpec{kind: turnBounded, lo: 0, hi: 10}, taper: 2}.String())
	if !ok || r.taper != 2 || r.turn.hi != 10 {
		t.Fatalf("the mark reads back as %+v, %v", r, ok)
	}
	lit := 0
	for _, c := range r.Lights(2.5, 0, 21, 0) {
		if c >= 0 {
			lit++
		}
	}
	if lit != 11 {
		t.Errorf("a quarter of the range lights %d of 21, not half", lit)
	}
}
