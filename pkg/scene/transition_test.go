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

func TestTransitionParseReadsKindsAndTheirArguments(t *testing.T) {
	for spec, want := range map[string]scenekit.Transition{
		"dissolve":     {Kind: "dissolve"},
		"fade":         {Kind: "fade"},
		"fade:#ffffff": {Kind: "fade", Color: "#ffffff"},
		"wipe:90":      {Kind: "wipe", Angle: math.Pi / 2},
		"zoom:6":       {Kind: "zoom", Zoom: 6},
		"morph":        {Kind: "morph"},
		"cut":          {Kind: "cut"},
	} {
		got, err := TransitionParse(spec)
		if err != nil || got.Kind != want.Kind || got.Color != want.Color || math.Abs(got.Angle-want.Angle) > 1e-12 || got.Zoom != want.Zoom {
			t.Errorf("TransitionParse(%q) = %+v, %v, want %+v", spec, got, err, want)
		}
	}
	for _, bad := range []string{"spin", "fade:white", "wipe:left", "dissolve:3"} {
		if _, err := TransitionParse(bad); err == nil {
			t.Errorf("TransitionParse(%q) was taken", bad)
		}
	}
}

func TestTransitionBlendFadesThroughItsColor(t *testing.T) {
	step := TransitionStep{Kind: scenekit.TransitionFade, Color: [3]byte{200, 0, 100}}
	for _, c := range []struct {
		f    float64
		want []byte
	}{
		{0.25, []byte{150, 50, 100}}, // halfway from the old (100) to the color
		{0.5, []byte{200, 0, 100}},   // the color alone
		{0.75, []byte{100, 25, 75}},  // halfway from the color to the new (0, 50, 50)
	} {
		px := []byte{0, 50, 50}
		step.Progress = c.f
		TransitionBlend(px, []byte{100, 100, 100}, 1, 1, step)
		for i := range px {
			if math.Abs(float64(px[i])-float64(c.want[i])) > 1 {
				t.Errorf("a fade at %v is %v, want %v", c.f, px, c.want)
				break
			}
		}
	}
}

func TestTransitionBlendWipesFromTheLeft(t *testing.T) {
	const w, h = 100, 4
	old := make([]byte, w*h*3)
	for i := range old {
		old[i] = 200
	}
	px := make([]byte, w*h*3)
	TransitionBlend(px, old, w, h, TransitionStep{Kind: scenekit.TransitionWipe, Progress: 0.5})
	at := func(x int) byte { return px[(2*w+x)*3] }
	if at(5) != 0 || at(94) != 200 {
		t.Errorf("halfway through a wipe at 0 the left is %d and the right %d, want 0 (new) and 200 (old)", at(5), at(94))
	}
	if m := at(50); m < 60 || m > 140 {
		t.Errorf("the wipe's edge at the middle is %d, want about half way", m)
	}
	px = make([]byte, w*h*3)
	TransitionBlend(px, old, w, h, TransitionStep{Kind: scenekit.TransitionWipe, Progress: 0.5, Angle: math.Pi})
	if at(5) != 200 || at(94) != 0 {
		t.Errorf("a wipe at π goes the wrong way: left %d, right %d", at(5), at(94))
	}
}

func TestTransitionBlendZoomGrowsTheOldPicture(t *testing.T) {
	const w, h = 41, 41
	old := make([]byte, w*h*3)
	// A lit pixel 10 to the right of the center.
	old[(20*w+30)*3] = 255
	px := make([]byte, w*h*3)
	TransitionBlend(px, old, w, h, TransitionStep{Kind: scenekit.TransitionZoom, Progress: 0.5, Zoom: 4})
	// Halfway the old picture has grown by 4^0.5 = 2, so the pixel is 20 out.
	if v := px[(20*w+40)*3]; v < 60 {
		t.Errorf("the grown pixel at 20 right of center is %d, want it lit at about half", v)
	}
	if v := px[(20*w+30)*3]; v > 20 {
		t.Errorf("the pixel's old place is still lit: %d", v)
	}
}

func TestTransitionMorphGlidesTheNumbers(t *testing.T) {
	morph := func(a float64, cue string) scenekit.Out {
		return scenekit.Out{
			Layers:     []scenekit.Layer{{Model: "clifford", Set: map[string]any{"clifford-a": a, "density-sw": "1"}}},
			Transition: &scenekit.Transition{Kind: scenekit.TransitionMorph, Seconds: 1, Cue: cue},
		}
	}
	tt := &TransitionTracker{}
	if _, _, err := tt.Next(scenekit.In{T: 0}, morph(-1, "one")); err != nil {
		t.Fatal(err)
	}
	out, s, err := tt.Next(scenekit.In{T: 0.1}, morph(1, "two"))
	if err != nil || !s.Start || s.Kind != scenekit.TransitionMorph {
		t.Fatalf("a new cue started %+v, %v, want a morph", s, err)
	}
	if a := out.Layers[0].Set["clifford-a"]; a != -1.0 {
		t.Errorf("a morph starts its glide at %v, want the old -1", a)
	}
	if out, _, err = tt.Next(scenekit.In{T: 0.6}, morph(1, "two")); err != nil {
		t.Fatal(err)
	}
	if a := out.Layers[0].Set["clifford-a"].(float64); math.Abs(a) > 1e-9 {
		t.Errorf("halfway through the morph clifford-a is %v, want 0", a)
	}
	if v := out.Layers[0].Set["density-sw"]; v != "1" {
		t.Errorf("a morph changed a value that is not a number: %v", v)
	}
	if out, s, err = tt.Next(scenekit.In{T: 1.2}, morph(1, "two")); err != nil {
		t.Fatal(err)
	}
	if a := out.Layers[0].Set["clifford-a"]; s.Kind != "" || a != 1.0 {
		t.Errorf("after the morph clifford-a is %v and it plays %+v", a, s)
	}
}

func TestTransitionMorphBetweenModelsDissolves(t *testing.T) {
	m := &scenekit.Transition{Kind: scenekit.TransitionMorph}
	steps := trackerRun(t, &TransitionTracker{}, []scenekit.Out{oneLayer("lorenz", m), oneLayer("thomas", m)})
	if steps[1].Kind != scenekit.TransitionDissolve || !steps[1].Start {
		t.Errorf("a morph between two models is %+v, want a dissolve", steps[1])
	}
}

func TestTransitionCueStartsOneWithoutAModelChange(t *testing.T) {
	fade := func(cue string) scenekit.Out {
		return oneLayer("lorenz", &scenekit.Transition{Kind: scenekit.TransitionFade, Color: "#ff0000", Cue: cue})
	}
	steps := trackerRun(t, &TransitionTracker{}, []scenekit.Out{fade("a"), fade("a"), fade("b")})
	if steps[1].Kind != "" {
		t.Errorf("the same cue started %+v", steps[1])
	}
	if s := steps[2]; !s.Start || s.Kind != scenekit.TransitionFade || s.Color != [3]byte{255, 0, 0} {
		t.Errorf("a new cue started %+v, want a red fade", s)
	}
}

// A change that waits for the bar keeps drawing the old model until the
// beat count reaches the next multiple of four, then starts there.
func TestTransitionBeatsWaitsForTheBar(t *testing.T) {
	var tt TransitionTracker
	bar := &scenekit.Transition{Beats: 4}
	for i, c := range []struct {
		out   scenekit.Out
		count float64
		model string
		start bool
	}{
		{oneLayer("lorenz", bar), 4.5, "lorenz", false},
		{oneLayer("thomas", bar), 5.0, "lorenz", false},
		{oneLayer("thomas", bar), 7.9, "lorenz", false},
		{oneLayer("thomas", bar), 8.1, "thomas", true},
		{oneLayer("thomas", bar), 8.5, "thomas", false},
	} {
		in := scenekit.In{T: float64(i) / 10, Beat: scenekit.Beat{BPM: 120, Count: c.count}}
		got, s, err := tt.Next(in, c.out)
		if err != nil {
			t.Fatal(err)
		}
		if got.Layers[0].Model != c.model || s.Start != c.start {
			t.Errorf("at beat %v drew %s, started %v; want %s, %v", c.count, got.Layers[0].Model, s.Start, c.model, c.start)
		}
	}
	// With no tempo there is no beat to wait for.
	var free TransitionTracker
	for _, m := range []string{"lorenz", "thomas"} {
		got, _, err := free.Next(scenekit.In{}, oneLayer(m, bar))
		if err != nil || got.Layers[0].Model != m {
			t.Errorf("with no tempo drew %v %v, want %s", got.Layers[0].Model, err, m)
		}
	}
}
