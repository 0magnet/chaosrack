package attractor

import (
	"fmt"
	"maps"
	"math/rand"
	"slices"
	"strings"
	"testing"
)

// panelRack is a rack of which the effects' leads and names are all there is.
type panelRack struct {
	t *testing.T
	p *EffectPanel
	// at is where the rack's own controls are, each set as the panel said.
	at  map[string]string
	now float64
}

func newPanelRack(t *testing.T) *panelRack {
	r := &panelRack{t: t, p: NewEffectPanel(), at: map[string]string{}, now: 100}
	maps.Copy(r.at, r.p.at)
	return r
}

// set turns control id as a hand or a script does, 10 seconds after the last.
func (r *panelRack) set(id, v string) {
	r.t.Helper()
	r.now += 10
	r.at[id] = v
	r.sets(r.p.Turn(id, v, r.now))
}

func (r *panelRack) sets(sets []EffectSet) {
	r.t.Helper()
	for _, s := range sets {
		r.at[s.ID] = s.Value
		if more := r.p.Turn(s.ID, s.Value, r.now); len(more) > 0 {
			r.t.Errorf("told that %s is at %s, as it said, the panel has more to say: %v", s.ID, s.Value, more)
		}
	}
	for id, v := range r.p.at {
		if !sameValue(v, r.at[id]) {
			r.t.Errorf("the panel has %s at %s and the rack at %s", id, v, r.at[id])
		}
	}
}

// link opens a link on the rack.
func (r *panelRack) link(link string) {
	r.t.Helper()
	for _, part := range strings.Split(migrateHash("#lorenz&"+link), "&")[1:] {
		key, v, _ := strings.Cut(part, "=")
		id := effectSwitchKeys[key]
		if id == "" {
			id = effectLeadKeys[key]
		}
		if id == "" {
			continue
		}
		if v, kept := strings.CutPrefix(v, EffectLinkRemembered); kept {
			r.sets(r.p.Remember(id, v))
			continue
		}
		r.at[id] = v
		r.sets(r.p.Turn(id, v, r.now))
	}
}

func (r *panelRack) linkSaid() string {
	var out []string
	for _, s := range r.p.Link() {
		out = append(out, s.ID+"="+s.Value)
	}
	return strings.Join(out, "&")
}

func (r *panelRack) want(sets ...string) {
	r.t.Helper()
	for pair := range slices.Chunk(sets, 2) {
		if !sameValue(r.at[pair[0]], pair[1]) {
			r.t.Errorf("%s is at %s, want %s", pair[0], r.at[pair[0]], pair[1])
		}
	}
}

func TestEveryLeadHasAnOffAndItsEffectAKnob(t *testing.T) {
	for id := range effectLeadIDs {
		d := leadControl(id)
		if d == nil || d.Off == "" || d.First == "" {
			t.Fatalf("lead %s: %+v", id, d)
		}
		rest := controlValue(d.Def)
		if d.IsSelect {
			rest = d.SelectDef
		}
		if !d.OffValue(rest) {
			t.Errorf("%s opens at %s, off is %s", id, rest, d.Off)
		}
		if d.IsSelect && d.Options[0].Value != EffectOff {
			t.Errorf("%s does not begin with off", id)
		}
		if !d.IsSelect && (d.Word(d.Def) != EffectOff || d.OffApart && (d.Settle(d.Min+d.Step/3) != d.Min || d.Settle(d.Min+d.Step*0.8) != d.Lowest())) {
			t.Errorf("%s reads %q at off", id, d.Word(d.Def))
		}
	}
	for _, m := range []*RackModule{&moduleEffects, &moduleWobbulator, &moduleSweep, &moduleCrush, &moduleBlend, &moduleFreeze, &modulePicture} {
		if len(m.Cells)%3 != 0 {
			t.Errorf("%s has %d cells, which leaves some of a column empty", m.Title, len(m.Cells))
		}
		for _, s := range m.Switches {
			if !s.Unseen || !EffectName(s.ID) && s.ID != WobbulatorRoute {
				t.Errorf("%s has switch %s", m.Title, s.ID)
			}
		}
		for d := range m.Controls {
			if len([]rune(d.Label)) > 8 {
				t.Errorf("%s: %q is longer than its display", d.ID, d.Label)
			}
			for _, o := range d.Options {
				if len([]rune(o.Text)) > 8 {
					t.Errorf("%s: %q is longer than its display", d.ID, o.Text)
				}
			}
		}
	}
}

// An old name turns its effect on where it stood, and off, and the knob does as
// much to the name.
func TestEveryNameGoesWithItsKnob(t *testing.T) {
	for _, e := range effectLeads {
		r := newPanelRack(t)
		r.set(e.Switch, "1")
		on := map[string]string{}
		for _, id := range e.Leads {
			on[id] = leadControl(id).First
			r.want(id, on[id])
		}
		sound := !strings.HasPrefix(e.Switch, PictureEffectControls)
		if got := r.at[EffectsSourceID] == EffectsAll; got != sound {
			t.Errorf("%s has SOURCE at %s", e.Switch, r.at[EffectsSourceID])
		}
		r.want(EffectsSwitch, "0", "fx-echo", "0", "fx-verb", "0")
		r.set(e.Switch, "0")
		for _, id := range e.Leads {
			r.want(id, leadControl(id).Off)
		}
		r.want(EffectsSourceID, EffectOff)

		lead := e.Leads[0]
		other := controlValue(leadControl(lead).Max)
		if leadControl(lead).IsSelect {
			other = "2"
		}
		r.set(lead, other)
		r.want(e.Switch, "1", EffectsSourceID, EffectOff)
		r.set(lead, leadControl(lead).Off)
		r.want(e.Switch, "0")
		r.set(e.Switch, "1")
		r.want(lead, other)
	}
}

func TestATurnDownToOffIsNotWhereAKnobIsFound(t *testing.T) {
	r := newPanelRack(t)
	r.set("fx-phs-dpth", "0.4")
	r.now += 5
	for _, v := range []string{"0.3", "0.2", "0.1", "0", "-0.01"} {
		r.now += 0.1
		r.at["fx-phs-dpth"] = v
		r.sets(r.p.Turn("fx-phs-dpth", v, r.now))
	}
	r.want("fx-phs-on", "0")
	r.sets(r.p.Toggle("fx-phs-dpth"))
	r.want("fx-phs-dpth", "0.4", "fx-phs-on", "1")
	r.sets(r.p.Toggle("fx-phs-dpth"))
	r.want("fx-phs-dpth", "-0.01", "fx-phs-on", "0")
	r.sets(r.p.Toggle("fx-pit-tune"))
	r.want("fx-pit-tune", "12", "fx-pit-on", "1", "fx-pit-harm", "0")
}

func TestTheTapesKnobIsItsThreeSwitches(t *testing.T) {
	r := newPanelRack(t)
	r.set(tapeSwitch, "1")
	r.want(EffectsTape, tapeRun, EffectsSourceID, EffectsAll)
	r.set(tapeBackwards, "1")
	r.want(EffectsTape, tapeReversed)
	r.set(tapeStop, "1")
	r.want(EffectsTape, tapeStopped, tapeBackwards, "1")
	r.set(tapeStop, "0")
	r.want(EffectsTape, tapeReversed)
	r.set(EffectsTape, tapeRun)
	r.want(tapeSwitch, "1", tapeStop, "0", tapeBackwards, "0")
	r.set(EffectsTape, tapeStopped)
	r.want(tapeSwitch, "1", tapeStop, "1", tapeBackwards, "0")
	r.set(EffectsTape, EffectOff)
	r.want(tapeSwitch, "0")
}

// The one switch of drive, fold, vowel, echo and reverb.
func TestTheEffectsSwitchIsTheirKnobsAndSource(t *testing.T) {
	r := newPanelRack(t)
	r.set("fx-driv", "0.7")
	r.want(EffectsSwitch, "0", EffectsSourceID, EffectOff)
	r.set(EffectsSwitch, "1")
	r.want("fx-driv", "0.7", "fx-echo", "0.35", "fx-verb", "0.25", EffectsSourceID, EffectsAll)
	r.set(EffectsSourceID, EffectsKeys)
	r.set("fx-phs-on", "1")
	r.set(EffectsSwitch, "0")
	r.want("fx-driv", "0", "fx-echo", "0", "fx-phs-dpth", "0.7", EffectsSourceID, EffectsKeys)
	r.set(EffectsSwitch, "1")
	r.want("fx-driv", "0.7", "fx-echo", "0.35")
	r.set("fx-phs-on", "0")
	r.set(EffectsSwitch, "0")
	r.want(EffectsSourceID, EffectOff, "fx-driv", "0.7")
	r.set(EffectsSwitch, "1")
	r.want(EffectsSourceID, EffectsKeys)

	r = newPanelRack(t)
	r.p.Asked("fx-echo")
	r.set(EffectsSwitch, "1")
	r.want("fx-echo", "0", "fx-verb", "0.25")
}

// oldRack is what a link was before: the switches, and the knobs whether on or
// off.
type oldRack map[string]string

func openOldRack(link string) oldRack {
	r := oldRack{}
	for _, id := range effectNames() {
		r[id] = "0"
	}
	for id := range effectLeadIDs {
		if id != EffectsTape {
			r[id] = leadControl(id).First
		}
	}
	for _, id := range effectsOwnLeads {
		r[id] = ownLinkDefault(id)
	}
	for part := range strings.SplitSeq(link, "&") {
		key, v, _ := strings.Cut(part, "=")
		if id := effectSwitchKeys[key]; id != "" {
			r[id] = v
		} else if id := effectLeadKeys[key]; id != "" {
			r[id] = v
		}
	}
	return r
}

// heard is what of it is heard and seen: the source, and the leads of what is on.
func (r oldRack) heard() map[string]string {
	out := map[string]string{}
	sound := false
	for _, e := range effectLeads {
		if r[e.Switch] == "1" {
			sound = sound || !strings.HasPrefix(e.Switch, PictureEffectControls)
			for _, id := range e.Leads {
				out[id] = r[id]
			}
		}
	}
	if r[EffectsSwitch] == "1" {
		for _, id := range effectsOwnLeads {
			if !leadControl(id).OffValue(r[id]) {
				sound = true
				out[id] = r[id]
			}
		}
	}
	if r[tapeSwitch] == "1" {
		sound = true
		out["tape"] = r[tapeStop]
		if r[tapeStop] != "1" {
			out["tape"] += r[tapeBackwards]
		}
	}
	if sound {
		out[EffectsSourceID] = r[EffectsSourceID]
	}
	return out
}

// heard is the same of the rack now.
func (r *panelRack) heard() map[string]string {
	out := map[string]string{}
	for i := range effectLeads {
		if e := &effectLeads[i]; r.at[e.Switch] == "1" {
			for _, id := range e.Leads {
				out[id] = r.at[id]
			}
		}
	}
	for _, id := range effectsOwnLeads {
		if !leadControl(id).OffValue(r.at[id]) {
			out[id] = r.at[id]
		}
	}
	switch r.at[EffectsTape] {
	case tapeRun:
		out["tape"] = "00"
	case tapeStopped:
		out["tape"] = "1"
	case tapeReversed:
		out["tape"] = "01"
	}
	if r.p.ownOn() || r.p.othersOn() {
		out[EffectsSourceID] = r.at[EffectsSourceID]
	}
	return out
}

func sameHeard(a, b map[string]string) bool {
	return maps.EqualFunc(a, b, func(x, y string) bool {
		return sameValue(x, y) || sameValue(x, "0.01") && y == "0" || x == "0" && sameValue(y, "0.01")
	})
}

// Any old link opens as it did, and what the rack then writes opens so on the old
// rack and on this one.
func TestOldLinksOpenAsTheyDid(t *testing.T) {
	luck := rand.New(rand.NewSource(26)) //nolint:gosec // a test's
	keys := slices.Sorted(maps.Keys(effectSwitchKeys))
	keys = slices.DeleteFunc(keys, func(k string) bool { return k == "" })
	leadKeys := slices.Sorted(maps.Keys(effectLeadKeys))
	if len(keys) != 23 {
		t.Fatalf("%d keys of the switches there were, want 23: %v", len(keys), keys)
	}
	var links []string
	for _, k := range keys {
		links = append(links, k+"=1", k+"=0")
	}
	for range 3000 {
		var parts []string
		for _, k := range keys {
			if luck.Intn(5) == 0 {
				parts = append(parts, k+"=1")
			}
		}
		for _, k := range leadKeys {
			if luck.Intn(4) > 0 {
				continue
			}
			d := leadControl(effectLeadKeys[k])
			v := ""
			switch {
			case d.ID == EffectsSourceID:
				v = []string{"keys", "radio", "scene"}[luck.Intn(3)]
			case d.IsSelect:
				v = d.Options[1+luck.Intn(len(d.Options)-1)].Value
			case d.OnNearest == "" && !d.OffApart && !slices.Contains(effectsOwnLeads, d.ID):
				v = controlValue(d.Max)
			default:
				v = controlValue(d.Lowest())
				if luck.Intn(2) > 0 {
					v = controlValue(offRound(d.Lowest() + float64(luck.Intn(5))*d.Step))
				}
				if d.OnNearest != "" && luck.Intn(2) > 0 {
					v = "0"
				}
			}
			parts = append(parts, k+"="+v)
		}
		luck.Shuffle(len(parts), func(i, j int) { parts[i], parts[j] = parts[j], parts[i] })
		links = append(links, strings.Join(parts, "&"))
	}
	for _, link := range links {
		want := openOldRack(link)
		r := newPanelRack(t)
		r.link(link)
		if got := r.heard(); !sameHeard(got, want.heard()) {
			t.Fatalf("%s\nopens as %v\nand was   %v", link, got, want.heard())
		}
		for id := range effectLeadIDs {
			if id == EffectsTape || slices.Contains(effectsOwnLeads, id) || id == EffectsSourceID || want[leadSwitch(id)] == "1" {
				continue
			}
			if siblings := r.p.siblings(id); len(siblings) == 1 && !leadControl(id).OffValue(want[id]) && !sameValue(r.p.kept[id], want[id]) {
				t.Fatalf("%s\nhas %s at %s to be found, want %s", link, id, r.p.kept[id], want[id])
			}
		}
		said := r.linkSaid()
		if got := openOldRack(said).heard(); !sameHeard(got, want.heard()) {
			t.Fatalf("%s\nis written %s\nwhich an old rack opens as %v\nwant %v", link, said, got, want.heard())
		}
		again := newPanelRack(t)
		again.link(said)
		if !sameHeard(again.heard(), r.heard()) || again.linkSaid() != said {
			t.Fatalf("%s\nis written %s\nand then %s", link, said, again.linkSaid())
		}
	}
}

// A link written now, by any turns of the knobs, opens the same.
func TestLinksHoldWhateverIsTurned(t *testing.T) {
	luck := rand.New(rand.NewSource(27)) //nolint:gosec // a test's
	ids := slices.Sorted(maps.Keys(effectLeadIDs))
	for range 2000 {
		r := newPanelRack(t)
		var turns []string
		for range 1 + luck.Intn(12) {
			id, v := ids[luck.Intn(len(ids))], ""
			if luck.Intn(3) == 0 {
				names := effectNames()
				id, v = names[luck.Intn(len(names))], fmt.Sprint(luck.Intn(2))
			} else if d := leadControl(id); d.IsSelect {
				v = d.Options[luck.Intn(len(d.Options))].Value
				if v == EffectsSystem || v == EffectsBoth {
					v = EffectsAll // which a link says of them
				}
			} else {
				v = controlValue(offRound(d.Min + float64(luck.Intn(4))*d.Step))
			}
			turns = append(turns, id+" "+v)
			r.set(id, v)
		}
		again := newPanelRack(t)
		again.link(r.linkSaid())
		if !sameHeard(again.heard(), r.heard()) {
			t.Fatalf("%v\nis written %s\nwhich opens as %v\nwant %v", turns, r.linkSaid(), again.heard(), r.heard())
		}
	}
}

func TestALinkSaysNothingOfTheMachinesSound(t *testing.T) {
	for _, at := range []string{EffectsSystem, EffectsBoth} {
		r := newPanelRack(t)
		r.set(EffectsSourceID, at)
		r.set("fx-driv", "0.5")
		if got := r.linkSaid(); strings.Contains(got, "exs") {
			t.Errorf("at %s the link is %s", at, got)
		}
	}
	if got := newPanelRack(t).linkSaid(); got != "" {
		t.Errorf("a rack as it opens says %s", got)
	}
}

func TestLinksWithNothingOfTheEffectsAreLeftAlone(t *testing.T) {
	for _, h := range []string{"#lorenz", "#lorenz&z=3&ar=0", "", "#"} {
		if got := migrateHash(h); got != h {
			t.Errorf("%s became %s", h, got)
		}
	}
	h := migrateHash("#lorenz&zpd=0.3&exs=keys&z=4&fvx=1")
	if again := migrateHash(h); again != h {
		t.Errorf("%s became %s", h, again)
	}
}
