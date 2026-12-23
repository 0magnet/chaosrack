package keysynth

import (
	"strings"
	"testing"
)

func TestStateRoundTrip(t *testing.T) {
	if s := stateBase.State(); s != "" {
		t.Errorf("the sound the panel opens with has the state %q", s)
	}
	p := stateBase
	for _, n := range stateNumbers {
		*p.Field(n.id) = n.min + (n.max-n.min)/3
	}
	p.Shape, p.Restrike, p.LFO.Shape, p.LFO.Dest = ShapeOutline, RestrikeCut, "square", LFODestLevel
	p.Tuning.Scale, p.Tuning.Root = TuningMeantone, "cs"
	if got := ParamsOfState(p.State()); got != p {
		t.Errorf("read back as %+v, want %+v", got, p)
	}
	if got := ParamsOfState("syn-fm=NaN&nothing=1&syn-atk&syn-shape=what"); got != stateBase {
		t.Errorf("nonsense reads as %+v", got)
	}
	if got := ParamsOfState("syn-efbk=9").Room.Feedback; got != 0.95 {
		t.Errorf("a feedback past the knob's end is %v", got)
	}
}

// Every number a knob holds is in the state.
func TestStateHoldsEveryKnob(t *testing.T) {
	have := " "
	for _, n := range stateNumbers {
		have += n.id + " "
	}

	for _, p := range Presets {
		for id := range p.Set {
			if !strings.Contains(have, id+" ") {
				t.Errorf("%s is not in the state", id)
			}
		}
	}
}

func TestVelocityOf(t *testing.T) {
	for v := 1; v <= 127; v++ {
		if got := VelocityOf(VelocityGain(v)); got != v {
			t.Errorf("velocity %d reads back as %d", v, got)
		}
	}
}

func TestVoiceRoundTrip(t *testing.T) {
	p := ParamsOfState("")
	p.Brgt /= 2
	got, level := ParamsOfVoice(Voice(p, 0.35))
	if got != p || level != 0.35 {
		t.Errorf("a voice came back as %+v at %v", got, level)
	}
}
