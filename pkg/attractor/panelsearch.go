package attractor

import (
	"slices"
	"strings"

	"github.com/0magnet/chaosrack/manual"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/panelsearch"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// PanelSearchRack is a rack as the search for its controls reads it, the same for
// every front end.
type PanelSearchRack struct {
	Controls []racktui.Control
	Bays     [][]manual.Module // each bay's page of the manual, bay 1 first
	Model    string            // the model on the panel
}

// panelSearchCell is a cell of a bay's page and the module it is in.
type panelSearchCell struct {
	manual.Cell
	module string
}

// Entries are what can be found on the rack: its controls in its order, what else
// has an address, the models, and the rest of the manual's entries.
func (r PanelSearchRack) Entries() []panelsearch.Entry {
	cells, order := map[string]panelSearchCell{}, []string(nil)
	for _, mods := range r.Bays {
		for _, m := range mods {
			for _, c := range m.Cells {
				if _, ok := cells[c.Loc]; !ok {
					order = append(order, c.Loc)
				}
				cells[c.Loc] = panelSearchCell{c, m.Name}
			}
		}
	}
	at := map[string]int{} // how many controls share a cell
	for i := range r.Controls {
		at[r.Controls[i].Loc]++
	}
	owners, knobs := panelSearchOwners(r.Model)
	out := make([]panelsearch.Entry, 0, len(r.Controls)+len(modeInfo)+len(manual.Keys()))
	// said is where each key of the manual is on the panel, shown the keys whose
	// text an entry here has.
	said, shown, addressed := map[string]string{}, map[string]bool{}, map[string]bool{}
	for i := range r.Controls {
		c := &r.Controls[i]
		e := panelsearch.Entry{Address: c.Loc, ID: c.ID, Label: c.Label, Module: c.Module}
		for _, key := range []string{c.ID, "p." + c.ID} {
			if e.Text = manual.Text(key); e.Text != "" {
				shown[key] = true
				break
			}
		}
		if owner := owners[c.ID]; owner != "" {
			// Its place now has a knob of the model that is on.
			e.Address, e.Owner, e.OwnerLabel = "", owner, ModelLabel(owner)
		} else if cell, ok := cells[c.Loc]; ok && c.Loc != "" {
			e.Module = cell.module
			// Pins share one cell, whose tooltip is about none of them.
			if at[c.Loc] == 1 || cell.has(c.ID) {
				if addressed[c.Loc] = true; e.Text == "" {
					e.Text = cell.Tip
					cell.shownMark(shown)
				}
				if name := panelSearchName(cell.Tip); (e.Label == "" || e.Label == e.ID) && name != "" {
					e.Label = name
				}
			}
		}
		said[c.ID] = e.Address
		out = append(out, e)
	}
	// The page has the knobs only of the models that were on.
	for _, k := range knobs {
		if _, ok := said[k.ID]; !ok {
			said[k.ID], shown["p."+k.ID] = "", true
			out = append(out, k)
		}
	}
	for _, loc := range order {
		c := cells[loc]
		if addressed[loc] || strings.HasPrefix(c.Tip, "Unassigned") {
			continue
		}
		e := panelsearch.Entry{Address: loc, ID: c.key(), Label: panelSearchName(c.Tip), Module: c.module, Text: c.Tip}
		for _, k := range c.Keys {
			if _, ok := said[k]; !ok {
				said[k] = loc
			}
		}
		c.shownMark(shown)
		out = append(out, e)
	}
	out = append(out, panelSearchModels()...)
	return append(out, r.passages(said, shown)...)
}

func (c panelSearchCell) has(id string) bool { return slices.Contains(c.Keys, id) }

// key is the one of c's keys that names it best: its entry's, else the first that
// is not a reset button's.
func (c panelSearchCell) key() string {
	if k, ok := manual.EntryKey(c.Tip, c.Keys); ok {
		return k
	}
	for _, k := range c.Keys {
		if !strings.HasPrefix(k, "rst-") {
			return k
		}
	}
	return ""
}

// shownMark notes in shown the keys whose text c's tooltip is.
func (c panelSearchCell) shownMark(shown map[string]bool) {
	for _, k := range c.Keys {
		if manual.Text(k) == c.Tip {
			shown[k] = true
		}
	}
}

// panelSearchOwners names, for each knob that only other models than live have, the
// first of them, and lists those knobs.
func panelSearchOwners(live string) (owners map[string]string, knobs []panelsearch.Entry) {
	owners, own := map[string]string{}, map[string]bool{}
	for _, p := range modelKnobsAll(live) {
		own[p.ID] = true
	}
	for _, m := range CatalogKeys() {
		for _, p := range modelKnobsAll(m) {
			if own[p.ID] || owners[p.ID] != "" {
				continue
			}
			owners[p.ID] = m
			knobs = append(knobs, panelsearch.Entry{ID: p.ID, Label: p.Label, Module: "visual · model", Text: manual.Text("p." + p.ID), Owner: m, OwnerLabel: ModelLabel(m)})
		}
	}
	return owners, knobs
}

// modelKnobsAll are model's knobs, with the INTG, HOLD and LOOP that a flow has besides.
func modelKnobsAll(model string) []ModelParam {
	knobs := ModelParams(model)
	if dynamics.HasFlow(model) {
		knobs = append(knobs, ModelParam{model + dynamics.IntegratorSuffix, "intg"})
	}
	if dynamics.HoldKnown(model) {
		knobs = append(knobs, ModelParam{model + dynamics.HoldSuffix, "hold"}, ModelParam{model + dynamics.HoldLoopSuffix, "loop"})
	}
	return knobs
}

// panelSearchModels are the models, each once, under its first category.
func panelSearchModels() []panelsearch.Entry {
	var out []panelsearch.Entry
	seen := map[string]bool{}
	for _, g := range Catalog() {
		for _, m := range g.Models {
			if !seen[m.Key] {
				seen[m.Key] = true
				out = append(out, panelsearch.Entry{Kind: panelsearch.Model, ID: m.Key, Label: m.Label, Module: g.Label, Text: ModelDescription(m.Key)})
			}
		}
	}
	return out
}

// passages are the manual's entries that are not shown yet and no model's, with the
// address of the part each is about where there is one.
func (r PanelSearchRack) passages(said map[string]string, shown map[string]bool) []panelsearch.Entry {
	for _, mods := range r.Bays {
		for _, m := range mods {
			for _, k := range m.Keys {
				if _, ok := said[k]; !ok && m.Range != "" {
					said[k] = m.Range
				}
			}
		}
	}
	var out []panelsearch.Entry
	for _, k := range manual.Keys() {
		if shown[k] || strings.HasPrefix(k, "model.") {
			continue
		}
		part, _, _ := strings.Cut(strings.TrimPrefix(k, "p."), "=")
		e := panelsearch.Entry{Kind: panelsearch.Passage, Address: said[part], ID: k, Text: manual.Text(k)}
		if e.Label = panelSearchName(e.Text); e.Label == "" {
			if entry, ok := manual.Lookup(k); ok {
				e.Label = entry.Heading
			}
		}
		out = append(out, e)
	}
	return out
}

// panelSearchNameMost is the longest a name before a dash is, in bytes.
const panelSearchNameMost = 40

// panelSearchName is the name a tooltip opens with, before its dash and after the
// path a dial's has, or "".
func panelSearchName(tip string) string {
	line, _, _ := strings.Cut(tip, "\n")
	name, _, ok := strings.Cut(line, " — ")
	if !ok {
		return ""
	}
	if i := strings.LastIndex(name, " / "); i >= 0 {
		name = name[i+len(" / "):]
	}
	if len(name) > panelSearchNameMost {
		return ""
	}
	return name
}

// PanelSearchHint is the few words of what the manual says of e that a list has
// room for, without the name they open with.
func PanelSearchHint(e panelsearch.Entry) string {
	text := manual.FirstSentence(e.Text)
	if _, rest, ok := strings.Cut(text, " — "); ok && panelSearchName(text) != "" {
		return rest
	}
	return text
}

// PanelSearchOwner is the entry of the model whose knob e is.
func PanelSearchOwner(e panelsearch.Entry) panelsearch.Entry {
	return panelsearch.Entry{Kind: panelsearch.Model, ID: e.Owner, Label: e.OwnerLabel, Module: "put it on the rack", Text: ModelDescription(e.Owner)}
}

// PanelSearchOwnerSays is what picking a knob of another model says.
func PanelSearchOwnerSays(e panelsearch.Entry) string {
	return e.Label + " is a knob of " + e.OwnerLabel + ", which is not on the panel now."
}

// PanelSearchAwaySays is what picking a part that has no place now says.
func PanelSearchAwaySays(e panelsearch.Entry) string {
	name := e.Label
	if name == "" {
		name = e.ID
	}
	return name + " has no place on the panel now."
}
