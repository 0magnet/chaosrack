package keysynth

import "testing"

// The tracker rows play from middle C: Z is C4, M is B4, Q is C5 and P is E6.
func TestTrackerNotePlaysFromMiddleC(t *testing.T) {
	for key, want := range map[string]int{"z": 60, "s": 61, "m": 71, ",": 72, "q": 72, "2": 73, "p": 89} {
		if got, ok := TrackerNote(key); !ok || got != want {
			t.Errorf("%q plays %d %v, want %d", key, got, ok, want)
		}
	}
	if _, ok := TrackerNote("a"); ok {
		t.Error("a plays a note")
	}
}
