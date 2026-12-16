package drumkit

import (
	"math"
	"testing"
)

func rms(x []float32) float64 {
	if len(x) == 0 {
		return 0
	}
	s := 0.0
	for _, v := range x {
		s += float64(v) * float64(v)
	}
	return math.Sqrt(s / float64(len(x)))
}

func TestRenderEveryNoteSoundsAndDecays(t *testing.T) {
	p := Default()
	for note := range gm {
		x := Render(note, p, 48000)
		if len(x) == 0 {
			t.Fatalf("note %d: no samples", note)
		}
		peak := 0.0
		for _, v := range x {
			if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
				t.Fatalf("note %d: %v in the samples", note, v)
			}
			peak = max(peak, math.Abs(float64(v)))
		}
		if peak < 0.05 || peak > 2 {
			t.Errorf("note %d: peak %.3f, want 0.05..2", note, peak)
		}
		tenth := len(x) / 10
		head, end := rms(x[:tenth]), rms(x[len(x)-tenth:])
		if end > head/10 {
			t.Errorf("note %d: last tenth rms %.4f against first %.4f, it does not die away", note, end, head)
		}
	}
}

func TestRenderUnknownNote(t *testing.T) {
	if x := Render(20, Default(), 48000); x != nil {
		t.Fatalf("note 20 rendered %d samples", len(x))
	}
}

func TestDecayKnobLengthens(t *testing.T) {
	p := Default()
	short := len(Render(46, p, 48000))
	p.Decay[GroupHat] = 2
	long := len(Render(46, p, 48000))
	if long < short*19/10 {
		t.Fatalf("hat at dec 2 is %d samples, at dec 1 %d", long, short)
	}
}

// zeroCrossings counts the sign changes in x, a measure of its pitch.
func zeroCrossings(x []float32) int {
	n := 0
	for i := 1; i < len(x); i++ {
		if (x[i-1] < 0) != (x[i] < 0) {
			n++
		}
	}
	return n
}

func TestTuneKnobRaisesTom(t *testing.T) {
	p := Default()
	low := Render(45, p, 48000)[2400:4800]
	p.Tune[GroupTom] = 12
	high := Render(45, p, 48000)[2400:4800]
	a, b := zeroCrossings(low), zeroCrossings(high)
	if b < a*17/10 {
		t.Fatalf("an octave up crosses zero %d times, the tom as set %d", b, a)
	}
}

func TestPadsKeypadAndFieldsAreInTheKit(t *testing.T) {
	for _, n := range Pads {
		if _, ok := HitOf(n); !ok {
			t.Errorf("pad %d has no hit", n)
		}
	}
	if len(Pads)%PadColumns != 0 {
		t.Errorf("%d pads do not fill rows of %d", len(Pads), PadColumns)
	}
	for code, n := range Keypad {
		if _, ok := HitOf(n); !ok {
			t.Errorf("keypad %s plays %d, not in the kit", code, n)
		}
	}
	for _, code := range []string{"Numpad0", "Numpad9", "NumpadDecimal", "NumpadAdd", "NumpadSubtract", "NumpadMultiply", "NumpadDivide", "NumpadEnter"} {
		if _, ok := KeypadNote(code); !ok {
			t.Errorf("%s plays nothing", code)
		}
	}
	if _, ok := KeypadNote("KeyZ"); ok {
		t.Error("KeyZ plays a drum: the letters are the piano's")
	}
	p := Default()
	for g := range GroupCount {
		if p.Field(TuneID(g)) != &p.Tune[g] || p.Field(DecayID(g)) != &p.Decay[g] {
			t.Errorf("group %d's knobs are not its fields", g)
		}
	}
	if p.Field(LevelID) != &p.Level || p.Field("drm-nothing") != nil {
		t.Error("Field misreads the level or an unknown id")
	}
}

func TestVelocityGain(t *testing.T) {
	if VelocityGain(127) != 1 || VelocityGain(0) != 0 {
		t.Fatal("velocity ends are not 0 and 1")
	}
	if a, b := VelocityGain(40), VelocityGain(80); !(a < b) {
		t.Fatalf("velocity 40 gives %v, 80 gives %v", a, b)
	}
}

func TestChokes(t *testing.T) {
	if c := Chokes(42); len(c) != 1 || c[0] != 46 {
		t.Fatalf("closed hat chokes %v", c)
	}
	if Chokes(36) != nil {
		t.Fatal("the kick chokes something")
	}
}

func TestPadLabelsAndKeypadKeys(t *testing.T) {
	for _, n := range Pads {
		if PadLabels[n] == "" {
			t.Errorf("pad %d has no label", n)
		}
	}
	if KeypadKeyOf(36) != "0" || KeypadKeyOf(57) != "ent" || KeypadKeyOf(59) != "" {
		t.Fatalf("keypad keys: 36 %q, 57 %q, 59 %q", KeypadKeyOf(36), KeypadKeyOf(57), KeypadKeyOf(59))
	}
	for code := range Keypad {
		if keypadPrinted[code] == "" {
			t.Errorf("%s has nothing printed", code)
		}
	}
}
