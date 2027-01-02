package attractor

import "testing"

func TestAnInputIsAChannel(t *testing.T) {
	if got := len(InputOptions()); got != VideoChannels+1 {
		t.Errorf("%d positions", got)
	}
	for at := -1; at < VideoChannels; at++ {
		if got := InputAt(InputText(at)); got != at {
			t.Errorf("%d is %q, which is %d", at, InputText(at), got)
		}
	}
	for _, v := range []string{"", "0", "21", "x"} {
		if InputAt(v) != -1 {
			t.Errorf("%q is an input", v)
		}
	}
	for _, c := range []struct {
		model  string
		inside bool
		layer  string
		input  int
		want   bool
	}{
		{"globe", true, InsideLayerInner, 1, true},
		{"globe", false, InsideLayerInner, 1, false},
		{"globe", true, InsideLayerInner, -1, false},
		{"video", true, InsideLayerInner, -1, true},
		{"video", true, InsideLayerOuter, -1, false},
	} {
		if got := InnerKnobs(c.model, c.inside, c.layer, c.input); got != c.want {
			t.Errorf("%+v: %v", c, got)
		}
	}
}
