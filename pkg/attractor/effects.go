package attractor

import (
	"slices"
	"strconv"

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
	// EffectsSystem is the sound of the machine's other programs, and EffectsBoth
	// that beside what EffectsAll is.
	EffectsSystem = "system"
	EffectsBoth   = "both"
)

// EffectsSources are they, in order, as moduleEffects prints them.
var EffectsSources = []string{EffectOff, EffectsAll, EffectsSystem, EffectsBoth, EffectsRadio, EffectsKeys, EffectsDrums, EffectsMatrix, EffectsLooper, EffectsScene}

// The bay's controls.
const (
	EffectsSourceID  = "fx-src"
	EffectsWetID     = "fx-wet"
	EffectsLevelID   = "fx-gain"
	EffectsSwitch    = "fx-on"
	EffectsRoomID    = "fx-vsiz"
	WobbulatorSwitch = "fvf-fx"
	WobbulatorRoute  = "fvf-rout"
)

// Effects is how the bay is set.
type Effects struct {
	Source string
	Wet    float64 // how much of the source is the effects', the rest being as it was
	Level  float64 // how loud the effects are beside it
	Wob    *Wobbulator
	Sound  keysynth.Params // of which it has the Voicing and the Room
	// Chain is the effects after those.
	Chain *effectchain.Settings
	chord heldChord
}

// NewEffects is the bay as the rack starts, with every effect off.
func NewEffects() *Effects {
	w := NewWobbulator()
	w.SetBypass(true)
	e := &Effects{Source: EffectOff, Wet: 1, Level: 1, Wob: w, Chain: chainSettings()}
	e.Sound.Room = keysynth.Room{Time: 0.3, Feedback: 0.35, Size: 1.8}
	return e
}

// knob is what knob id sets, or nil.
func (e *Effects) knob(id string) *float64 {
	switch id {
	case EffectsWetID:
		return &e.Wet
	case EffectsLevelID:
		return &e.Level
	case "fx-driv":
		return &e.Sound.Voicing.Drive
	case "fx-fold":
		return &e.Sound.Voicing.Fold
	case "fx-vowl":
		return &e.Sound.Voicing.Vowel
	case "fx-mout":
		return &e.Sound.Voicing.Mouth
	case "fx-echo":
		return &e.Sound.Room.Echo
	case "fx-etim":
		return &e.Sound.Room.Time
	case "fx-efbk":
		return &e.Sound.Room.Feedback
	case "fx-verb":
		return &e.Sound.Room.Verb
	case EffectsRoomID:
		return &e.Sound.Room.Size
	}
	return nil
}

// Set turns knob id to v, reporting whether the bay has it. A lead turned off
// leaves its effect as it was for as long as it fades (EffectPanel says it is off).
func (e *Effects) Set(id string, v float64) bool {
	if d := ModuleControl(id); d != nil {
		if v = d.Settle(v); d.OffApart && d.OffValue(controlValue(v)) {
			return true
		}
	}
	if k := e.knob(id); k != nil {
		*k = v
		return true
	}
	if k := chainKnob(id); k >= 0 {
		e.Chain.Knobs[k] = v
		return true
	}
	return e.Wob.Set(id, float32(v))
}

// Take has the bay as control id is at v, a knob, a selector or a name.
func (e *Effects) Take(id, v string) {
	switch id {
	case EffectsSourceID:
		e.Source = v
	case WobbulatorSwitch:
		e.Wob.SetBypass(v != "1")
	case EffectsSwitch, EffectsTape, WobbulatorRoute: // of the panel only
	default:
		if x, err := strconv.ParseFloat(v, 64); err == nil {
			e.Set(id, x)
		}
	}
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

// Heard is how much of a source is the effects', 0 while none is up or SOURCE is
// off.
func (e *Effects) Heard() float64 {
	if e.Source == EffectOff || !e.Up() {
		return 0
	}
	return e.Wet
}

// On is Heard for source, one of EffectsSources.
func (e *Effects) On(source string) float64 {
	if e.Source != source && (e.Source != EffectsBoth || source != EffectsAll && source != EffectsSystem) {
		return 0
	}
	return e.Heard()
}

// EffectsControl reports whether id is a control of the bay.
func EffectsControl(id string) bool {
	return moduleEffects.Has(id) || moduleWobbulator.Has(id) || slices.ContainsFunc(chainModules, func(m *RackModule) bool { return m.Has(id) })
}

// EffectsSound is one sound, left and right, going through the effects.
type EffectsSound struct {
	rate       float64
	wob        [2]*FVFProcessor
	tone       *keysynth.ToneSound
	room       [2]*keysynth.RoomSound
	chain      *effectchain.Chain // once an effect of it has been on
	wet        keysynth.LevelGlide
	level      float64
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
		s.level = e.Level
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
		s.level += (e.Level - s.level) * share
		level := float32(s.level)
		l[i] = s.dryL[i] + wet*(level*l[i]-s.dryL[i])
		r[i] = s.dryR[i] + wet*(level*r[i]-s.dryR[i])
	}
}
