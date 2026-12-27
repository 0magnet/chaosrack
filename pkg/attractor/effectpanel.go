package attractor

import (
	"slices"
	"strconv"
	"strings"
)

// The Effects bay and the Picture module have no switches: each effect has a
// knob that is its kind or its amount, its lead, with a place where the effect
// is off. The switches they had are still names links, scenes and scripts use.
// This is what a lead and a name do to each other, on the page and natively.

// effectLead is an effect: the switch that was its, and its leads. It is on while
// any of them is.
type effectLead struct {
	Switch string
	Leads  []string
}

// effectLeads are the effects with a switch of their own, but for the tape.
var effectLeads = []effectLead{
	{WobbulatorSwitch, []string{"fvf-wave"}},
	{"fx-flt-on", []string{"fx-flt-type"}},
	{"fx-phs-on", []string{"fx-phs-dpth"}},
	{"fx-flg-on", []string{"fx-flg-dpth"}},
	{"fx-cru-on", []string{"fx-cru-bits"}},
	{"fx-shf-on", []string{"fx-shf-hz"}},
	{"fx-stu-on", []string{"fx-stu-reps"}},
	{"fx-mdl-on", []string{"fx-mdl-dpth"}},
	{"fx-voc-on", []string{"fx-voc-mix"}},
	{"fx-str-on", []string{"fx-str-ring"}},
	{"fx-pit-on", []string{"fx-pit-harm", "fx-pit-tune"}},
	{"fx-frz-on", []string{"fx-frz-evry"}},
	{"fx-grn-on", []string{"fx-grn-mix"}},
	{"vfx-mir-on", []string{"vfx-mir-fold"}},
	{"vfx-key-on", []string{"vfx-key-wide"}},
	{"vfx-col-on", []string{"vfx-col-splt"}},
	{"vfx-edg-on", []string{"vfx-edg-gain"}},
	{"vfx-fbk-on", []string{"vfx-fbk-gain"}},
	{"vfx-trl-on", []string{"vfx-trl-time"}},
}

// effectsOwnLeads are the leads of the Effects module's own effects, which had
// one switch between them, EffectsSwitch.
var effectsOwnLeads = []string{"fx-driv", "fx-fold", "fx-vowl", "fx-echo", "fx-verb"}

// The tape's knob and the three switches it is in place of.
const (
	EffectsTape   = "fx-tap-play"
	tapeSwitch    = "fx-tap-on"
	tapeStop      = "fx-tap-stop"
	tapeBackwards = "fx-tap-back"
)

// The tape's places after off.
const (
	tapeRun, tapeStopped, tapeReversed = "run", "stop", "back"
)

// effectRestSeconds is how long a lead stands somewhere before that is where it
// is found again: a turn down to off passes everything between.
const effectRestSeconds = 1

// EffectSet is a control to set, and to what.
type EffectSet struct{ ID, Value string }

// EffectPanel is where the leads and the names stand, and where each lead was
// when it was last on.
type EffectPanel struct {
	at    map[string]string
	kept  map[string]string
	moved map[string]float64
	// silenced are the Effects module's own leads that EffectsSwitch turns up again.
	silenced map[string]bool
	// sourced is that a name turned SOURCE up, which goes back with it.
	sourced bool
}

// NewEffectPanel is the panel as the rack opens, with everything off.
func NewEffectPanel() *EffectPanel {
	p := &EffectPanel{at: map[string]string{}, kept: map[string]string{}, moved: map[string]float64{}, silenced: map[string]bool{}}
	for id := range effectLeadIDs {
		p.at[id] = leadControl(id).Off
		p.kept[id] = leadControl(id).First
	}
	for _, id := range effectNames() {
		p.at[id] = "0"
	}
	for _, id := range []string{"fx-echo", "fx-verb"} {
		p.silenced[id] = true
	}
	return p
}

// effectLeadIDs are the leads, SOURCE and the tape's knob among them.
var effectLeadIDs = func() map[string]bool {
	out := map[string]bool{EffectsSourceID: true, EffectsTape: true}
	for _, e := range effectLeads {
		for _, id := range e.Leads {
			out[id] = true
		}
	}
	for _, id := range effectsOwnLeads {
		out[id] = true
	}
	return out
}()

// EffectLead reports whether control id is a lead: a knob with an off.
func EffectLead(id string) bool { return effectLeadIDs[id] }

// effectNames are the switches that are names.
func effectNames() []string {
	out := []string{EffectsSwitch, tapeSwitch, tapeStop, tapeBackwards}
	for _, e := range effectLeads {
		out = append(out, e.Switch)
	}
	return out
}

// EffectName reports whether id is a switch that is a name for a lead.
func EffectName(id string) bool { return slices.Contains(effectNames(), id) }

// leadControl is lead id's description.
func leadControl(id string) *ControlDesc { return ModuleControl(id) }

// sameValue is whether two controls' values are the same.
func sameValue(a, b string) bool {
	if a == b {
		return true
	}
	x, errX := strconv.ParseFloat(a, 64)
	y, errY := strconv.ParseFloat(b, 64)
	return errX == nil && errY == nil && nearly(x, y)
}

// Value is where lead or name id stands.
func (p *EffectPanel) Value(id string) string { return p.at[id] }

// On reports whether lead id is off its off.
func (p *EffectPanel) On(id string) bool { return !sameValue(p.at[id], leadControl(id).Off) }

// effectOn reports whether effect e is on.
func (p *EffectPanel) effectOn(e *effectLead) bool { return slices.ContainsFunc(e.Leads, p.On) }

// ownOn reports whether any of the Effects module's own effects is up.
func (p *EffectPanel) ownOn() bool { return slices.ContainsFunc(effectsOwnLeads, p.On) }

// othersOn reports whether any other effect on the sound is on.
func (p *EffectPanel) othersOn() bool {
	return p.On(EffectsTape) || slices.ContainsFunc(effectLeads, func(e effectLead) bool {
		return !strings.HasPrefix(e.Switch, PictureEffectControls) && p.effectOn(&e)
	})
}

// turning is a turn as it goes on: what else is to be set.
type turning struct {
	*EffectPanel
	sets []EffectSet
}

func (t *turning) set(id, v string) {
	if !sameValue(t.at[id], v) {
		t.at[id] = v
		t.sets = append(t.sets, EffectSet{id, v})
	}
}

// off turns lead id off, to be found again where it stands.
func (t *turning) off(id string) {
	if t.On(id) {
		t.kept[id] = t.at[id]
	}
	t.set(id, leadControl(id).Off)
}

// on turns lead id to where it was.
func (t *turning) on(id string) {
	if !t.On(id) {
		t.set(id, t.kept[id])
	}
}

// Turn takes that lead or name id is at v now, in seconds, and is what else has
// to be set for it. Told of those, it has nothing more to say.
func (p *EffectPanel) Turn(id, v string, now float64) []EffectSet {
	was, ok := p.at[id]
	if !ok || sameValue(was, v) {
		return nil
	}
	t := &turning{EffectPanel: p}
	if effectLeadIDs[id] {
		if p.On(id) && now-p.moved[id] > effectRestSeconds {
			p.kept[id] = was
		}
		p.moved[id] = now
		p.at[id] = v
		delete(p.silenced, id)
		if id == EffectsSourceID {
			p.sourced = false
		}
		if id == EffectsTape {
			t.tapeNames()
		}
	} else {
		p.at[id] = v
		t.named(id, v == "1")
	}
	t.names()
	return t.sets
}

// Toggle is what to set to turn lead id off, or on again to where it was.
func (p *EffectPanel) Toggle(id string) []EffectSet {
	t := &turning{EffectPanel: p}
	switch d := leadControl(id); {
	case p.On(id):
		t.off(id)
	case d.OffValue(p.kept[id]): // the pitch, which first goes nowhere: an octave up
		t.set(id, controlValue(d.Max))
	default:
		t.on(id)
	}
	delete(p.silenced, id)
	if id == EffectsTape {
		t.tapeNames()
	}
	t.names()
	return t.sets
}

// named is name id switched.
func (t *turning) named(id string, on bool) {
	switch id {
	case EffectsSwitch:
		t.ownSwitched(on)
		return
	case tapeSwitch, tapeStop, tapeBackwards:
		was := t.On(EffectsTape)
		t.tapeKnob()
		if t.On(EffectsTape) != was {
			t.sourceFor(!was)
		}
		return
	}
	e := &effectLeads[slices.IndexFunc(effectLeads, func(e effectLead) bool { return e.Switch == id })]
	if on == t.effectOn(e) {
		return
	}
	for _, lead := range e.Leads {
		if on {
			t.set(lead, t.kept[lead])
		} else {
			t.kept[lead] = t.at[lead]
			t.set(lead, leadControl(lead).Off)
		}
	}
	if on && !t.effectOn(e) {
		t.set(e.Leads[0], leadControl(e.Leads[0]).First)
	}
	if !strings.HasPrefix(id, PictureEffectControls) {
		t.sourceFor(on)
	}
}

// sourceFor turns SOURCE up for an effect a name turned on, which was heard on
// everything, and back with the last one.
func (t *turning) sourceFor(on bool) {
	switch {
	case on && !t.On(EffectsSourceID):
		for _, id := range effectsOwnLeads {
			if t.On(id) {
				t.off(id)
				t.silenced[id] = true
			}
		}
		t.on(EffectsSourceID)
		t.sourced = true
	case !on && t.sourced && !t.othersOn() && !t.ownOn():
		t.off(EffectsSourceID)
		t.sourced = false
	}
}

// ownSwitched is EffectsSwitch, which was the switch of the module's own effects.
func (t *turning) ownSwitched(on bool) {
	switch {
	case on:
		t.on(EffectsSourceID)
		for _, id := range effectsOwnLeads {
			if t.silenced[id] {
				t.on(id)
			}
		}
		clear(t.silenced)
		t.sourced = false
	case t.othersOn():
		for _, id := range effectsOwnLeads {
			if t.On(id) {
				t.off(id)
				t.silenced[id] = true
			}
		}
	default:
		t.off(EffectsSourceID)
	}
}

// tapeKnob turns the tape's knob to what its names say.
func (t *turning) tapeKnob() {
	switch {
	case t.at[tapeSwitch] != "1":
		t.set(EffectsTape, EffectOff)
	case t.at[tapeStop] == "1":
		t.set(EffectsTape, tapeStopped)
	case t.at[tapeBackwards] == "1":
		t.set(EffectsTape, tapeReversed)
	default:
		t.set(EffectsTape, tapeRun)
	}
}

// tapeNames sets the tape's names to what its knob says.
func (t *turning) tapeNames() {
	place := t.at[EffectsTape]
	t.set(tapeSwitch, switchValue(place != EffectOff))
	if place == EffectOff {
		return
	}
	t.set(tapeStop, switchValue(place == tapeStopped))
	if place != tapeStopped {
		t.set(tapeBackwards, switchValue(place == tapeReversed))
	}
}

// names sets the names to what the leads say.
func (t *turning) names() {
	for i := range effectLeads {
		t.set(effectLeads[i].Switch, switchValue(t.effectOn(&effectLeads[i])))
	}
	t.set(EffectsSwitch, switchValue(t.On(EffectsSourceID) && (t.ownOn() || !t.othersOn())))
}

// switchValue is a switch's value.
func switchValue(on bool) string {
	if on {
		return "1"
	}
	return "0"
}

// Remember has lead id found at v when it is next turned on, and turns it there
// if it is on.
func (p *EffectPanel) Remember(id, v string) []EffectSet {
	if !effectLeadIDs[id] {
		return nil
	}
	t := &turning{EffectPanel: p}
	own := slices.Contains(effectsOwnLeads, id)
	switch off := leadControl(id).OffValue(v); {
	case p.On(id):
		t.set(id, v)
	case off && own:
		delete(p.silenced, id)
	case !off || len(p.siblings(id)) > 1:
		p.kept[id] = v
		if own {
			p.silenced[id] = true
		}
	}
	t.names()
	return t.sets
}

// siblings are the leads of lead id's effect, itself among them.
func (p *EffectPanel) siblings(id string) []string {
	for _, e := range effectLeads {
		if slices.Contains(e.Leads, id) {
			return e.Leads
		}
	}
	return []string{id}
}

// Asked is that a script set lead id itself, to where it may have been already:
// EffectsSwitch leaves it there.
func (p *EffectPanel) Asked(id string) { delete(p.silenced, id) }

// Forget is that lead id was reset: it is found as at first.
func (p *EffectPanel) Forget(id string) {
	if !effectLeadIDs[id] {
		return
	}
	p.kept[id] = leadControl(id).First
	delete(p.moved, id)
	delete(p.silenced, id)
	if id == "fx-echo" || id == "fx-verb" {
		p.silenced[id] = true
	}
	if id == EffectsSourceID {
		p.sourced = false
	}
}

// EffectSwitched is what the middle one of the three buttons beside a lead sets it
// to, as SelectNext and SelectPrevious are the others': off, or on again.
const EffectSwitched = "@switched"

// Press is what to set for a button beside lead id that turns it way: the next
// place up or down, or off or on again. ok is false for what is no way.
func (p *EffectPanel) Press(id, way string) (sets []EffectSet, ok bool) {
	by := map[string]int{SelectNext: 1, SelectPrevious: -1}[way]
	switch {
	case !effectLeadIDs[id] || by == 0 && way != EffectSwitched:
		return nil, false
	case by == 0:
		return p.Toggle(id), true
	}
	d := leadControl(id)
	if d.IsSelect {
		at := slices.IndexFunc(d.Options, func(o ControlOption) bool { return o.Value == p.at[id] }) + by
		return []EffectSet{{id, d.Options[max(0, min(at, len(d.Options)-1))].Value}}, true
	}
	was, _ := strconv.ParseFloat(p.at[id], 64) //nolint:errcheck // the panel wrote it
	to := d.Stepped(was, offRound(max(d.Min, min(was+float64(by)*d.Step, d.Max))))
	return []EffectSet{{id, controlValue(to)}}, true
}

// ForgetAll is that every lead was reset.
func (p *EffectPanel) ForgetAll() {
	for id := range effectLeadIDs {
		p.Forget(id)
	}
}
