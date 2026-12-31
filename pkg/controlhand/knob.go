package controlhand

import (
	"math"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/encoder"
)

// Knob is how one dial answers a hand: what a notch, a detent and a turn do to
// its value.
type Knob struct {
	// Lo and Hi are its range as authored, and Step one step of it now.
	Lo, Hi, Step float64
	// Sweep is how many degrees it turns across the range, and Taper how that
	// travel is bent (Taper), as a potentiometer.
	Sweep, Taper float64
	// Detents is how many a turn has where it is an encoder, 0 for a
	// potentiometer.
	Detents int
	// Settings is how many settings it turns through where it is a selector kept
	// as a number, Lo the first of them, and 0 for a quantity.
	Settings int
	// FineCap says that it has a fine cap, whose steps are FineRatio of its own.
	FineCap bool
	// Lap holds a value where the knob's laps go, nil for one with stops.
	Lap func(v float64) float64
	// Notch is where a notch from old to v leaves it and Rest where it comes to
	// rest when let go, both nil but for a knob with an OFF under its range.
	Notch func(old, v float64) float64
	Rest  func(v float64) float64
	// Circle says that it is an angle in degrees, which goes round with the hand.
	Circle bool
}

// Circled is v on the circle from lo to hi.
func Circled(v, lo, hi float64) float64 {
	w := hi - lo
	return lo + math.Mod(math.Mod(v-lo, w)+w, w)
}

// Held is v kept where the knob can go.
func (k *Knob) Held(v float64) float64 {
	if k.Circle {
		return Circled(v, k.Lo, k.Hi)
	}
	if k.Lap != nil {
		return k.Lap(v)
	}
	return Clamp(v, k.Lo, k.Hi)
}

// Nudged is v after a notch of the wheel or an arrow key, on the fine cap a
// tenth of a step.
func (k *Knob) Nudged(v float64, up, fine bool) float64 {
	if k.Settings > 0 {
		return k.settingStepped(v, SelectorWheelStep(up), false)
	}
	if k.Circle {
		by := AngleNotch * 180 / math.Pi
		if fine {
			by *= FineRatio
		}
		if !up {
			by = -by
		}
		return k.Held(v + by)
	}
	to := Nudged(v, k.stepOf(fine), up)
	if k.Lap == nil && k.Notch != nil {
		to = k.Notch(v, to)
	}
	return k.Held(to)
}

// settingStepped is v moved dir settings along: round if wrap, or held.
func (k *Knob) settingStepped(v float64, dir int, wrap bool) float64 {
	at, _ := SelectorStepped(int(math.Round(v-k.Lo)), dir, k.Settings, wrap)
	return k.Lo + float64(at)
}

func (k *Knob) stepOf(fine bool) float64 {
	if fine {
		return k.Step * FineRatio
	}
	return k.Step
}

// quantumShare is the part of a step the value of a knob with a fine cap is
// kept to.
const quantumShare = 0.001

// Quantum is what the value of a knob of this step is kept to: the step, or
// under a fine cap a thousandth of it, so that the cap can move between steps.
func Quantum(step float64, fineCap bool) float64 {
	if fineCap {
		return step * quantumShare
	}
	return step
}

// Text is v on the knob's quantum, counted from the bottom of its range, as a
// browser keeps the value of a slider.
func (k *Knob) Text(v float64) string {
	if q := Quantum(k.Step, k.FineCap); q > 0 {
		v = k.Lo + math.Round((v-k.Lo)/q)*q
		if k.Lap == nil && v > k.Hi+q*1e-6 {
			v -= q // the last whole one
		}
	}
	// Twelve figures leave out what adding up tenths does to the last ones.
	v, _ = strconv.ParseFloat(strconv.FormatFloat(v, 'g', 12, 64), 64) //nolint:errcheck // it was just formatted
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// KnobTurn is a knob in a hand, from the press until it is let go.
type KnobTurn struct {
	knob    Knob
	fine    bool
	turned  float64 // a potentiometer's turn, 0 to 1
	setting SelectorTurn
	enc     encoder.Encoder
}

// KnobTurnStart is a press on knob k at value v, on its fine cap or not.
func KnobTurnStart(k Knob, v float64, fine bool) KnobTurn {
	t := KnobTurn{knob: k, fine: fine}
	t.enc.PerRev = k.Detents
	t.At(v)
	return t
}

// At says that the knob stands at v, whatever the hand did.
func (t *KnobTurn) At(v float64) { t.turned = TurnOf(t.knob.Taper, v, t.knob.Lo, t.knob.Hi) }

// Turned is where the knob at v is after the hand turned it by rad at nowMs, and
// whether that moved it: an encoder waits for a detent.
func (t *KnobTurn) Turned(v, rad, nowMs float64, fine bool) (float64, bool) {
	k := &t.knob
	if k.Circle {
		if fine || t.fine {
			rad *= FineRatio
		}
		return k.Held(v + rad*180/math.Pi), true
	}
	if k.Settings > 0 {
		t.setting.Add(rad * 180 / math.Pi)
		to := v
		for dir := t.setting.Step(k.Settings); dir != 0; dir = t.setting.Step(k.Settings) {
			to = k.settingStepped(to, dir, true)
		}
		return to, to != v
	}
	if k.Detents > 0 {
		if fine && !t.fine && !k.FineCap {
			// Whole steps only, as of a count: ten detents to a step.
			rad *= FineRatio
			fine = false
		}
		n := t.enc.Turn(rad, nowMs)
		return k.Held(v + float64(n)*k.stepOf(fine || t.fine)), n != 0
	}
	scale := 1.0
	if fine || t.fine {
		scale = FineRatio
	}
	t.turned = Clamp(DialTurned(t.turned, 0, 1, k.Sweep, rad, scale), 0, 1)
	return k.Held(ValueAt(k.Taper, t.turned, k.Lo, k.Hi)), true
}
