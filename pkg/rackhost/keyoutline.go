package rackhost

import (
	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/keysynth"
	"github.com/0magnet/chaosrack/pkg/outline"
)

// The Synth bay's outline wave (pkg/outline): which closed curve the Keys go
// round, how the model has it turned, and FREEZE, as the page has them
// (attractor's keysoutline_js.go).

// linesRun works out the outline's turn over the n samples about to be made,
// and reports whether a note plays it.
func (k *keyBank) linesRun(n int) bool {
	for _, v := range k.voices {
		if v.lines != nil {
			k.lines.Run(n)
			return true
		}
	}
	k.lines.Rest()
	return false
}

// linesAim finds where the note's waves read the outline at its pitch now.
func (v *keyVoice) linesAim() {
	for i := range v.waves {
		if o := &v.waves[i]; o.on {
			v.lines.Aim(&o.read, o.hz*v.bend)
		}
	}
}

// linesNext is wave oscillator o's next sample of the outline, its middle and
// its side, n into the note and at sample j of the buffer being made.
func (v *keyVoice) linesNext(o *waveOsc, n, j int) (mid, side float64) {
	g := o.env.at(n)
	l, r := v.lines.Read(&o.read, j, o.ph)
	o.ph += o.hz * v.bend / sampleRate
	return g * (l + r) / 2, g * (l - r) / 2
}

// outlineScene is what the outline is taken from. Called with r.mu held, as
// the rest here are.
func (r *Rack) outlineScene() attractor.OutlineScene {
	model, words := r.model(), r.value("stext-in")
	return attractor.OutlineScene{
		Model: model, Knob: r.number, Words: words,
		Held: func() (h attractor.HeldOutline) {
			// With this rack's constants, which another's may not be, and
			// with those just turned, which the picture may not have yet.
			r.params.ValuesSet(r.flowValues())
			r.params.Use(func() { h = attractor.HeldOutlineOf(model) })
			return h
		},
		Frozen:  r.value(attractor.OutlineFrozenID),
		Playing: r.value(attractor.OutlineShapeID) == keysynth.ShapeOutline,
	}
}

// outlineLook has the Keys and the Matrix's pads play the outline there is
// now, turned as the model is.
func (r *Rack) outlineLook() {
	if _, ok := r.byID[attractor.OutlineFrozenID]; !ok {
		return // a catalog from before there was one
	}
	scene := r.outlineScene()
	changed, hold := r.outline.Look(scene, float64(r.sound.now().UnixNano())/1e6)
	var wave *outline.Wave
	if changed && r.outline.Cycle != nil {
		wave = outline.NewWave(r.outline.Cycle)
	}
	turn := rotX(r.viewAngle[0]).mul(rotY(r.viewAngle[1])).mul(rotZ(r.viewAngle[2]))
	s := r.sound
	s.mu.Lock()
	if changed {
		s.outlineErr = nil
	}
	if scene.Playing && r.outline.Cycle == nil && hold == "" {
		s.outlineErr = r.outline.Err
	}
	for _, k := range s.keyBanks() {
		if changed && hold == "" {
			k.lines.WaveSet(wave)
		}
		k.lines.TurnSet(turn)
	}
	s.mu.Unlock()
	if hold != "" {
		_ = r.set(attractor.OutlineFrozenID, hold) //nolint:errcheck // a text control takes any text
	}
}

// outlineFreeze is a press of FREEZE.
func (r *Rack) outlineFreeze() error {
	if r.frozenShape() {
		return r.frozenPress()
	}
	scene := r.outlineScene()
	press := r.outline.Press(scene, func() (*outline.Cycle, error) {
		var f attractor.SoundFigure
		if v := r.analyzers.figures[scene.Model]; v != nil {
			f = v.fig
		}
		o := r.audioOptions("takens")
		l, rt := r.sound.window(sampleRate)
		c, _, err := attractor.OutlineFreeze(scene.Model, f, l, rt, o)
		return c, err
	}, r.number("syn-wave") == 0 && r.number("syn-wav2") == 0)
	r.sound.mu.Lock()
	r.sound.outlineErr = press.Err
	r.sound.mu.Unlock()
	for _, kv := range press.Set {
		if err := r.set(kv[0], kv[1]); err != nil {
			return err
		}
	}
	return nil
}

// outlineSet follows SHP or the frozen outline just changed: the switch says
// whether there is something frozen.
func (r *Rack) outlineSet() error {
	r.sound.mu.Lock()
	r.sound.outlineErr = nil
	r.sound.mu.Unlock()
	if err := r.freezeShow(); err != nil {
		return err
	}
	r.outlineLook()
	return nil
}
