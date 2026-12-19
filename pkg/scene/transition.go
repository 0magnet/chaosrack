package scene

import (
	"fmt"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// TransitionStep is what a host draws of a scene's transition on one frame.
type TransitionStep struct {
	// Kind is the transition playing, "" when none is.
	Kind string
	// Start is true on the frame one starts. The host keeps the picture it
	// showed last, to give up over the transition.
	Start bool
	// Progress is how far along it is, 0 up to 1, by the scene's time.
	Progress float64
	// Seconds is how long it lasts.
	Seconds float64
	// LayerFade says it stands for a crossfade between two layers that the
	// scene draws itself. A host that draws every layer, as render does,
	// draws nothing for it. One that shows a layer at a time, as the page
	// does, dissolves the old picture by Progress, which follows the old
	// layer's Fade.
	LayerFade bool
}

// TransitionTracker watches a scene's answers for the shown picture
// changing, and plays the transition the scene asked for when it does.
// Render and the page both use it, so they start and time a transition
// alike.
type TransitionTracker struct {
	models  []string // the model each layer last named
	shown   int      // the layer shown last frame
	started bool     // a frame has been seen
	step    TransitionStep
	at      float64 // the scene time the transition started at
	// For a LayerFade, the old layer and how visible it was at the switch.
	fadeLayer int
	fadeFrom  float64
}

// Next follows the scene's answer out to in. It answers what to draw of
// out, and what of a transition to draw on this frame.
func (tt *TransitionTracker) Next(in scenekit.In, out scenekit.Out) (scenekit.Out, TransitionStep, error) {
	was, wasModel := tt.shown, tt.model(tt.shown)
	for i, ly := range out.Layers {
		for len(tt.models) <= i {
			tt.models = append(tt.models, "")
		}
		if ly.Model != "" {
			tt.models[i] = ly.Model
		}
	}
	now := ShownLayer(out.Layers)
	first := !tt.started
	tt.started, tt.shown = true, now
	tt.step.Start = false
	if !first && now >= 0 && was >= 0 && wasModel != "" && tt.model(now) != wasModel {
		if err := tt.begin(in, out, was, now); err != nil {
			return out, TransitionStep{}, err
		}
	}
	tt.advance(in, out)
	return out, tt.step, nil
}

// model is the model layer i last named, "" for none.
func (tt *TransitionTracker) model(i int) string {
	if i < 0 || i >= len(tt.models) {
		return ""
	}
	return tt.models[i]
}

// begin starts the transition for the shown picture changing from layer
// was to layer now.
func (tt *TransitionTracker) begin(in scenekit.In, out scenekit.Out, was, now int) error {
	if was != now && was < len(out.Layers) {
		if v := 1 - min(max(out.Layers[was].Fade, 0), 1); v > 0 {
			// The scene crossfades its layers itself.
			tt.step = TransitionStep{Kind: scenekit.TransitionDissolve, Start: true, LayerFade: true}
			tt.fadeLayer, tt.fadeFrom = was, v
			return nil
		}
	}
	tr, err := TransitionOf(out.Transition)
	if err != nil {
		return err
	}
	if tr.Kind == scenekit.TransitionCut {
		tt.step = TransitionStep{}
		return nil
	}
	tt.step = TransitionStep{Kind: tr.Kind, Start: true, Seconds: tr.Seconds}
	tt.at = in.T
	return nil
}

// advance moves the transition playing to in's time, and ends it when it
// is over.
func (tt *TransitionTracker) advance(in scenekit.In, out scenekit.Out) {
	s := &tt.step
	if s.Kind == "" {
		return
	}
	if s.LayerFade {
		v := 0.0
		if tt.fadeLayer < len(out.Layers) && tt.fadeLayer != tt.shown {
			v = 1 - min(max(out.Layers[tt.fadeLayer].Fade, 0), 1)
		}
		s.Progress = 1 - v/tt.fadeFrom
	} else {
		s.Progress = (in.T - tt.at) / s.Seconds
	}
	// Over, or the scene's time went back before it, as a seek does.
	if s.Progress >= 1-1e-9 || s.Progress < 0 {
		*s = TransitionStep{}
	}
}

// TransitionOf is tr with its defaults filled in: a cut for nil, a
// dissolve for no kind, TransitionSecondsDefault for no length.
func TransitionOf(tr *scenekit.Transition) (scenekit.Transition, error) {
	if tr == nil {
		return scenekit.Transition{Kind: scenekit.TransitionCut}, nil
	}
	out := *tr
	if out.Kind == "" {
		out.Kind = scenekit.TransitionDissolve
	}
	switch out.Kind {
	case scenekit.TransitionCut, scenekit.TransitionDissolve:
	default:
		return out, fmt.Errorf("transition %q is not cut or dissolve", out.Kind)
	}
	if out.Seconds <= 0 {
		out.Seconds = scenekit.TransitionSecondsDefault
	}
	return out, nil
}

// TransitionBlend draws step over px, a w by h RGB frame: the new
// picture, with old, the picture held from before, given up over it.
func TransitionBlend(px, old []byte, w, h int, step TransitionStep) {
	if step.Kind == "" || len(old) != len(px) || len(px) < w*h*3 {
		return
	}
	f := min(max(step.Progress, 0), 1)
	for i, n := range px {
		px[i] = byte(float64(old[i])*(1-f) + float64(n)*f + 0.5)
	}
}
