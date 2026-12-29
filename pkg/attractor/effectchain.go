package attractor

import (
	"cmp"
	"slices"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/effectchain"
)

// The effects of pkg/effectchain on the rack: their controls' ids, and which of
// the bay's knobs a route of the Mod matrix can turn.

// chainControls are the chain's knobs and switches by their ids, which are fx-,
// the effect's three letters and the knob's.
var chainControls = [effectchain.KnobCount]string{
	effectchain.FilterOn: "fx-flt-on", effectchain.FilterKind: "fx-flt-type", effectchain.FilterCutoff: "fx-flt-freq",
	effectchain.FilterResonance: "fx-flt-reso", effectchain.FilterRate: "fx-flt-rate", effectchain.FilterDepth: "fx-flt-dpth",

	effectchain.PhaserOn: "fx-phs-on", effectchain.PhaserRate: "fx-phs-rate", effectchain.PhaserDepth: "fx-phs-dpth",
	effectchain.PhaserFeedback: "fx-phs-fbk", effectchain.PhaserCenter: "fx-phs-freq", effectchain.PhaserWidth: "fx-phs-wide",

	effectchain.FlangerOn: "fx-flg-on", effectchain.FlangerRate: "fx-flg-rate", effectchain.FlangerDepth: "fx-flg-dpth",
	effectchain.FlangerFeedback: "fx-flg-fbk", effectchain.FlangerTime: "fx-flg-time", effectchain.FlangerWidth: "fx-flg-wide",

	effectchain.CrusherOn: "fx-cru-on", effectchain.CrusherBits: "fx-cru-bits", effectchain.CrusherRate: "fx-cru-rate",

	effectchain.ShifterOn: "fx-shf-on", effectchain.ShifterHertz: "fx-shf-hz", effectchain.ShifterFeedback: "fx-shf-fbk",

	effectchain.StutterOn: "fx-stu-on", effectchain.StutterTime: "fx-stu-time", effectchain.StutterTimes: "fx-stu-reps",

	effectchain.ModelOn: "fx-mdl-on", effectchain.ModelDepth: "fx-mdl-dpth", effectchain.ModelSignals: "fx-mdl-sig",

	effectchain.VocoderOn: "fx-voc-on", effectchain.VocoderFormant: "fx-voc-frmt", effectchain.VocoderResponse: "fx-voc-resp", effectchain.VocoderMix: "fx-voc-mix",

	effectchain.StringsOn: "fx-str-on", effectchain.StringsRing: "fx-str-ring", effectchain.StringsTone: "fx-str-tone",

	effectchain.PitchOn: "fx-pit-on", effectchain.PitchTune: "fx-pit-tune", effectchain.PitchHarmony: "fx-pit-harm",

	effectchain.FreezeOn: "fx-frz-on", effectchain.FreezeEvery: "fx-frz-evry", effectchain.FreezeMix: "fx-frz-mix",

	effectchain.GrainsOn: "fx-grn-on", effectchain.GrainsSize: "fx-grn-size", effectchain.GrainsDensity: "fx-grn-dens",
	effectchain.GrainsSpray: "fx-grn-spry", effectchain.GrainsTune: "fx-grn-tune", effectchain.GrainsMix: "fx-grn-mix", effectchain.GrainsWidth: "fx-grn-wide",

	effectchain.TapeOn: "fx-tap-on", effectchain.TapeWobble: "fx-tap-wobl", effectchain.TapeRate: "fx-tap-rate",
	effectchain.TapeTime: "fx-tap-time", effectchain.TapeStop: "fx-tap-stop", effectchain.TapeBackwards: "fx-tap-back",
}

// chainKnob is control id's place in the chain's settings, or -1.
func chainKnob(id string) int { return slices.Index(chainControls[:], id) }

// chainModules are the modules the chain's effects are on, in its order.
var chainModules = []*RackModule{&moduleSweep, &moduleCrush, &moduleBlend, &moduleFreeze}

// chainSettings is the chain as the rack opens.
func chainSettings() *effectchain.Settings {
	s := effectchain.NewSettings()
	for _, m := range chainModules {
		for d := range m.Controls {
			if k := chainKnob(d.ID); k >= 0 {
				s.Knobs[k] = d.resting()
			}
		}
	}
	return s
}

// resting is the number the control's effect has as the rack opens: one whose
// off is no number of the effect's has where it is first turned on.
func (d *ControlDesc) resting() float64 {
	if !d.IsSelect && !d.OffApart {
		return d.Def
	}
	at := d.First
	if at == "" {
		at = d.SelectDef
	}
	v, _ := strconv.ParseFloat(at, 64) //nolint:errcheck // chainPlaces or offUnder wrote it
	return v
}

// rest is the control's value as the rack opens.
func (d *ControlDesc) rest() string {
	if d.IsSelect {
		return d.SelectDef
	}
	return controlValue(d.Def)
}

// EffectRoutes are the knobs of one of the bay's effects that a route of the
// Mod matrix can turn, and the control it is on by.
type EffectRoutes struct {
	Switch string
	// On is where Switch has it on, "" for a switch.
	On string
	// Rests are the controls that have it on by standing anywhere but at their rest,
	// where no one switch has.
	Rests []*ControlDesc
	Knobs []ModelKnob
}

// EffectsRoutes are those of every effect that has any, in the order of its sound,
// and then the picture's.
func EffectsRoutes() []EffectRoutes { return effectsRoutes }

var effectsRoutes = func() []EffectRoutes {
	out := []EffectRoutes{{Switch: WobbulatorSwitch, Knobs: wobbulatorKnobs}}
	for k, id := range chainControls {
		if effectchain.KnobSwitch(k) {
			out = append(out, EffectRoutes{Switch: id})
			continue
		}
		for _, m := range chainModules {
			if d := m.control(id); d != nil && !d.IsSelect {
				last := &out[len(out)-1]
				last.Knobs = append(last.Knobs, routedKnob(d))
			}
		}
	}
	return append(append(out, pictureRoutes()...), videoTestRouting, broadcastRouting, looksRouting, drawnSoundRouting, insideRouting, magnetRouting)
}()

// EffectsKnob reports whether a route can turn control id of the bay.
func EffectsKnob(id string) bool {
	return slices.ContainsFunc(effectsRoutes, func(r EffectRoutes) bool {
		return slices.ContainsFunc(r.Knobs, func(k ModelKnob) bool { return k.ID == id })
	})
}

// magnet reports whether r is the Magnet's.
func (r EffectRoutes) magnet() bool { return len(r.Rests) == 1 && r.Rests[0].ID == MagnetStrength }

// UpWith reports whether the effect is on with its controls at their values.
func (r EffectRoutes) UpWith(value func(id string) string) bool {
	if r.Rests == nil {
		return value(r.Switch) == cmp.Or(r.On, switchValue(true))
	}
	return slices.ContainsFunc(r.Rests, func(d *ControlDesc) bool { return !sameValue(cmp.Or(value(d.ID), d.rest()), d.rest()) })
}

// EffectsRouted reports whether control id is one that has an effect with knobs a route
// can turn on or off, which has rows on the matrix while it is on.
func EffectsRouted(id string) bool {
	return slices.ContainsFunc(effectsRoutes, func(r EffectRoutes) bool {
		return r.Switch == id || slices.ContainsFunc(r.Rests, func(d *ControlDesc) bool { return d.ID == id })
	})
}

// heldChord is the chord held on the Keys as the chain is told it. A chord let
// go comes up a key at a time, and is still the chord.
type heldChord struct {
	notes []int
	less  float64 // when fewer of its notes were first down, in seconds
}

// heldChordLess is how long fewer notes have to stay down to be the chord, in
// seconds.
const heldChordLess = 0.4

// next takes the notes held at now, in seconds, and is the chord then.
func (h *heldChord) next(notes []int, now float64) []int {
	fewer := len(notes) < len(h.notes)
	for _, n := range notes {
		fewer = fewer && slices.Contains(h.notes, n)
	}
	switch {
	case len(notes) == 0 || !fewer:
		h.less = 0
	case h.less == 0:
		h.less = now
	}
	if len(notes) > 0 && (!fewer || now-h.less >= heldChordLess) {
		h.notes, h.less = append(h.notes[:0], notes...), 0
	}
	return h.notes
}

// chainPlaces are a selector's positions as the chain has them: 0, 1, 2.
func chainPlaces(texts ...string) (out []ControlOption) {
	for i, text := range texts {
		out = append(out, ControlOption{Value: strconv.Itoa(i), Text: text})
	}
	return out
}
