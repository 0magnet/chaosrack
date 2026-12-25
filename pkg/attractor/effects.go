package attractor

import (
	"slices"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// The Effects bay: the wobbulator, the synth's drive, fold and vowel, and its
// echo and reverb, on the rack's own live sound. SOURCE says on which of it.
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

// EffectsSources are they, in order.
var EffectsSources = []string{EffectsAll, EffectsRadio, EffectsKeys, EffectsDrums, EffectsMatrix, EffectsLooper, EffectsScene}

// EffectsSourceLabels are what SOURCE's knob has printed at each.
var EffectsSourceLabels = map[string]string{EffectsAll: "all", EffectsRadio: "rdio", EffectsKeys: "keys", EffectsDrums: "drum",
	EffectsMatrix: "mtrx", EffectsLooper: "loop", EffectsScene: "scne"}

// The bay's controls.
const (
	EffectsSourceID  = "fx-src"
	EffectsWetID     = "fx-wet"
	EffectsBypassID  = "fx-byp"
	WobbulatorSwitch = "fvf-fx"
	WobbulatorRoute  = "fvf-rout"
)

// EffectsKnobs are the knobs of the effects but the wobbulator's.
var EffectsKnobs = []string{EffectsWetID, "fx-driv", "fx-fold", "fx-vowl", "fx-mout", "fx-echo", "fx-etim", "fx-efbk", "fx-verb", "fx-vsiz"}

// Effects is how the bay is set.
type Effects struct {
	Source string
	Wet    float64 // how much of the source is the effects', the rest being as it was
	Bypass bool
	Wob    *Wobbulator
	Sound  keysynth.Params // of which it has the Voicing and the Room
}

// NewEffects is the bay as the rack starts, with no effect up.
func NewEffects() *Effects {
	w := NewWobbulator()
	w.SetBypass(true)
	e := &Effects{Source: EffectsAll, Wet: 1, Wob: w}
	e.Sound.Room = keysynth.Room{Time: 0.3, Feedback: 0.35, Size: 1.8}
	return e
}

// knob is what knob id sets, or nil.
func (e *Effects) knob(id string) *float64 {
	switch id {
	case EffectsWetID:
		return &e.Wet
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
	case "fx-vsiz":
		return &e.Sound.Room.Size
	}
	return nil
}

// Set turns knob id to v, reporting whether the bay has it.
func (e *Effects) Set(id string, v float64) bool {
	if k := e.knob(id); k != nil {
		*k = v
		return true
	}
	return e.Wob.Set(id, float32(v))
}

// Up reports whether any effect is up.
func (e *Effects) Up() bool {
	return !e.Wob.Bypassed() || e.Sound.Voicing.Shapes() || !e.Sound.Room.Off()
}

// Heard is how much of a source is the effects', 0 while none is up or BYPASS
// is on.
func (e *Effects) Heard() float64 {
	if e.Bypass || !e.Up() {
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
	switch id {
	case EffectsSourceID, EffectsBypassID, WobbulatorSwitch, WobbulatorRoute:
		return true
	}
	return slices.Contains(EffectsKnobs, id) || slices.Contains(WobbulatorKnobs, id)
}

// EffectsSound is one sound, left and right, going through the effects.
type EffectsSound struct {
	rate       float64
	wob        [2]*FVFProcessor
	tone       *keysynth.ToneSound
	room       [2]*keysynth.RoomSound
	wet        keysynth.LevelGlide
	dryL, dryR []float32
	levels     []float64
}

// NewEffectsSound is a sound at rest, at rate samples a second.
func NewEffectsSound(rate float64) *EffectsSound { return &EffectsSound{rate: rate} }

// Resting reports whether a sound of which the effects have heard, 0 to 1, is
// left as it is.
func (s *EffectsSound) Resting(heard float64) bool { return heard == 0 && s.wet.At() == 0 }

// Ringing reports whether something put in may still be heard in an echo or
// the reverb of e.
func (s *EffectsSound) Ringing(e *Effects) bool {
	return s.tone != nil && (s.room[0].Ringing(e.Sound.Room) || s.room[1].Ringing(e.Sound.Room))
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
	share := keysynth.LevelGlideShare(s.rate, keysynth.LevelGlideSeconds)
	for i := range l {
		wet := float32(s.wet.Next(heard, share))
		l[i] = s.dryL[i] + wet*(l[i]-s.dryL[i])
		r[i] = s.dryR[i] + wet*(r[i]-s.dryR[i])
	}
}
