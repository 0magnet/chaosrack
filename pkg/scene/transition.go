package scene

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/linedraw"
	"github.com/0magnet/chaosrack/pkg/scenekit"
	"github.com/0magnet/chaosrack/pkg/scenemask"
)

// TransitionStep is what a host draws of a scene's transition on one frame.
type TransitionStep struct {
	// Kind is the transition playing, "" when none is. A morph draws
	// nothing of its own: it is in the layers Next answers.
	Kind string
	// Start is true on the frame one starts. The host keeps the picture it
	// showed last, to give up over the transition.
	Start bool
	// Progress is how far along it is, 0 up to 1, by the scene's time.
	Progress float64
	// Seconds is how long it lasts.
	Seconds float64
	// Color is what a fade goes through, Angle the way a wipe travels and
	// Zoom how far a zoom grows, as scenekit.Transition has them.
	Color [3]byte
	Angle float64
	Zoom  float64
	// Mask is what a mask transition reveals the new picture through.
	Mask scenekit.Mask
	// MaskImage is an image mask's picture, which a host that draws on the
	// GPU looks up (MaskImages) and sets here. TransitionCanvas reads its
	// own Images.
	MaskImage *scenemask.Image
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

// TransitionKinds are the kinds a transition may be.
var TransitionKinds = []string{
	scenekit.TransitionCut, scenekit.TransitionDissolve, scenekit.TransitionFade,
	scenekit.TransitionZoom, scenekit.TransitionWipe, scenekit.TransitionMorph,
	scenekit.TransitionMask, scenekit.TransitionPixelate, scenekit.TransitionRipple,
	scenekit.TransitionGlitch, scenekit.TransitionSlitscan,
}

// TransitionOf is tr with its defaults filled in: a cut for nil, a
// dissolve for no kind, TransitionSecondsDefault for no length, and an
// iris for a mask transition with no mask.
func TransitionOf(tr *scenekit.Transition) (scenekit.Transition, error) {
	if tr == nil {
		return scenekit.Transition{Kind: scenekit.TransitionCut}, nil
	}
	out := *tr
	if out.Kind == "" {
		out.Kind = scenekit.TransitionDissolve
	}
	if !slices.Contains(TransitionKinds, out.Kind) {
		return out, fmt.Errorf("transition %q is not one of %s", out.Kind, strings.Join(TransitionKinds, ", "))
	}
	if out.Seconds <= 0 {
		out.Seconds = scenekit.TransitionSecondsDefault
	}
	if out.Zoom <= 0 {
		out.Zoom = scenekit.TransitionZoomDefault
	}
	if out.Kind == scenekit.TransitionMask {
		if out.Mask == nil {
			out.Mask = &scenekit.Mask{Shape: scenekit.MaskIris}
		}
		if err := scenemask.Check(*out.Mask); err != nil {
			return out, fmt.Errorf("transition: %w", err)
		}
	}
	return out, nil
}

// TransitionStepOf is the first step of tr, whose defaults are filled in.
func TransitionStepOf(tr scenekit.Transition) (TransitionStep, error) {
	c, err := parseColor(tr.Color)
	if err != nil {
		return TransitionStep{}, fmt.Errorf("transition color: %w", err)
	}
	step := TransitionStep{Kind: tr.Kind, Seconds: tr.Seconds, Color: [3]byte{c.R, c.G, c.B}, Angle: tr.Angle, Zoom: tr.Zoom}
	if tr.Mask != nil {
		step.Mask = *tr.Mask
	}
	return step, nil
}

// TransitionParse reads a transition as a flag or a link gives it: a kind,
// with a color after a fade (fade:#ffffff), degrees after a wipe
// (wipe:90), a growth after a zoom (zoom:6) and a shape after a mask
// (mask:hex), with its count after another colon (mask:bars:12).
func TransitionParse(spec string) (scenekit.Transition, error) {
	kind, arg, _ := strings.Cut(strings.TrimSpace(spec), ":")
	tr := scenekit.Transition{Kind: kind}
	if arg != "" {
		switch kind {
		case scenekit.TransitionFade:
			tr.Color = arg
		case scenekit.TransitionWipe, scenekit.TransitionZoom:
			v, err := strconv.ParseFloat(arg, 64)
			if err != nil {
				return tr, fmt.Errorf("transition %q: %q is not a number", spec, arg)
			}
			if kind == scenekit.TransitionWipe {
				tr.Angle = v * math.Pi / 180
			} else {
				tr.Zoom = v
			}
		case scenekit.TransitionMask:
			shape, count, _ := strings.Cut(arg, ":")
			tr.Mask = &scenekit.Mask{Shape: shape}
			if count != "" {
				n, err := strconv.Atoi(count)
				if err != nil {
					return tr, fmt.Errorf("transition %q: %q is not a whole number", spec, count)
				}
				tr.Mask.Count = n
			}
		default:
			return tr, fmt.Errorf("transition %q: %s takes nothing after a colon", spec, kind)
		}
	}
	full, err := TransitionOf(&tr)
	if err != nil {
		return tr, err
	}
	if _, err := TransitionStepOf(full); err != nil {
		return tr, err
	}
	return tr, nil
}

// transitionKindIndex is kind as linedraw's TransitionKind numbers it.
func transitionKindIndex(kind string) int32 {
	switch kind {
	case scenekit.TransitionFade:
		return linedraw.TransitionKindFade
	case scenekit.TransitionZoom:
		return linedraw.TransitionKindZoom
	case scenekit.TransitionWipe:
		return linedraw.TransitionKindWipe
	case scenekit.TransitionMask:
		return linedraw.TransitionKindMask
	case scenekit.TransitionPixelate:
		return linedraw.TransitionKindPixelate
	case scenekit.TransitionRipple:
		return linedraw.TransitionKindRipple
	case scenekit.TransitionGlitch:
		return linedraw.TransitionKindGlitch
	case scenekit.TransitionSlitscan:
		return linedraw.TransitionKindSlitscan
	}
	return linedraw.TransitionKindDissolve
}

// TransitionUniforms is the GPU pass that draws step on a w by h frame,
// the same that TransitionCanvas draws.
func TransitionUniforms(step TransitionStep, w, h int) linedraw.TransitionUniforms {
	u := linedraw.TransitionUniformsOf(transitionKindIndex(step.Kind), step.Progress, w, h, step.Color, step.Angle, step.Zoom)
	if u.Kind == linedraw.TransitionKindMask {
		u.Mask = scenemask.UniformsOf(step.Mask, w, h)
		u.MaskThreshold = scenemask.Threshold(float64(u.Mix), u.Mask.Soft)
	}
	return u
}
