package attractor

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/controlhand"
)

func TestAnAngleGoesRoundAndIsReadAsTheViewsIs(t *testing.T) {
	for _, c := range []struct {
		deg  float64
		text string
	}{{0, "000"}, {37, "037"}, {-90, "270"}, {180, "180"}, {-180, "180"}, {-0.2, "000"}, {359.7, "000"}} {
		if got := AngleText(c.deg); got != c.text {
			t.Errorf("%v reads %s, want %s", c.deg, got, c.text)
		}
	}
	// The View's X at the same rate turns SpinPerUnit radians a second.
	if got, want := AngleTurned(170, 0.5, 1), 170+0.5*SpinPerUnit*180/math.Pi-360; math.Abs(got-want) > 1e-9 {
		t.Errorf("half a unit for a second went to %v, want %v", got, want)
	}
	for i, id := range InsideAngles {
		d := moduleInside.control(id)
		if d.Inner == nil || d.Inner.ID != InsideRates[i] || AngleRate(id) != InsideRates[i] {
			t.Errorf("%s has no speed", id)
		}
	}
}

// A turn of the hand is a turn of the angle, on past the ends, and a notch is that of
// the View's angle knobs.
func TestAnAnglesKnobIsAsTheHandTurnsIt(t *testing.T) {
	k := KnobHand(InsideX, RingSpec{turn: angleRing}, controlhand.Knob{Lo: -180, Hi: 180, Step: 1})
	turn := controlhand.KnobTurnStart(k, 170, false)
	v, moved := turn.Turned(170, math.Pi/6, 0, false)
	if !moved || math.Abs(v+160) > 1e-9 {
		t.Errorf("30 degrees on from 170 is %v", v)
	}
	if v, _ = turn.Turned(v, math.Pi/6, 0, true); math.Abs(v+157) > 1e-9 {
		t.Errorf("30 degrees with Shift from -160 is %v", v)
	}
	if v = k.Nudged(-178, false, false); math.Abs(v-177) > 1e-9 {
		t.Errorf("a notch down from -178 is %v", v)
	}
}
