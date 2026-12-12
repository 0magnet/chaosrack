package keysynth

// The Keys' range, A0 to C8, a piano's.
const (
	RangeLow  = 21
	RangeHigh = 108
)

// The computer keyboard's two tracker rows, each key a semitone up from the
// last. The low row's tail (, l .) overlaps the high row's first notes.
var (
	TrackerKeysLow  = []string{"z", "s", "x", "d", "c", "v", "g", "b", "h", "n", "j", "m", ",", "l", "."}
	TrackerKeysHigh = []string{"q", "2", "w", "3", "e", "4", "r", "5", "t", "6", "y", "7", "u", "i", "9", "o", "0", "p"}
)

// trackerOffset is each tracker key's semitones above the anchor.
var trackerOffset = func() map[string]int {
	m := map[string]int{}
	for i, k := range TrackerKeysLow {
		m[k] = i
	}
	for i, k := range TrackerKeysHigh {
		m[k] = 12 + i
	}
	return m
}()

// TrackerAnchor is the note the Z row's first key plays on keys from lo to
// hi: the C nearest the middle, an octave down if the Q row would run off the
// top, and never below lo.
func TrackerAnchor(lo, hi int) int {
	mid := (lo + hi) / 2
	a := mid - mid%12
	if a+24 > hi && a-12 >= lo {
		a -= 12
	}
	if a < lo {
		a = lo + (12-lo%12)%12
	}
	return a
}

// TrackerNote is the note the lowercase key plays on the Keys, and whether
// it plays one.
func TrackerNote(key string) (int, bool) {
	off, ok := trackerOffset[key]
	if !ok {
		return 0, false
	}
	midi := TrackerAnchor(RangeLow, RangeHigh) + off
	return midi, midi >= RangeLow && midi <= RangeHigh
}
