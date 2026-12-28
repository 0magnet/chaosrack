package scene

import (
	"maps"
	"math"
	"slices"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// TransitionTracker watches a scene's answers for the shown picture
// changing, and plays the transition the scene asked for when it does.
// Render and the page both use it, so they start and time a transition
// alike.
type TransitionTracker struct {
	models  []string // the model each layer last named
	shown   int      // the layer shown last frame
	started bool     // a frame has been seen
	cue     string   // the cue last frame
	step    TransitionStep
	at      float64 // the scene time the transition started at
	// For a LayerFade, the old layer and how visible it was at the switch.
	fadeLayer int
	fadeFrom  float64
	// set is the shown layer's numbers as last answered, and glide where
	// a morph glides them from.
	set   map[string]float64
	glide map[string]float64
	// last is the answer drawn last frame, which a change waiting for the
	// beat keeps drawing, and due the beat count it waits for.
	last    *scenekit.Out
	waiting bool
	due     float64
}

// Next follows the scene's answer out to in. It answers what to draw of
// out, which a morph changes, and what of a transition to draw on this
// frame.
func (tt *TransitionTracker) Next(in scenekit.In, out scenekit.Out) (scenekit.Out, TransitionStep, error) {
	if tt.started {
		var holding bool
		if out, holding = tt.quantise(in, out); holding {
			tt.step.Start = false
			tt.advance(in, out)
			return out, tt.step, nil
		}
	}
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
	cue := ""
	if out.Transition != nil {
		cue = out.Transition.Cue
	}
	first := !tt.started
	cued := cue != tt.cue
	tt.started, tt.shown, tt.cue = true, now, cue
	tt.step.Start = false
	switch {
	case first || now < 0 || was < 0:
	case wasModel != "" && tt.model(now) != wasModel:
		tt.set = nil
		if err := tt.begin(in, out, was, now, false); err != nil {
			return out, TransitionStep{}, err
		}
	case cued:
		if err := tt.begin(in, out, was, now, true); err != nil {
			return out, TransitionStep{}, err
		}
	}
	tt.advance(in, out)
	out = tt.morph(out, now)
	kept := out
	tt.last = &kept
	return out, tt.step, nil
}

// quantise holds a change out asks for until the beat its Transition.Beats
// waits for, answering the layers to draw meanwhile and whether it holds.
func (tt *TransitionTracker) quantise(in scenekit.In, out scenekit.Out) (scenekit.Out, bool) {
	held := tt.last
	tt.last = nil
	if held == nil || out.Transition == nil || out.Transition.Beats <= 0 || in.Beat.BPM <= 0 || !tt.changes(out) {
		tt.waiting = false
		return out, false
	}
	beats, count := out.Transition.Beats, in.Beat.Count
	if !tt.waiting {
		tt.waiting, tt.due = true, math.Ceil(count/beats-1e-9)*beats
	}
	// Due, or the count went back before the wait, as a seek does.
	if count >= tt.due-1e-9 || count < tt.due-beats {
		tt.waiting = false
		return out, false
	}
	tt.last = held
	out.Layers, out.Transition = held.Layers, held.Transition
	return out, true
}

// changes is whether out shows a model, or a cue, other than the one shown
// last.
func (tt *TransitionTracker) changes(out scenekit.Out) bool {
	now := ShownLayer(out.Layers)
	if now < 0 || tt.shown < 0 {
		return false
	}
	model := tt.model(now)
	if m := out.Layers[now].Model; m != "" {
		model = m
	}
	was := tt.model(tt.shown)
	if was != "" && model != was {
		return true
	}
	return out.Transition != nil && out.Transition.Cue != tt.cue
}

// model is the model layer i last named, "" for none.
func (tt *TransitionTracker) model(i int) string {
	if i < 0 || i >= len(tt.models) {
		return ""
	}
	return tt.models[i]
}

// begin starts the transition for the shown picture changing from layer
// was to layer now, by a new model or, when sameModel, by a new cue.
func (tt *TransitionTracker) begin(in scenekit.In, out scenekit.Out, was, now int, sameModel bool) error {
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
	if tr.Kind == scenekit.TransitionMorph {
		if !sameModel || was != now {
			// Two models share no numbers to glide: the picture dissolves.
			tr.Kind = scenekit.TransitionDissolve
		} else {
			tt.glide = maps.Clone(tt.set)
		}
	}
	if tt.step, err = TransitionStepOf(tr); err != nil {
		return err
	}
	tt.step.Start, tt.at = true, in.T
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
		tt.glide = nil
	}
}

// morph glides the shown layer's numbers while a morph plays, and keeps
// what they are for the next one.
func (tt *TransitionTracker) morph(out scenekit.Out, shown int) scenekit.Out {
	if shown < 0 || shown >= len(out.Layers) {
		return out
	}
	ly := out.Layers[shown]
	if tt.step.Kind == scenekit.TransitionMorph && len(tt.glide) > 0 {
		f := scenekit.Ease(tt.step.Progress)
		set := make(map[string]any, len(ly.Set))
		for id, v := range ly.Set {
			set[id] = v
			if to, ok := transitionNumber(v); ok {
				if from, ok := tt.glide[id]; ok {
					set[id] = scenekit.Lerp(from, to, f)
				}
			}
		}
		layers := slices.Clone(out.Layers)
		layers[shown].Set = set
		out.Layers, ly = layers, layers[shown]
	}
	if tt.set == nil {
		tt.set = map[string]float64{}
	}
	for id, v := range ly.Set {
		if n, ok := transitionNumber(v); ok {
			tt.set[id] = n
		}
	}
	return out
}

// transitionNumber is v as a number a morph can glide.
func transitionNumber(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case int:
		return float64(x), true
	}
	return 0, false
}
