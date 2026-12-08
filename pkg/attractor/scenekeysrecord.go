package attractor

import (
	"math"
	"slices"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

const (
	// sceneKeysTouchRest is how long a knob may rest, in seconds of the
	// scene, before its next turn starts a new pass over its keys.
	sceneKeysTouchRest = 0.5
	// sceneKeysRecordStep is the least time between two recorded keys.
	sceneKeysRecordStep = 0.05
)

// keysRecorded is keys with a knob's turn to v at t written in, and the time
// of the key that holds v. pass is that time from the turn before, or
// negative, and was the knob's value before the turn. A turn that goes on
// from the one before replaces the keys it passes over, as a pass of
// automation does. A new pass, when playing, first holds the value before it.
func keysRecorded(keys []scenekit.Key, t, v, was, pass float64, playing bool) ([]scenekit.Key, float64) {
	if pass >= 0 && t >= pass && t-pass <= sceneKeysTouchRest {
		keys = slices.DeleteFunc(keys, func(key scenekit.Key) bool { return key.At > pass && key.At <= t })
		if t-pass < sceneKeysRecordStep {
			if i := slices.IndexFunc(keys, func(key scenekit.Key) bool { return key.At == pass }); i >= 0 {
				keys[i].V = v
				return keys, pass
			}
		}
	} else {
		hold := t - sceneKeysRecordStep/5
		before := was
		if len(keys) > 0 {
			before = scenekit.Keys(hold, keys...)
		}
		playing = playing && hold > 0
		keys = slices.DeleteFunc(keys, func(key scenekit.Key) bool {
			if playing {
				return key.At > hold && key.At < t+sceneKeysRecordStep
			}
			return math.Abs(key.At-t) < sceneKeysRecordStep
		})
		if playing {
			keys = append(keys, scenekit.Key{At: hold, V: before, Curve: scenekit.CurveStep})
		}
	}
	keys = append(keys, scenekit.Key{At: t, V: v, Curve: scenekit.CurveLinear})
	slices.SortFunc(keys, func(a, b scenekit.Key) int { return cmpFloat(a.At, b.At) })
	return keys, t
}

func cmpFloat(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}
