package rackhost

import (
	"fmt"
	"math"
	"slices"
	"strconv"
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
	// stated is that a link leveled its sound model by hand, and set are the
	// controls that a scene or a render has set, which may (soundLevels).
	stated bool
	set    map[string]bool
}

func (o *opening) on() bool { return !o.off }

// chosen is model key chosen on the selector.
func (o *opening) chosen(key string) {
	if !o.linked {
		o.off, o.stated = o.never && !attractor.ModelOf(key).Opens.Links, false
	}
}

// soundLevels reports whether model key is leveled to its sound.
func (o *opening) soundLevels(key string) bool {
	if o.stated || !attractor.SoundLeveled(key) {
		return false
	}
	for id := range o.set {
		if attractor.SoundLevelStates(key, id) {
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
	r.opening.stated = attractor.SoundLevelStated(link)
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

// openedFrame is what the figure on show is framed to in its opening view, and
// what of.
type openedFrame struct {
	frame *attractor.OpeningFrame
	of    string
	at    []float64 // the constants at the last frame, as a route has them
}

// follow is the box, as two of its corners, that holds what of reaches, framed by
// made when of is new, and the points it is made of. Its trail now moves the box
// only while the constants at do.
func (f *openedFrame) follow(of string, at []float64, made func() *attractor.OpeningFrame, trail [][3]float64) (fit, held [][3]float64) {
	if f.of != of || f.frame == nil {
		f.of, f.frame = of, made()
	}
	moving := f.at != nil && !slices.Equal(at, f.at)
	f.at = at
	f.frame.Follow(trail, moving)
	return [][3]float64{f.frame.Low, f.frame.High}, f.frame.Reached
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

// openingConstants are the constants of key now, as its routes have them. Called
// without r.mu.
func (r *Rack) openingConstants(key string) (out []float64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, c := range dynamics.Constants(key) {
		out = append(out, r.number(c.ID))
	}
	return out
}

// openingMade makes the frame of flow or map key, a cloud of trail points, at the
// rack's constants. Called with s.mu held and not r.mu.
func (r *Rack) openingMade(key string, trail int) func() *attractor.OpeningFrame {
	return func() (f *attractor.OpeningFrame) {
		r.params.Use(func() {
			if dynamics.IsMap(key) {
				f = attractor.NewOpeningMap(key, trail)
			} else {
				f = attractor.NewOpeningFrame(attractor.OpeningRun(key, r.params.Yield))
			}
		})
		return f
	}
}

// runningFit is what frames the figure pts of key, a flow or a beam that runs on,
// whose whole run at its constants is fit, and the points an opening view is
// fitted to. Called with s.mu held and not r.mu.
func (r *Rack) runningFit(key, consts string, fit, pts [][3]float64, trail int, opening bool) (framed, reached [][3]float64) {
	s := &r.scene
	switch {
	case !opening:
	case dynamics.HasFlow(key) && len(fit) > 0:
		return s.opened.follow(consts, r.openingConstants(key), r.openingMade(key, trail), pts)
	case key == "lissajou":
		a, b, c := s.liss.Knobs()
		keys := r.knobs()(attractor.LissajousKeysID) == 1
		return s.opened.follow(fmt.Sprint(key, a, b, c, keys), nil, func() *attractor.OpeningFrame {
			return attractor.NewOpeningWhole(s.liss.Reach(keys))
		}, pts)
	default:
		reached = append(slices.Clone(fit), pts...)
	}
	return s.grown.follow(consts, pts, fit), reached
}

// mappedFit is runningFit for a map's cloud pts, whose own figure is fit, or for
// its density view.
func (r *Rack) mappedFit(key, consts string, fit, pts [][3]float64, trail int, opening, density bool) (framed, reached [][3]float64) {
	s := &r.scene
	if opening && !density {
		whole := strconv.Itoa(attractor.OpeningMapWhole(key, trail))
		return s.opened.follow(consts+"|"+whole, r.openingConstants(key), r.openingMade(key, trail), pts)
	}
	return s.grown.follow(consts, pts, fit), append(slices.Clone(fit), pts...)
}

// fitIn is what frames h, framed to fit in a grid of so many cells, and the
// points an opening view is fitted to when they are known.
func (h heard) fitIn(fit [][3]float64, cells int) (framed, reached [][3]float64) {
	if cells <= 1 && len(h.reached) > 0 {
		return h.reached, h.reached
	}
	return fit, nil
}
