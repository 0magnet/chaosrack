package scene

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// trackerRun feeds tt one answer a frame at 10 frames a second, and returns
// each frame's step.
func trackerRun(t *testing.T, tt *TransitionTracker, outs []scenekit.Out) []TransitionStep {
	t.Helper()
	var steps []TransitionStep
	for i, out := range outs {
		_, s, err := tt.Next(scenekit.In{T: float64(i) / 10}, out)
		if err != nil {
			t.Fatal(err)
		}
		steps = append(steps, s)
	}
	return steps
}

func oneLayer(model string, tr *scenekit.Transition) scenekit.Out {
	return scenekit.Out{Layers: []scenekit.Layer{{Model: model}}, Transition: tr}
}

func TestTransitionStartsWhenTheShownModelChanges(t *testing.T) {
	half := &scenekit.Transition{Seconds: 0.5}
	outs := []scenekit.Out{oneLayer("lorenz", half), oneLayer("", half), oneLayer("thomas", half)}
	for range 6 {
		outs = append(outs, oneLayer("", nil))
	}
	steps := trackerRun(t, &TransitionTracker{}, outs)
	for i, s := range steps[:2] {
		if s.Kind != "" {
			t.Errorf("frame %d plays %q before any change", i, s.Kind)
		}
	}
	if s := steps[2]; !s.Start || s.Kind != scenekit.TransitionDissolve || s.Progress != 0 || s.Seconds != 0.5 {
		t.Errorf("the switch's frame is %+v, want a dissolve starting", s)
	}
	if s := steps[4]; s.Start || math.Abs(s.Progress-0.4) > 1e-9 {
		t.Errorf("0.2 s into a 0.5 s dissolve is %+v, want progress 0.4", s)
	}
	if s := steps[7]; s.Kind != "" {
		t.Errorf("0.5 s on, the dissolve still plays: %+v", s)
	}
}

func TestTransitionNilIsACut(t *testing.T) {
	steps := trackerRun(t, &TransitionTracker{}, []scenekit.Out{oneLayer("lorenz", nil), oneLayer("thomas", nil)})
	if steps[1].Kind != "" {
		t.Errorf("a switch with no transition played %+v", steps[1])
	}
	cut := &scenekit.Transition{Kind: scenekit.TransitionCut}
	steps = trackerRun(t, &TransitionTracker{}, []scenekit.Out{oneLayer("lorenz", cut), oneLayer("thomas", cut)})
	if steps[1].Kind != "" {
		t.Errorf("a cut played %+v", steps[1])
	}
}

func TestTransitionOfAnUnknownKindIsAnError(t *testing.T) {
	tt := &TransitionTracker{}
	bad := &scenekit.Transition{Kind: "spin"}
	if _, _, err := tt.Next(scenekit.In{}, oneLayer("lorenz", bad)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := tt.Next(scenekit.In{T: 0.1}, oneLayer("thomas", bad)); err == nil {
		t.Error("a transition of no known kind was taken")
	}
}

func TestTransitionFollowsALayerCrossfade(t *testing.T) {
	// Layer 0 fades out as layer 1 fades in, over 10 frames.
	var outs []scenekit.Out
	for i := range 11 {
		f := float64(i) / 10
		outs = append(outs, scenekit.Out{Layers: []scenekit.Layer{{Model: "lorenz", Fade: f}, {Model: "thomas", Fade: 1 - f}}})
	}
	steps := trackerRun(t, &TransitionTracker{}, outs)
	// At frame 5 both are at 0.5, and the topmost, layer 1, is shown.
	s := steps[5]
	if !s.Start || !s.LayerFade || s.Progress != 0 {
		t.Fatalf("the shown layer's change is %+v, want a layer fade starting", s)
	}
	if s := steps[8]; !s.LayerFade || math.Abs(s.Progress-0.6) > 1e-9 {
		t.Errorf("with the old layer at fade 0.8 the follow is %+v, want progress 0.6", s)
	}
	if s := steps[10]; s.Kind != "" {
		t.Errorf("the old layer gone, the follow still plays: %+v", s)
	}
}

func TestTransitionEndsWhenTheSceneSeeksBack(t *testing.T) {
	tt := &TransitionTracker{}
	tr := &scenekit.Transition{Seconds: 2}
	for _, c := range []struct {
		t     float64
		model string
	}{{1, "lorenz"}, {1.1, "thomas"}} {
		if _, _, err := tt.Next(scenekit.In{T: c.t}, oneLayer(c.model, tr)); err != nil {
			t.Fatal(err)
		}
	}
	_, s, err := tt.Next(scenekit.In{T: 0.2}, oneLayer("", tr))
	if err != nil || s.Kind != "" {
		t.Errorf("after a seek back the transition plays on: %+v, %v", s, err)
	}
}

func TestTransitionBlendDissolves(t *testing.T) {
	px := []byte{200, 0, 100}
	TransitionBlend(px, []byte{0, 200, 100}, 1, 1, TransitionStep{Kind: scenekit.TransitionDissolve, Progress: 0.25})
	if px[0] != 50 || px[1] != 150 || px[2] != 100 {
		t.Errorf("a quarter through, the dissolve is %v, want [50 150 100]", px)
	}
	same := []byte{9, 9, 9}
	TransitionBlend(same, []byte{0, 0, 0}, 1, 1, TransitionStep{})
	if same[0] != 9 {
		t.Error("no transition changed the frame")
	}
}
