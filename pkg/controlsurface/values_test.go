package controlsurface

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

func dial(lo, hi, step float64, value string) *racktui.Control {
	return &racktui.Control{ControlInfo: controlspec.ControlInfo{ID: "d", Label: "freq hz", Min: lo, Max: hi, Step: step, Def: lo}, Value: value}
}

func selector(value string) *racktui.Control {
	return &racktui.Control{ControlInfo: controlspec.ControlInfo{ID: "s", Label: "wave", IsSelect: true, SelectDef: "off"},
		Value: value, Options: []string{"off", "0", "1"}, Labels: []string{"off", "sine wave", "tri      3"}}
}

func TestADialsTurnIsItsShareOfItsTravel(t *testing.T) {
	for _, tc := range []struct {
		c    *racktui.Control
		want float64
	}{
		{dial(0, 100, 1, "25"), 0.25},
		{dial(-96, 120, 1, "120"), 1},
		{dial(0, 100, 1, "500"), 1},
		{dial(10, 20, 1, "nope"), 0},
		{selector("1"), 1},
		{selector(""), 0},
	} {
		if got := Turn(tc.c); got != tc.want {
			t.Errorf("Turn(%q of %v..%v) = %v, want %v", tc.c.Value, tc.c.Min, tc.c.Max, got, tc.want)
		}
	}
}

func TestATurnIsPutOnTheControlsStep(t *testing.T) {
	for _, tc := range []struct {
		c    *racktui.Control
		turn float64
		want string
	}{
		{dial(0, 100, 1, "0"), 0.333, "33"},
		{dial(0.001, 0.05, 0.001, "0"), 0.5, "0.026"},
		{dial(-1, 1, 0.05, "0"), 0.76, "0.5"},
		{dial(0, 10, 0, "0"), 0.25, "2.5"},
		{dial(0, 100, 1, "0"), 7, "100"},
		{selector("off"), 0.6, "0"},
		{selector("off"), 1, "1"},
	} {
		if got := ValueAtTurn(tc.c, tc.turn); got != tc.want {
			t.Errorf("ValueAtTurn(%v..%v step %v, %v) = %q, want %q", tc.c.Min, tc.c.Max, tc.c.Step, tc.turn, got, tc.want)
		}
	}
}

func TestDraggingUpOrRightTurnsClockwiseAndShiftIsFine(t *testing.T) {
	c := dial(0, 200, 1, "100")
	if got := Dragged(c, Turn(c), 0, -20, false); got != "120" {
		t.Errorf("20 up from 100 = %s, want 120", got)
	}
	if got := Dragged(c, Turn(c), 20, 0, false); got != "120" {
		t.Errorf("20 right from 100 = %s, want 120", got)
	}
	if got := Dragged(c, Turn(c), 0, 20, true); got != "98" {
		t.Errorf("20 down, fine, from 100 = %s, want 98", got)
	}
}

func TestAWheelStepsAndStopsAtTheEnds(t *testing.T) {
	if got := Stepped(dial(0, 100, 1, "99"), 3); got != "100" {
		t.Errorf("3 steps from 99 = %s", got)
	}
	if got := Stepped(dial(0, 1, 0.0001, "0.5"), 1); got != "0.51" {
		t.Errorf("a step of a fine control = %s, want a hundredth of its travel", got)
	}
	if got := Stepped(selector("0"), -5); got != "off" {
		t.Errorf("5 detents back = %s", got)
	}
}

func TestAPressTogglesSwitchesPinsAndSelectors(t *testing.T) {
	sw := &racktui.Control{ControlInfo: controlspec.ControlInfo{IsSwitch: true}, Value: "0"}
	if Toggled(sw) != "1" || Readout(sw) != "off" {
		t.Errorf("a switch off toggles to %q and reads %q", Toggled(sw), Readout(sw))
	}
	pin := dial(-1, 1, 0.05, "-0.5")
	if !SwitchOn(pin) || Toggled(pin) != "0" {
		t.Errorf("a pin at -0.5 is on %v and toggles to %q", SwitchOn(pin), Toggled(pin))
	}
	if Toggled(dial(-1, 1, 0.05, "0")) != "1" {
		t.Error("a pin out does not go in at full")
	}
	if Toggled(selector("1")) != "off" {
		t.Error("a selector's last option does not go round to its first")
	}
}

func TestReadoutsAndLegendsSayWhatThePageSays(t *testing.T) {
	if got := Readout(selector("0")); got != "sinewave" {
		t.Errorf("a selector reads %q, want its label run together", got)
	}
	if got := Readout(dial(0, 1, 0.001, "0")); got != "0.00" {
		t.Errorf("zero reads %q", got)
	}
	if got := Readout(dial(0, 1, 0.001, "0.005")); got != "0.005" {
		t.Errorf("a small value reads %q", got)
	}
	if got := Readout(dial(0, 20000, 1, "12345")); got != "12345" {
		t.Errorf("a dial reads %q", got)
	}
	if got := Legend(dial(0, 1, 0, "0")); got != "freqhz" {
		t.Errorf("a legend says %q", got)
	}
	if got := Readout(selector("1")); got != "tri" {
		t.Errorf("a label with a column after it reads %q", got)
	}
	if got := Default(selector("1")); got != "off" {
		t.Errorf("a selector's default is %q", got)
	}
}

// The page's wheel moves a knob a step a notch however fine the step, and a
// hue ring six degrees, round past 360.
func TestSteppedPageMovesAsThePagesWheel(t *testing.T) {
	fore := racktui.Control{ID: "model-fore", Min: -1, Max: 1, Step: 0.005, Value: "-1"}
	if got := SteppedPage(&fore, new(KnobHand(&fore)), 3, false); got != "-0.985" {
		t.Errorf("three fine notches on Fore make %s", got)
	}
	hue := racktui.Control{ID: "ck-color-base-hue", Max: 360, Step: 1, Value: "357"}
	if got := SteppedPage(&hue, nil, 1, false); got != "3" {
		t.Errorf("a notch past 357 makes %s", got)
	}
}

// The page's wheel steps a selector up toward its earlier options.
func TestSteppedPageStepsASelectorUpTowardItsFirst(t *testing.T) {
	sel := racktui.Control{ID: "bg-visual", IsSelect: true, Options: []string{"", "spectrogram", "xy"}, Value: ""}
	if got := SteppedPage(&sel, nil, 1, false); got != "" {
		t.Errorf("up from the first makes %q", got)
	}
	if got := SteppedPage(&sel, nil, -1, false); got != "spectrogram" {
		t.Errorf("down from the first makes %q", got)
	}
}
