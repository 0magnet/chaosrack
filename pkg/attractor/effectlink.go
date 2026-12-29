package attractor

import (
	"slices"
	"strings"
)

// Links to the effects, which have the keys of the switches that were there: an
// effect's switch, and its knobs as they stood, on or off. New links are written
// the same way, so that an old rack opens them too.

// EffectLinkRemembered begins a value that a lead is only to be found at, its
// effect being off.
const EffectLinkRemembered = "~"

// HarmonySourceID is what HARMONY counts from, the note PITCH gives or the sound.
const HarmonySourceID = "fx-pit-from"

// harmonyOfTheSound is its place for the sound, which a link made before it had one
// means.
const harmonyOfTheSound = "1"

// HarmonyOnPitch reports whether HARMONY and PITCH are both on, where a link always
// says what HARMONY counts from.
func (p *EffectPanel) HarmonyOnPitch() bool { return p.On("fx-pit-harm") && p.On("fx-pit-tune") }

// harmonyLinkOld reports whether a link that has the effects on, with their leads at
// values, was made before HARMONY could count from the pitch and is heard as it was.
func harmonyLinkOld(parts []string, on map[string]bool, values map[string]string) bool {
	up := func(id string) bool {
		d := leadControl(id)
		v, said := values[id]
		if !said {
			v = d.First
		}
		return !d.OffValue(strings.TrimPrefix(v, EffectLinkRemembered))
	}
	key := ModuleControl(HarmonySourceID).PermaKey + "="
	return on["fx-pit-on"] && up("fx-pit-harm") && up("fx-pit-tune") &&
		!slices.ContainsFunc(parts, func(part string) bool { return strings.HasPrefix(part, key) })
}

// effectSwitchKeys are the names by their link keys, and effectLeadKeys the leads.
var effectSwitchKeys, effectLeadKeys = func() (names, leads map[string]string) {
	names, leads = map[string]string{}, map[string]string{}
	for i := range rackModules {
		for _, s := range rackModules[i].Switches {
			if EffectName(s.ID) {
				names[s.LinkKey] = s.ID
			}
		}
		for d := range rackModules[i].Controls {
			if effectLeadIDs[d.ID] && d.PermaKey != "" {
				leads[d.PermaKey] = d.ID
			}
		}
	}
	return names, leads
}()

// effectSwitchKey is the link key of name id.
func effectSwitchKey(id string) string {
	for key, name := range effectSwitchKeys {
		if name == id {
			return key
		}
	}
	return ""
}

// leadSwitch is the name of lead id's effect.
func leadSwitch(id string) string {
	for _, e := range effectLeads {
		if slices.Contains(e.Leads, id) {
			return e.Switch
		}
	}
	return EffectsSwitch
}

// effectLinkMigrate is link h with its settings of the effects in the order the
// panel takes them, or h where it has none.
func effectLinkMigrate(h string) string {
	parts := strings.Split(h, "&")
	if !slices.ContainsFunc(parts[1:], func(part string) bool {
		key, _, _ := strings.Cut(part, "=")
		return effectSwitchKeys[key] != "" || effectLeadKeys[key] != ""
	}) {
		return h
	}
	return strings.Join(append(parts[:1:1], effectLinkRead(parts[1:])...), "&")
}

// effectLinkRead has a link's settings of the effects after the others: SOURCE,
// the switches, and the leads, of which one whose effect the link has off is only
// remembered.
func effectLinkRead(parts []string) []string {
	var out, names, leads []string
	on, values := map[string]bool{}, map[string]string{}
	source := ""
	for _, part := range parts {
		key, v, _ := strings.Cut(part, "=")
		switch id := effectLeadKeys[key]; {
		case effectSwitchKeys[key] != "":
			names = append(names, part)
			on[effectSwitchKeys[key]] = v == "1"
		case id == EffectsSourceID:
			source = strings.TrimPrefix(v, EffectLinkRemembered)
		case id != "":
			leads = append(leads, part)
			values[id] = v
		default:
			out = append(out, part)
		}
	}
	sourceKey := leadControl(EffectsSourceID).PermaKey
	if source != "" && source != EffectOff {
		out = append(out, sourceKey+"="+EffectLinkRemembered+source)
	}
	// The module's own switch first: the others leave its effects as they are then.
	slices.SortStableFunc(names, func(a, b string) int { return effectSwitchRank(a) - effectSwitchRank(b) })
	out = append(out, names...)
	for _, part := range leads {
		key, v, _ := strings.Cut(part, "=")
		d := leadControl(effectLeadKeys[key])
		v = strings.TrimPrefix(v, EffectLinkRemembered)
		if !on[leadSwitch(d.ID)] {
			v = EffectLinkRemembered + v
		} else if d.OnNearest != "" && d.OffValue(v) && (d.ID != "fx-pit-harm" || values["fx-pit-tune"] == "" || leadControl("fx-pit-tune").OffValue(values["fx-pit-tune"])) {
			v = d.OnNearest
		}
		out = append(out, key+"="+v)
	}
	if harmonyLinkOld(parts, on, values) {
		out = append(out, ModuleControl(HarmonySourceID).PermaKey+"="+harmonyOfTheSound)
	}
	if source == EffectOff {
		out = append(out, sourceKey+"="+EffectOff)
	}
	return out
}

// effectSwitchRank is 0 for the setting of EffectsSwitch and 1 for the others'.
func effectSwitchRank(part string) int {
	if key, _, _ := strings.Cut(part, "="); effectSwitchKeys[key] == EffectsSwitch {
		return 0
	}
	return 1
}

// ownLinkDefault is what a link that does not say it has lead id of the Effects
// module at with its switch on.
func ownLinkDefault(id string) string {
	if id == "fx-echo" || id == "fx-verb" {
		return leadControl(id).First
	}
	return leadControl(id).Off
}

// Link is what a link says of the effects: keys and values.
func (p *EffectPanel) Link() (out []EffectSet) {
	say := func(key, v, unsaid string) {
		if !sameValue(v, unsaid) {
			out = append(out, EffectSet{key, v})
		}
	}
	source := leadControl(EffectsSourceID)
	at := p.at[EffectsSourceID]
	switch {
	case at == EffectOff && !p.ownOn() && !p.othersOn():
		at = p.kept[EffectsSourceID]
	case at == EffectsSystem || at == EffectsBoth:
		at = EffectsAll // how the machine is wired stays with the machine
	}
	say(source.PermaKey, at, source.First)
	own := p.ownOn() || p.On(EffectsSourceID) && !p.othersOn()
	say(effectSwitchKey(EffectsSwitch), switchValue(own), "0")
	for _, id := range effectsOwnLeads {
		v := p.at[id]
		if !own && p.silenced[id] {
			v = p.kept[id]
		}
		say(leadControl(id).PermaKey, v, ownLinkDefault(id))
	}
	for i := range effectLeads {
		e := &effectLeads[i]
		on := p.effectOn(e)
		say(effectSwitchKey(e.Switch), switchValue(on), "0")
		for _, id := range e.Leads {
			v := p.kept[id]
			if on {
				v = p.at[id]
			}
			say(leadControl(id).PermaKey, v, leadControl(id).First)
		}
	}
	for _, id := range []string{tapeSwitch, tapeStop, tapeBackwards} {
		say(effectSwitchKey(id), p.at[id], "0")
	}
	return out
}
