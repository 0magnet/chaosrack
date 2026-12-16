package keysynth

import "testing"

func TestStealIndex(t *testing.T) {
	gone := []bool{false, false, true, true}
	if i := StealIndex(len(gone), func(i int) bool { return gone[i] }); i != 2 {
		t.Fatalf("stole %d, want the oldest let go, 2", i)
	}
	if i := StealIndex(3, func(int) bool { return false }); i != 0 {
		t.Fatalf("stole %d with every note held, want the oldest, 0", i)
	}
}
