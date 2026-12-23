package rackhost

import (
	"math"
	"slices"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// opening is whether a rack shows its model in the opening view
// (attractor.ModelOpening). Its zero value does.
type opening struct {
	// never is a rack that shows a model as it always was unless a link asks
	// otherwise: a scene's or a render's, which say what they want to be seen
	// and were made before there was an opening view.
	never bool
	// off is that the model is not in its opening view now, and linked that a
	// link being loaded has said which it is.
	off, linked bool
	// posed is the pose last asked for by a model's opening.
	posed   *[3]float64
	quiet   attractor.QuietHint
	quietAt time.Time
	// framed is that a link framed its sound model by hand, and set are the
	// controls that a scene or a render has set, which may (soundFits).
	framed bool
	set    map[string]bool
	// sound is the room the sound model on show is given, and soundOf what
	// that was measured of.
	sound   attractor.SoundFit
	soundOf string
}

func (o *opening) on() bool { return !o.off }

// chosen is model key chosen on the selector.
func (o *opening) chosen(key string) {
	if !o.linked {
		o.off, o.framed = o.never && !attractor.ModelOf(key).Opens.Links, false
	}
	o.soundOf = ""
}

// soundFits reports whether model key is fitted to the level of its sound.
func (o *opening) soundFits(key string) bool {
	if o.framed || !attractor.SoundFitted(key) {
		return false
	}
	for id := range o.set {
		if attractor.SoundFitStates(key, id) {
			return false
		}
	}
	return true
}

// setNoted notes that control id was set, for a host whose settings are what a
// scene or a render says.
func (o *opening) setNoted(id string) {
	if !o.never {
		return
	}
	if o.set == nil {
		o.set = map[string]bool{}
	}
	o.set[id] = true
}

// soundRoom is the room that figure fig of model key, drawn at gain, is given,
// frames sixtieths of a second after the last, where span is the room it takes
// up; 0 until there has been a sound.
func (o *opening) soundRoom(as string, fig attractor.Figure, gain, span, frames float64) float64 {
	if o.soundOf != as {
		o.soundOf, o.sound = as, attractor.SoundFit{}
	}
	peak := 0.0
	for _, p := range fig.Points {
		peak = max(peak, math.Abs(p[0]), math.Abs(p[1]), math.Abs(p[2]))
	}
	if gain <= 0 || peak/gain < attractor.SoundFitQuiet {
		span = 0
	}
	return o.sound.Follow(span/max(gain, 1e-9), frames)
}

// audioGain is the GAIN audio model key is drawn at. Called with r.mu held.
func (r *Rack) audioGain(key string) float64 {
	if gain := r.number(key + "-gain"); gain > 0 {
		return gain
	}
	return 1
}

// OpeningNever has the rack show models as they were before there was an
// opening view, for a host that draws scenes.
func (r *Rack) OpeningNever() {
	r.mu.Lock()
	r.opening = opening{never: true, off: true}
	r.mu.Unlock()
}

// openingLink takes a link's word for the model it is about to choose.
func (r *Rack) openingLink(link string) {
	r.mu.Lock()
	r.opening.off, r.opening.linked = !attractor.LinkOpens(link), true
	r.opening.framed = attractor.SoundFitStated(link)
	r.mu.Unlock()
}

// openingPose turns the scene to the side model opens on, unless the turning is
// in the operator's hands: auto-rotate off, or a rate dial turned. Called with
// r.mu held.
func (r *Rack) openingPose(model string) {
	if !r.opening.on() || r.value("auto-rotate") == "0" {
		return
	}
	for _, id := range []string{"rotation-controls-x", "rotation-controls-y", "rotation-controls-z"} {
		if r.number(id) != 0 {
			return
		}
	}
	if pose, ok := attractor.OpeningPose(model, attractor.OpeningFlat(model, r.number)); ok {
		r.poseTo, r.opening.posed = &pose, &pose
	}
}

// OpeningSet has a render show its models in their opening view, as a rack
// does, for pictures of the models themselves.
func (o *Offline) OpeningSet() {
	o.r.mu.Lock()
	o.r.opening = opening{}
	o.r.mu.Unlock()
}

// openedFlow is what the flow on show is framed to in its opening view.
type openedFlow struct {
	frame *attractor.OpeningFrame
	of    string
	from  *[3]float64 // the run it was taken from
}

// follow is the box, as two of its corners, that holds what key's run at its
// constants reaches and its trail now, and the points it is made of.
func (f *openedFlow) follow(key, consts string, run, trail [][3]float64, frames float64) (fit, held [][3]float64) {
	if len(run) == 0 {
		return run, trail
	}
	if of := key + consts; f.of != of || f.from != &run[0] {
		f.of, f.from, f.frame = of, &run[0], attractor.NewOpeningFrame(run)
	}
	f.frame.Follow(trail, frames)
	held = slices.Clone(f.frame.Reached)
	for _, p := range trail {
		if f.frame.Takes(p) {
			held = append(held, p)
		}
	}
	return [][3]float64{f.frame.Low, f.frame.High}, held
}

// quietWindow is how many samples back a sound is looked for.
const quietWindow = 2048

// quietMark is what the model on show needs to have something to draw, low in
// the middle of a w by h scene, while it hears nothing.
func (r *Rack) quietMark(w, h int) (gridMark, bool) {
	r.mu.Lock()
	model, on := r.model(), r.opening.on()
	now := r.sound.now()
	frames := attractor.FramesElapsed(float64(now.Sub(r.opening.quietAt)) / 1e6)
	r.opening.quietAt = now
	never := r.opening.never
	r.mu.Unlock()
	r.sound.mu.Lock()
	waiting := !never && attractor.LoopWaits(model, r.sound.loop.loop.State())
	r.sound.mu.Unlock()
	needs := attractor.QuietNeeds(model, on, len(r.sound.keysSounding()) > 0)
	if waiting {
		needs = attractor.LoopHint
	}
	if w < 160 || h < 90 || needs == "" {
		return gridMark{}, false
	}
	left, right := r.sound.window(quietWindow)
	peak := 0.0
	for _, ch := range [][]float32{left, right} {
		for _, v := range ch {
			peak = max(peak, math.Abs(float64(v)))
		}
	}
	r.mu.Lock()
	if model == "waterfall" && r.value("wfall-src") == "0" && len(r.analyzers.wfall.w.Figure().Points) == 0 {
		peak = 0 // a sound is no sweep, which the decay is measured from
	}
	text := r.opening.quiet.Text(model, needs, peak, frames)
	r.mu.Unlock()
	if text == "" {
		return gridMark{}, false
	}
	gridLabelMu.Lock()
	defer gridLabelMu.Unlock()
	px := min(max(h/20, 11), 22)
	size := gridLabelBox(gridLabelFace(px), text)
	for size.X > w-8 && px > 8 {
		px--
		size = gridLabelBox(gridLabelFace(px), text)
	}
	return gridMark{text: text, x: max((w-size.X)/2, 0), y: h*9/10 - size.Y, right: w, px: px, ink: [3]uint8{235, 238, 245}}, true
}

// runningFit is what frames the figure pts of key, whose whole run at its
// constants is fit, and the points an opening view is fitted to. Called with
// s.mu held.
func (s *scene) runningFit(key, consts string, fit, pts [][3]float64, frames float64, opening bool) (framed, reached [][3]float64) {
	if opening && dynamics.HasFlow(key) {
		return s.opened.follow(key, consts, fit, pts, frames)
	}
	if opening {
		reached = append(slices.Clone(fit), pts...)
	}
	return s.grown.follow(consts, pts, fit), reached
}

// heldFrames is dt seconds in frames, none of them while the rack is paused.
func heldFrames(dt float64, paused bool) float64 {
	if paused {
		return 0
	}
	return attractor.FramesElapsed(dt * 1000)
}
