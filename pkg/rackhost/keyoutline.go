package rackhost

import (
	"math"
	"slices"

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
			k.morphRun(n)
			k.lines.Run(n)
			return true
		}
	}
	k.lines.Rest()
	k.morph.at = k.morph.at[:0]
	return false
}

// keyMorph is where MORPH and what moves it have a bank's outline, sample by
// sample through the buffer being made.
type keyMorph struct {
	knob float64 // the knob, as it is followed
	last float64
	at   []float64 // nothing until a note plays it
}

var keyMorphStep = 1 - math.Exp(-cutEvery/(keysynth.LevelGlideSeconds*sampleRate))

// morphRun works out the n samples about to be made, if there are two outlines
// to be between. What moves it is looked at every cutEvery samples.
func (k *keyBank) morphRun(n int) {
	m := &k.morph
	if !k.lines.Paired() {
		m.at = m.at[:0]
		k.lines.MorphSet(nil)
		return
	}
	start := len(m.at) == 0
	m.at = grown(m.at, n)
	p := k.p
	for j := 0; j < n; j += cutEvery {
		if m.knob += (k.p.Morph - m.knob) * keyMorphStep; start && j == 0 || math.Abs(k.p.Morph-m.knob) < 1e-6 {
			m.knob = k.p.Morph
		}
		p.Morph = m.knob
		to := p.MorphAt(k.lfoXs[j/cutEvery], k.wanderAt(j), k.touch.forces[j/cutEvery])
		if start && j == 0 {
			m.last = to
		}
		block := m.at[j:min(j+cutEvery, n)]
		for i := range block {
			block[i] = m.last + (to-m.last)*float64(i+1)/float64(len(block))
		}
		m.last = to
	}
	k.lines.MorphSet(m.at)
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
		Model: model, Knob: r.number, Words: words, Morphing: r.sound.morphs(),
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

// morphs reports whether MORPH or what moves it is used by the Keys or a
// layer of the Looper's.
func (s *sound) morphs() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.ContainsFunc(s.keyBanks(), func(k *keyBank) bool { return k.p.Morphs() })
}

// outlineLook has the Keys and the Matrix's pads play the outline there is
// now, turned as the model is.
func (r *Rack) outlineLook() {
	if _, ok := r.byID[attractor.OutlineFrozenID]; !ok {
		return // a catalog from before there was one
	}
	scene := r.outlineScene()
	changed, hold := r.outline.Look(scene, float64(r.sound.now().UnixNano())/1e6)
	from, to := r.outline.Ends()
	var wave *outline.Wave
	switch {
	case !changed || from == nil:
	case to != nil:
		wave = outline.NewWavePair(from, to)
	default:
		wave = outline.NewWave(from)
	}
	turn := rotX(r.viewAngle[0]).mul(rotY(r.viewAngle[1])).mul(rotZ(r.viewAngle[2]))
	s := r.sound
	s.mu.Lock()
	if changed {
		s.outlineErr = nil
	}
	if scene.Playing && from == nil && hold == "" {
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

// outlineFreeze is a press of the FREEZE switch id. The second does nothing for
// a frozen sound, of which there is one.
func (r *Rack) outlineFreeze(id string) error {
	if r.frozenShape() {
		if id == attractor.OutlineFreezeToID {
			return nil
		}
		return r.frozenPress()
	}
	scene := r.outlineScene()
	press := r.outline.Press(id, scene, func() (*outline.Cycle, error) {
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
