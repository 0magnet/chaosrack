package attractor

import (
	"slices"

	"github.com/0magnet/chaosrack/pkg/effectchain"
	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// The Effects bay: the wobbulator, the synth's drive, fold and vowel, and its
// echo and reverb, then the effects of pkg/effectchain, on the rack's own live
// sound. SOURCE says on which of it.
// What is here the page and a native rack share: the knobs, and the effects
// in Go. The page's speakers have the same effects in worklets (effects_js.go).

// The positions of SOURCE.
const (
	EffectsRadio  = "radio"
	EffectsKeys   = "keys"
	EffectsDrums  = "drums"
	EffectsMatrix = "matrix"
	EffectsLooper = "looper"
	EffectsScene  = "scene"
	EffectsAll    = "all" // what the speakers play, and the rack's signal
)

// EffectsSources are they, in order, as moduleEffects prints them.
var EffectsSources = []string{EffectsAll, EffectsRadio, EffectsKeys, EffectsDrums, EffectsMatrix, EffectsLooper, EffectsScene}

// The bay's controls.
const (
	EffectsSourceID  = "fx-src"
	EffectsWetID     = "fx-wet"
	EffectsSwitch    = "fx-on"
	EffectsRoomID    = "fx-vsiz"
	WobbulatorSwitch = "fvf-fx"
	WobbulatorRoute  = "fvf-rout"
)

// Effects is how the bay is set.
type Effects struct {
	Source string
	Wet    float64 // how much of the source is the effects', the rest being as it was
	Wob    *Wobbulator
	Sound  keysynth.Params // what is heard, of which it has the Voicing and the Room
	knobs  keysynth.Params // where the knobs stand, on or off
	on     bool
	// Chain is the effects after those, each with a switch of its own.
	Chain *effectchain.Settings
	chord heldChord
}

// NewEffects is the bay as the rack starts, with every effect off. An echo and
// some reverb are up, for the switch to be heard.
func NewEffects() *Effects {
	w := NewWobbulator()
	w.SetBypass(true)
	e := &Effects{Source: EffectsAll, Wet: 1, Wob: w, Chain: chainSettings()}
	e.knobs.Room = keysynth.Room{Echo: 0.35, Time: 0.3, Feedback: 0.35, Verb: 0.25, Size: 1.8}
	e.Switch(false)
	return e
}

// Switch turns the Effects module on or off. The wobbulator has a switch of
// its own.
func (e *Effects) Switch(on bool) {
	e.on, e.Sound = on, e.knobs
	if !on {
		e.Sound.Voicing.Drive, e.Sound.Voicing.Fold, e.Sound.Voicing.Vowel = 0, 0, 0
		e.Sound.Room.Echo, e.Sound.Room.Verb = 0, 0
	}
}

// knob is what knob id sets, or nil.
func (e *Effects) knob(id string) *float64 {
	switch id {
	case EffectsWetID:
		return &e.Wet
	case "fx-driv":
		return &e.knobs.Voicing.Drive
	case "fx-fold":
		return &e.knobs.Voicing.Fold
	case "fx-vowl":
		return &e.knobs.Voicing.Vowel
	case "fx-mout":
		return &e.knobs.Voicing.Mouth
	case "fx-echo":
		return &e.knobs.Room.Echo
	case "fx-etim":
		return &e.knobs.Room.Time
	case "fx-efbk":
		return &e.knobs.Room.Feedback
	case "fx-verb":
		return &e.knobs.Room.Verb
	case EffectsRoomID:
		return &e.knobs.Room.Size
	}
	return nil
}

// Set turns knob id to v, reporting whether the bay has it.
func (e *Effects) Set(id string, v float64) bool {
	if k := e.knob(id); k != nil {
		*k = v
		e.Switch(e.on)
		return true
	}
	if k := chainKnob(id); k >= 0 {
		e.Chain.Knobs[k] = v
		return true
	}
	return e.Wob.Set(id, float32(v))
}

// ChordHear takes the notes held on the Keys at now, in seconds, reporting
// whether the chain is on another chord with them.
func (e *Effects) ChordHear(notes []int, now float64) bool {
	return e.Chain.ChordSet(e.chord.next(notes, now))
}

// Up reports whether any effect is up.
func (e *Effects) Up() bool {
	return !e.Wob.Bypassed() || e.Sound.Voicing.Shapes() || !e.Sound.Room.Off() || e.Chain.Up()
}

// ModelHeard reports whether an effect listens to the running model's signal.
func (e *Effects) ModelHeard() bool { return e.Heard() > 0 && e.Chain.Knobs[effectchain.ModelOn] > 0.5 }

// ChordHeard reports whether an effect plays the chord held on the Keys.
func (e *Effects) ChordHeard() bool {
	return e.Heard() > 0 && (e.Chain.Knobs[effectchain.VocoderOn] > 0.5 || e.Chain.Knobs[effectchain.StringsOn] > 0.5)
}

// KeysHeard reports whether an effect listens to the Keys.
func (e *Effects) KeysHeard() bool {
	return e.Heard() > 0 && e.Chain.Knobs[effectchain.VocoderOn] > 0.5
}

// Heard is how much of a source is the effects', 0 while none is up.
func (e *Effects) Heard() float64 {
	if !e.Up() {
		return 0
	}
	return e.Wet
}

// On is Heard for source, one of EffectsSources.
func (e *Effects) On(source string) float64 {
	if e.Source != source {
		return 0
	}
	return e.Heard()
}

// EffectsControl reports whether id is a control of the bay.
func EffectsControl(id string) bool {
	return moduleEffects.Has(id) || moduleWobbulator.Has(id) || slices.Contains(chainControls[:], id)
}

// EffectsSound is one sound, left and right, going through the effects.
type EffectsSound struct {
	rate       float64
	wob        [2]*FVFProcessor
	tone       *keysynth.ToneSound
	room       [2]*keysynth.RoomSound
	chain      *effectchain.Chain // once an effect of it has been on
	wet        keysynth.LevelGlide
	dryL, dryR []float32
	levels     []float64
	// Sides are what some of the effects listen to beside the sound, as long as
	// what Run is given next.
	Sides effectchain.Sides
}

// NewEffectsSound is a sound at rest, at rate samples a second.
func NewEffectsSound(rate float64) *EffectsSound { return &EffectsSound{rate: rate} }

// Resting reports whether a sound of which the effects have heard, 0 to 1, is
// left as it is.
func (s *EffectsSound) Resting(heard float64) bool { return heard == 0 && s.wet.At() == 0 }

// Ringing reports whether something put in may still be heard in an echo, the
// reverb or another effect of e.
func (s *EffectsSound) Ringing(e *Effects) bool {
	return s.tone != nil && (s.room[0].Ringing(e.Sound.Room) || s.room[1].Ringing(e.Sound.Room)) || s.chain != nil && s.chain.Ringing()
}

// effectsInputMost is the loudest sample the effects take, 60 dB over full scale.
const effectsInputMost = 1000

// effectsInput is v, held to that, or silence for what is no number: a filter
// would keep it.
func effectsInput(v float32) float32 {
	switch {
	case v >= -effectsInputMost && v <= effectsInputMost:
		return v
	case v > 0:
		return effectsInputMost
	case v < 0:
		return -effectsInputMost
	}
	return 0
}

// Run puts the effects as e has them on l and r, which are given that much of
// them that heard says.
func (s *EffectsSound) Run(e *Effects, heard float64, l, r []float32) {
	if s.Resting(heard) {
		if s.tone != nil {
			*s = EffectsSound{rate: s.rate, dryL: s.dryL, dryR: s.dryR, levels: s.levels}
		}
		return
	}
	if s.tone == nil {
		s.tone = keysynth.NewToneSound(s.rate)
		for side := range s.wob {
			s.wob[side] = e.Wob.Processor(s.rate)
			s.room[side] = keysynth.NewRoomSound(s.rate)
		}
		s.wet.Rise()
	}
	for i := range l {
		l[i], r[i] = effectsInput(l[i]), effectsInput(r[i])
	}
	s.dryL, s.dryR = append(s.dryL[:0], l...), append(s.dryR[:0], r...)
	for i := range l {
		l[i], r[i] = s.wob[0].Process(l[i]), s.wob[1].Process(r[i])
	}
	for len(s.levels) < len(l) {
		s.levels = append(s.levels, 1)
	}
	s.tone.Run(e.Sound.Voicing, s.levels[:len(l)], l, r)
	s.room[0].Add(e.Sound.Room, l)
	s.room[1].Add(e.Sound.Room, r)
	if s.chain == nil && e.Chain.Up() {
		s.chain = effectchain.NewChain(s.rate)
	}
	if s.chain != nil {
		s.chain.Run(e.Chain, &s.Sides, l, r)
	}
	share := keysynth.LevelGlideShare(s.rate, keysynth.LevelGlideSeconds)
	for i := range l {
		wet := float32(s.wet.Next(heard, share))
		l[i] = s.dryL[i] + wet*(l[i]-s.dryL[i])
		r[i] = s.dryR[i] + wet*(r[i]-s.dryR[i])
	}
}
