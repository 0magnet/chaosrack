package controlhand

import (
	"math"
	"testing"
)

// The View module's position knobs turn a whole way round; the rest 270°.
func TestAKnobSweepsAsThePagesDoes(t *testing.T) {
	if SweepDeg("pan-x") != 360 || SweepDeg("globe-lat") != 270 {
		t.Error("the sweeps are not the page's")
	}
}

func TestAngleStepGoesTheShortWay(t *testing.T) {
	if d := AngleStep(3, -3); math.Abs(d-(2*math.Pi-6)) > 1e-12 {
		t.Errorf("AngleStep(3, -3) = %v", d)
	}
}

// A dial over its whole sweep crosses its whole range; the fine cap a tenth.
func TestADialsSweepSpansItsRange(t *testing.T) {
	if v := DialTurned(0, 0, 10, 270, 270*math.Pi/180, 1); math.Abs(v-10) > 1e-9 {
		t.Errorf("a whole sweep = %v, want 10", v)
	}
	if v := DialTurned(0, 0, 10, 270, 270*math.Pi/180, FineRatio); math.Abs(v-1) > 1e-9 {
		t.Errorf("a whole fine sweep = %v, want 1", v)
	}
}

func TestTheHueRingGoesRound(t *testing.T) {
	if h := HueNudged(357, 1); h != 3 {
		t.Errorf("357 up a notch = %v", h)
	}
	if h := HueNudged(2, -1); h != 356 {
		t.Errorf("2 down a notch = %v", h)
	}
	if h := HueAt(0, -10); h != 0 {
		t.Errorf("straight up = %v", h)
	}
	if h := HueAt(10, 0); h != 90 {
		t.Errorf("to the right = %v", h)
	}
}

// A whole turn passes through every option once.
func TestASelectorStepsADetentAtATime(t *testing.T) {
	var s SelectorTurn
	s.Add(360)
	n := 0
	for d := s.Step(4); d != 0; d = s.Step(4) {
		n += d
	}
	if n != 4 {
		t.Errorf("a turn stepped %d of 4", n)
	}
	if i, past := SelectorStepped(3, 1, 4, false); i != 3 || !past {
		t.Errorf("held at the end = %d, %v", i, past)
	}
	if i, past := SelectorStepped(3, 1, 4, true); i != 0 || !past {
		t.Errorf("round = %d, %v", i, past)
	}
	// From no option, held: the page goes to the last (knobs_js.go selStep).
	if i, past := SelectorStepped(-1, 1, 4, false); i != 3 || !past {
		t.Errorf("from no option = %d, %v", i, past)
	}
	if SelectorWheelStep(true) != -1 {
		t.Error("up should go to the earlier option")
	}
}
