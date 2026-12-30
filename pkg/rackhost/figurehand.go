package rackhost

import (
	"strconv"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/differentialmotion"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/harmony"
	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// down holds key midi at full velocity, wait samples from now.
func (k *keyBank) down(midi, wait int) { k.downAt(midi, wait, 1) }

// downAt holds key midi at velocity gain vel, wait samples from now: a note, or
// the chord the Harmony Torus's helper makes of it.
func (k *keyBank) downAt(midi, wait int, vel float64) {
	if k.keyed.Notes == 0 {
		k.press(midi, wait, vel)
		return
	}
	if !k.hand.Holds(midi) {
		k.chordDown(midi, wait, vel, k.keyed.Scale.Chord(midi, k.keyed.Notes))
	}
}

// chordDown holds notes under key midi.
func (k *keyBank) chordDown(midi, wait int, vel float64, notes []int) {
	k.hand.Down(midi, notes)
	for _, n := range notes {
		if n >= keysynth.RangeLow && n <= keysynth.RangeHigh {
			k.press(n, wait, vel)
		}
	}
}

// up lets key midi go, and the chord it was.
func (k *keyBank) up(midi int) {
	for _, n := range k.hand.Up(midi) {
		k.lift(n)
	}
}

// allUp lets every key go, whoever holds it.
func (k *keyBank) allUp() {
	for midi := range k.held {
		k.lift(midi)
	}
	for midi := range k.arp.held {
		k.lift(midi)
	}
	k.hand.Clear()
	k.touch.pedal.Forget()
}

// chordsFollow has the Keys play what the figure on show makes of a key.
// Called with r.mu held.
func (r *Rack) chordsFollow() {
	var h harmony.KeyChord
	if f, ok := r.playedFigure().(attractor.ChordFigure); ok {
		h = f.KeyChord()
	}
	s := r.sound
	s.mu.Lock()
	s.keys.keyed = h
	s.mu.Unlock()
}

// playedFigure is the figure on show if a hand can play it, at the panel's
// knobs, or nil. Called with r.mu held.
func (r *Rack) playedFigure() attractor.PlayedFigure {
	key := r.model()
	v := r.analyzers.figures[key]
	if v == nil {
		return nil
	}
	f, ok := v.fig.(attractor.PlayedFigure)
	if !ok {
		return nil
	}
	for _, k := range attractor.ModelOf(key).Knobs {
		f.Set(k.ID, float32(r.number(k.ID)))
	}
	return f
}

// figureHand has a hand at x, y of a w by h scene play the figure there, and
// reports whether that is all the hand does. Called with s.mu held.
func (r *Rack) figureHand(w, h int, x, y float64, kind string) bool {
	d := &r.scene.bands
	if w <= 0 || h <= 0 {
		return false
	}
	if kind == "up-shift" {
		kind = "up"
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if kind == "up" {
		return r.figureLeave()
	}
	f := r.playedFigure()
	if f == nil || d.w == 0 {
		return false
	}
	aspect := d.view.PixelAspect
	if aspect <= 0 {
		aspect = 1
	}
	see := func(p [3]float64) (sx, sy, near float64) {
		sx, sy, near = d.view.PointPlace(p, d.w, d.h, d.reach)
		return sx * aspect, sy, near
	}
	took := f.Touch(see, x/float64(w)*float64(d.w)*aspect, y/float64(h)*float64(d.h), kind)
	r.figureSound(f)
	return took
}

// modelTouchedShow shows the model that a hand on the figure has chosen, if it has.
func (r *Rack) modelTouchedShow() {
	r.mu.Lock()
	key := r.modelTouched
	r.modelTouched = ""
	r.mu.Unlock()
	if key != "" {
		_ = r.ModelSelect(key) //nolint:errcheck // a catalog without it has nothing to show
	}
}

// chordTouch has the hand on the figure hold notes, and let go of the last.
// Called with r.mu held.
func (r *Rack) chordTouch(notes []int) {
	s := r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.keys.hand.Is(attractor.ChordTouchKey, notes) {
		return
	}
	if s.keys.hand.Holds(attractor.ChordTouchKey) {
		s.keys.up(attractor.ChordTouchKey)
	}
	if len(notes) > 0 {
		s.keys.chordDown(attractor.ChordTouchKey, 0, 1, notes)
	}
}

// figureLeave is the hand gone, from whichever figure had it, and reports
// whether one did: the model may have been changed under it. Called with r.mu
// held.
func (r *Rack) figureLeave() (had bool) {
	for _, v := range r.analyzers.figures {
		if f, ok := v.fig.(attractor.PlayedFigure); ok && f.Touch(nil, 0, 0, "up") {
			had = true
			r.figureSound(f)
		}
	}
	return had
}

// figureSound sounds what the hand on f makes. Called with r.mu held.
func (r *Rack) figureSound(f attractor.PlayedFigure) {
	switch f := f.(type) {
	case attractor.ChordFigure:
		r.chordTouch(f.ChordTouched())
	case attractor.KnobFigure:
		for _, k := range f.KnobsTouched() {
			digits := 3
			if _, constant := dynamics.ParamByID(k.ID); constant {
				digits = -1 // some go in finer steps
			}
			_ = r.set(k.ID, strconv.FormatFloat(k.Value, 'f', digits, 64)) //nolint:errcheck // they are the rack's own
		}
		if m, ok := f.(attractor.ModelFigure); ok {
			r.modelTouched = m.ModelTouched()
		}
	case attractor.StringFigure:
		r.sound.mu.Lock()
		r.sound.games.strokePlay(f.Stroke())
		r.sound.mu.Unlock()
	}
}

// figureNotes sounds the notes a figure on show has struck
// (attractor.NotingFigure). Called with r.mu held.
func (r *Rack) figureNotes(notes []differentialmotion.Strike) {
	if len(notes) == 0 || !r.powered() {
		return
	}
	r.sound.mu.Lock()
	defer r.sound.mu.Unlock()
	for _, n := range notes {
		r.sound.keys.pass(n.Key, int(n.Wait*sampleRate), int(differentialmotion.StrikeSeconds*sampleRate), n.Level)
	}
}
