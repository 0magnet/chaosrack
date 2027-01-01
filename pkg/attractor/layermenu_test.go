package attractor

import "testing"

func TestTheModelsMenuHasItsLayers(t *testing.T) {
	if c := LayerChoices("lorenz", "", InsideLayerInner); len(c) != 1 || !c[0].On {
		t.Errorf("a model with no picture on it: %+v", c)
	}
	if c := LayerChoices("video", "", InsideLayerInner); len(c) != 2 || !c[0].On || !c[1].Dead || c[1].On {
		t.Errorf("with nothing inside: %+v", c)
	}
	if c := LayerChoices("videocube", "globe", InsideLayerInner); len(c) != 2 || c[0].On || !c[1].On || c[1].Dead || c[1].Text != "2  "+modeLabel("globe")+", inside" {
		t.Errorf("with a globe inside: %+v", c)
	}
}
