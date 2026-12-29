package sceneplayer

import (
	"encoding/hex"
	"fmt"
	"maps"
	"slices"

	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/scene"
	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// showState is what a layer's rack was last set to by the scene, so a
// control is turned only when the scene changes it.
type showState struct {
	model  string
	set    map[string]string
	routes map[string]string
	pose   *[3]float64
}

// sceneBeginShow starts showing a scene heard from at seconds: its plan's
// background, a fresh tracker for its transitions, and in a playlist the
// picture's crossfade from the scene before.
func (p *Player) sceneBeginShow(b *sceneBegin, at float64) {
	p.trans, p.fx, p.layers = scene.TransitionTracker{}, nil, nil
	for _, lr := range p.racksAll() {
		clear(lr.shown.set)
		clear(lr.shown.routes)
	}
	p.back = [3]float32{}
	if bg := b.plan.Background; bg != "" {
		c, err := backgroundParse(bg)
		if err != nil {
			p.warn(fmt.Sprintf("background %s: %v", bg, err))
		}
		p.back = c
	}
	if b.crossfade != nil {
		p.pass.begin(*b.crossfade, at, true)
		p.begunCount(b.crossfade.Kind)
	}
	p.statsMu.Lock()
	p.title, p.index = b.title, b.index
	p.statsMu.Unlock()
}

// backgroundParse is a #rrggbb color, 0 to 1 a channel.
func backgroundParse(s string) ([3]float32, error) {
	b, err := hex.DecodeString(s[min(1, len(s)):])
	if len(s) != 7 || s[0] != '#' || err != nil {
		return [3]float32{}, fmt.Errorf("%q is not #rrggbb", s)
	}
	return [3]float32{float32(b[0]) / 255, float32(b[1]) / 255, float32(b[2]) / 255}, nil
}

// momentShow shows a moment heard now, with the transition its answer
// starts or carries on.
func (p *Player) momentShow(q moment) {
	out, step, err := p.trans.Next(q.in, q.out)
	if err != nil {
		p.warn(err.Error())
	}
	at := float64(q.at) / float64(p.rate)
	if step.Start && step.Kind != "" && !step.LayerFade {
		p.begunCount(step.Kind)
	}
	p.pass.follow(step, at)
	p.images = q.images
	p.show(out)
	p.statsMu.Lock()
	p.sceneTime = q.in.T
	p.statsMu.Unlock()
}

// begunCount counts a transition of kind starting, for Stats.
func (p *Player) begunCount(kind string) {
	p.statsMu.Lock()
	p.begun[kind]++
	p.statsMu.Unlock()
}

// show sets each layer's rack to what the scene answers of it, as render
// does: its model, then each control, route and pose the scene changed
// since it last said. Every layer is drawn, each on its own rack.
func (p *Player) show(out scenekit.Out) {
	p.fx = out.FX
	n := min(len(out.Layers), scene.MaxLayers)
	if len(out.Layers) > n {
		p.warn(fmt.Sprintf("%d layers: the player draws the first %d", len(out.Layers), n))
	}
	p.layers = slices.Clone(out.Layers[:n])
	for i, ly := range p.layers {
		lr, err := p.rack(i)
		if err != nil {
			p.warn(fmt.Sprintf("layer %d: %v", i, err))
			p.layers = p.layers[:i]
			return
		}
		p.layerShow(lr, ly)
	}
}

// layerShow sets lr to ly.
func (p *Player) layerShow(lr *layerRack, ly scenekit.Layer) {
	s := &lr.shown
	if ly.Model != "" && ly.Model != s.model {
		if err := lr.rack.ModelSelect(ly.Model); err != nil {
			p.warn(fmt.Sprintf("model %s: %v", ly.Model, err))
		}
		s.model = ly.Model
		// A model's controls and routes are its own: what was set for the
		// last is set again.
		clear(s.set)
		clear(s.routes)
	}
	for _, id := range slices.Sorted(maps.Keys(ly.Set)) {
		v, err := scene.ControlValue(ly.Set[id])
		if err != nil || s.set[id] == v || controlspec.HandOnly(id) {
			continue
		}
		s.set[id] = v
		if err := lr.rack.Set(controlspec.SceneID(id), v); err != nil {
			p.warn(fmt.Sprintf("%s=%s: %v", id, v, err))
		}
	}
	for _, id := range slices.Sorted(maps.Keys(ly.Route)) {
		spec := ly.Route[id]
		if s.routes[id] == spec {
			continue
		}
		s.routes[id] = spec
		if err := lr.rack.Route(id, spec); err != nil {
			p.warn(fmt.Sprintf("route %s: %v", id, err))
		}
	}
	if ly.Shader != "" {
		p.warn(fmt.Sprintf("shader %s: the player draws no shaders", ly.Shader))
	}
	if a := ly.Pose; a != nil {
		pose := *a
		s.pose = &pose
	}
}

// transitionPass is the transition playing, as the page's
// (pkg/attractor's sceneTransitionPass): the picture held from before the
// switch given up over the new one, timed by the clock.
type transitionPass struct {
	held     bool
	step     scene.TransitionStep
	startAt  float64
	playlist bool
	// hold asks the next frame drawn to keep the picture shown last.
	hold bool
}

// follow takes the tracker's step for the moment heard from at seconds. A
// playlist's crossfade plays on through steps with no transition.
func (t *transitionPass) follow(step scene.TransitionStep, at float64) {
	// A crossfade the scene draws by its layers' Fade is drawn by the layers,
	// as render draws it.
	if step.Kind == "" || step.Kind == scenekit.TransitionMorph || step.LayerFade {
		if !t.playlist {
			t.stop()
		}
		return
	}
	if step.Start {
		t.begin(step, at, false)
	}
	if t.held && !t.playlist {
		t.step = step
	}
}

// begin holds the picture shown last, given up by step from at seconds.
func (t *transitionPass) begin(step scene.TransitionStep, at float64, playlist bool) {
	t.held, t.hold, t.step, t.startAt, t.playlist = true, true, step, at, playlist
}

func (t *transitionPass) stop() {
	t.step, t.held, t.playlist = scene.TransitionStep{}, false, false
}

// now is the step to draw at now seconds, nil when none plays: by the
// clock for a timed one, so it moves every frame, and by the old layer's
// fade for a LayerFade. A playlist's cut cuts at the middle.
func (t *transitionPass) now(now float64) *scene.TransitionStep {
	if !t.held || t.step.Kind == "" {
		return nil
	}
	step := t.step
	if !step.LayerFade && step.Seconds > 0 {
		step.Progress = (now - t.startAt) / step.Seconds
	}
	if step.Progress >= 1 {
		t.stop()
		return nil
	}
	if step.Kind == scenekit.TransitionCut {
		step.Progress = 0
		if (now-t.startAt)/max(step.Seconds, 1e-9) >= 0.5 {
			step.Progress = 1
		}
	}
	step.Progress = max(step.Progress, 0)
	return &step
}
