package controlhand

import (
	"math"
	"strings"
)

// tapers are the knobs whose useful settings are a small part of their range,
// and how that part is given more of the travel: the share of the range is
// the share of the travel to this power, as on a volume control's track. Only
// where the hand and the pointer are for a value changes. The value is what it
// was, to every link, preset and program that sets it.
//
// The powers are from how much each twentieth of the range changes the sound:
// half of the change is then about half way round, rounded to 2 or 3. TRAIL and
// POINTS are encoders, a step a click, and only their rings are bent.
var tapers = map[string]float64{
	"syn-atk": 3, "syn-dec": 3, "syn-rel": 3, "syn-fdec": 3, "syn-idec": 3, "syn-ndec": 2,
	"syn-brgt": 3, "syn-dark": 3, "syn-vsiz": 3, "syn-crat": 2, "syn-tilt": 2,
	"tm-decay":     2,
	"trail-slider": 4, "dash-duty": 3,
}

// Taper is the power knob id's travel is bent by, 1 for a straight one.
func Taper(id string) float64 {
	if p, ok := tapers[id]; ok {
		return p
	}
	switch {
	case strings.HasPrefix(id, "gen-") && (strings.HasSuffix(id, "-atk") || strings.HasSuffix(id, "-dcy")):
		return 3
	case strings.HasPrefix(id, "drm-") && strings.HasSuffix(id, "-dec"):
		return 2
	}
	return 1
}

// TurnOf is how far round a knob over lo..hi is at v, 0 at its left stop and 1
// at its right.
func TurnOf(taper, v, lo, hi float64) float64 {
	if !(hi > lo) {
		return 0
	}
	t := Clamp((v-lo)/(hi-lo), 0, 1)
	if taper == 1 {
		return t
	}
	return math.Pow(t, 1/taper)
}

// ValueAt is the value of a knob over lo..hi at turn, the other way round.
func ValueAt(taper, turn, lo, hi float64) float64 {
	turn = Clamp(turn, 0, 1)
	if taper != 1 {
		turn = math.Pow(turn, taper)
	}
	return lo + turn*(hi-lo)
}
