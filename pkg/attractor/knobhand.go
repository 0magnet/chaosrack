package attractor

import (
	"math"
	"strings"

	"github.com/0magnet/chaosrack/pkg/controlhand"
)

// KnobHand is k, control id's knob, with the detents, the laps and the OFF that
// the page gives it: for a front end that has the knob's ring (ParseRing) and
// not the page's own records of it.
func KnobHand(id string, ring RingSpec, k controlhand.Knob) controlhand.Knob {
	if ring.sel {
		k.Settings, k.Step, k.FineCap = int(math.Round(k.Hi-k.Lo))+1, 1, false
		return k
	}
	if AngleRate(id) != "" {
		k.Circle = true
		return k
	}
	if ring.turn.kind != turnBounded {
		k.Lap = ring.turn.clamp
		if ring.turn == genFreqTurns {
			k.Detents = genFreqDetent
		}
	}
	if sp, ok := switchPotOf(id, k.Lo); ok {
		k.Notch, k.Rest = sp.step, sp.snap
	}
	return k
}

// Domain is the widest the value under the ring can be, its laps taken in, and
// false for a knob with stops.
func (r RingSpec) Domain() (lo, hi float64, laps bool) {
	if r.sel || r.turn.kind == turnBounded {
		return math.Inf(-1), math.Inf(1), false
	}
	lo, hi = r.turn.domain()
	return lo, hi, true
}

// switchPotOf is control id's detent, where it has one: an effect's OFF, or
// SCALE ILLUM's under a range from 0, lo being the bottom of its slider.
func switchPotOf(id string, lo float64) (switchPot, bool) {
	if d := ModuleControl(id); d != nil && d.OffApart {
		return switchPot{off: d.Min, low: d.Lowest()}, true
	}
	if strings.HasPrefix(id, "scope") && strings.HasSuffix(id, "-illum") {
		return switchPot{off: lo}, true
	}
	return switchPot{}, false
}
