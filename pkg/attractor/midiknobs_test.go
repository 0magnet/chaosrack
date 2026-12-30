package attractor

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/midicontrol"
)

func TestMIDIViewKnobsHaveRanges(t *testing.T) {
	for i, id := range midicontrol.ViewKnobs {
		k, ok := MIDIViewKnob(i)
		if !ok || k.ID != id || math.Abs(k.At(0)-float64(k.Min)) > 1e-5 || math.Abs(k.At(midicontrol.Most)-float64(k.Max)) > 1e-5 || k.Max <= k.Min {
			t.Errorf("CC %d turns %v (%v), want %s", 21+i, k, ok, id)
		}
	}
	if k, ok := MIDIViewKnob(len(midicontrol.ViewKnobs)); ok {
		t.Errorf("one more turns %v", k)
	}
}

func TestMIDIModelKnobsPassOverWholeSteps(t *testing.T) {
	first, ok := MIDIModelKnob("lorenz", 0)
	if !ok || first.ID == "" {
		t.Fatal("CC 1 turns nothing of the Lorenz")
	}
	if k, ok := MIDIModelKnob("lorenz", 1000); ok {
		t.Errorf("the Lorenz has a knob %v", k)
	}
	if k, ok := MIDIModelKnob("no such model", 0); ok {
		t.Errorf("no model has a knob %v", k)
	}
}
