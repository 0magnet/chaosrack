package attractor

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// sweepRecorded records a knob turned from 0 to 1 between from and to
// seconds, a turn every 10 ms as a MIDI knob sends them, into keys.
func sweepRecorded(keys []scenekit.Key, from, to, was float64) []scenekit.Key {
	pass := -1.0
	for t := from; t <= to+1e-9; t += 0.01 {
		keys, pass = keysRecorded(keys, t, (t-from)/(to-from), was, pass, true)
	}
	return keys
}

func TestARecordedTurnPlaysBack(t *testing.T) {
	keys := sweepRecorded(nil, 2, 4, 0.7)
	if n := len(keys); n > 2*(4-2)/sceneKeysRecordStep+2 {
		t.Errorf("a 2 s turn wrote %d keys, more than one for each %v s", n, sceneKeysRecordStep)
	}
	for _, c := range []struct{ at, want float64 }{{0, 0.7}, {1.98, 0.7}, {2.5, 0.25}, {3, 0.5}, {3.5, 0.75}, {6, 1}} {
		if got := scenekit.Keys(c.at, keys...); math.Abs(got-c.want) > 0.03 {
			t.Errorf("at %v s the keys give %.3f, want %.3f", c.at, got, c.want)
		}
	}
}

func TestASecondPassReplacesOnlyWhatItPasses(t *testing.T) {
	// Linear keys, as recorded ones are: a pass splits their curve exactly.
	l := scenekit.CurveLinear
	old := []scenekit.Key{{At: 1, V: 0.2, Curve: l}, {At: 3, V: 0.9, Curve: l}, {At: 6, V: 0.4, Curve: l}}
	keys := sweepRecorded(old, 2, 4, 0)
	for _, key := range keys {
		if key.At > 2 && key.At < 4 && key.V == 0.9 {
			t.Errorf("the key at 3 s outlived the pass over it")
		}
	}
	if got := scenekit.Keys(1, keys...); got != 0.2 {
		t.Errorf("before the pass the keys give %v, want the old 0.2", got)
	}
	if got := scenekit.Keys(6, keys...); got != 0.4 {
		t.Errorf("after the pass the keys give %v, want the old 0.4", got)
	}
	// Just before the pass starts the old curve still plays.
	want := scenekit.Keys(1.95, old...)
	if got := scenekit.Keys(1.95, keys...); math.Abs(got-want) > 1e-9 {
		t.Errorf("just before the pass the keys give %v, want the old %v", got, want)
	}
}

func TestARestingKnobStartsANewPass(t *testing.T) {
	keys := sweepRecorded(nil, 1, 2, 0)
	keys = append(keys, scenekit.Key{At: 2.2, V: 0.3, Curve: scenekit.CurveLinear})
	// The knob turns again past the rest: the key between is kept.
	keys, _ = keysRecorded(keys, 2+sceneKeysTouchRest+0.1, 0.8, 1, 2, true)
	if got := scenekit.Keys(2.2, keys...); got != 0.3 {
		t.Errorf("a key the knob rested over gives %v, want 0.3", got)
	}
}

func TestATurnWhilePausedSetsOneKey(t *testing.T) {
	keys, at := keysRecorded(nil, 5, 0.6, 0.1, -1, false)
	if len(keys) != 1 || at != 5 || keys[0].V != 0.6 {
		t.Errorf("paused, a turn wrote %+v at %v, want one key of 0.6 at 5 s", keys, at)
	}
	keys, _ = keysRecorded(keys, 5.01, 0.4, 0.6, -1, false)
	if len(keys) != 1 || keys[0].V != 0.4 {
		t.Errorf("paused, a second turn at the same place left %+v, want one key of 0.4", keys)
	}
}
