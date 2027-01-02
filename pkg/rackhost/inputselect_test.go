package rackhost

import (
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// inputBench is a globe on the scene with INPUT, which it is given while the catalog is
// from before it.
func inputBench(t *testing.T) *Rack {
	t.Helper()
	r := newRack(t)
	insideControls(r)
	if _, ok := r.byID[attractor.InputSelect]; !ok {
		c := racktui.Control{ControlInfo: controlspec.ControlInfo{ID: attractor.InputSelect, IsSelect: true}, Value: attractor.InputScene}
		for _, o := range attractor.InputOptions() {
			c.Options = append(c.Options, o.Value)
		}
		r.byID[c.ID] = len(r.ctls)
		r.ctls = append(r.ctls, c)
	}
	set(t, r, "auto-rotate", "0", "mode-select", "globe")
	return r
}

func TestAnInputHasTheKnobsWithAnyModelOnTheScene(t *testing.T) {
	r := inputBench(t)
	frame := func() {
		t.Helper()
		if _, err := r.SceneFrame(64, 48); err != nil {
			t.Fatal(err)
		}
		r.mu.Lock()
		defer r.mu.Unlock()
		r.bankFollow()
	}
	inBank := func(id string) bool { frame(); r.mu.Lock(); defer r.mu.Unlock(); return r.inBank[id] }
	frame()
	if !inBank("globe-lon") || inBank(videoBand+bankFaceMark) {
		t.Fatal("the scene's bank is not the globe's")
	}
	set(t, r, attractor.InputSelect, "2", attractor.InsideModel, "lorenz")
	if inBank("globe-lon") || !inBank(videoBand+bankFaceMark) || !inBank(attractor.InsideKnobPrefix+"lorenz-s") {
		t.Error("bay 1 is not the input's")
	}
	r.mu.Lock()
	at, inner, model := r.videoChannels.at, r.layerInner(), r.model()
	lit := 0
	for _, v := range r.inputFrame(58, 62).Pix {
		if v > 60 && v < 255 {
			lit++
		}
	}
	r.mu.Unlock()
	if at != 1 || !inner || model != "globe" || lit == 0 {
		t.Errorf("channel %d, the View inside %v, %s on the scene, %d lit on the Monitor", at, inner, model, lit)
	}
	set(t, r, attractor.InputSelect, "1", attractor.InsideModel, "torus")
	frame()
	if got := r.value(attractor.InsideModel); got != "torus" {
		t.Errorf("input 1 has %s", got)
	}
	set(t, r, attractor.InputSelect, "2")
	frame()
	if got := r.value(attractor.InsideModel); got != "lorenz" {
		t.Errorf("input 2 has %s", got)
	}
	link := r.LinkNow()
	if !strings.Contains(link, attractor.LinkInput+"=2") {
		t.Errorf("the link is %s", link)
	}
	set(t, r, attractor.InsideLayer, attractor.InsideLayerOuter)
	if r.value(attractor.InputSelect) != attractor.InputScene || !inBank("globe-lon") {
		t.Error("LAYER on outer does not give the scene")
	}
	if _, skipped, _, err := r.LinkLoad(link, false); err != nil || len(skipped) > 0 {
		t.Fatal(skipped, err)
	}
	if r.value(attractor.InputSelect) != "2" || inBank("globe-lon") || r.value(attractor.InsideModel) != "lorenz" {
		t.Errorf("the link gives input %s with %s", r.value(attractor.InputSelect), r.value(attractor.InsideModel))
	}
	if at := r.PanelSearchShow("globe-lon"); at == "" || r.value(attractor.InputSelect) != attractor.InputScene {
		t.Errorf("searching for a knob of the globe's shows %q", at)
	}
}

// A link made by hand may say only which inputs there are, and which one is at the knobs.
func TestALinkWithTheInputsAloneHasTheirModels(t *testing.T) {
	r := inputBench(t)
	if _, skipped, _, err := r.LinkLoad("#globe&ar=0&vc=3.lorenz,TEST5,torus&inp=3", false); err != nil || len(skipped) > 0 {
		t.Fatal(skipped, err)
	}
	for range 2 {
		if _, err := r.SceneFrame(64, 48); err != nil {
			t.Fatal(err)
		}
	}
	r.mu.Lock()
	at, model, layer, shown := r.value(attractor.InputSelect), r.value(attractor.InsideModel), r.value(attractor.InsideLayer), r.videoIn.inside.on
	r.mu.Unlock()
	if at != "3" || model != "torus" || layer != attractor.InsideLayerInner || !shown {
		t.Errorf("input %s has %s with LAYER on %s, on: %v", at, model, layer, shown)
	}
}
