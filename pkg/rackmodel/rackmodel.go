// Package rackmodel finds the rack's models among its controls, for the
// remote controls (rackmcp, rackosc): every model of attractor.Catalog, and
// the controls that choose each one.
//
// The model bay's selector does not hold every model. A family's members
// (Sprott A to S) are its own selector's (fam-sprott), and the bay's
// selector holds one of them, the family's slot: the first on a native rack,
// the member chosen last on a page. A member is chosen by putting the bay's
// selector on the slot and the family's on the member, as the panel does.
package rackmodel

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// Model is one model the rack can draw: its key, its label and its group in
// attractor.Catalog.
type Model struct {
	Key, Label, Group string
}

// Setting is one control set to one value.
type Setting struct {
	ID, Value string
}

// List is every model the controls can choose with selector, the model bay's,
// in attractor.Catalog order, each once.
func List(ctls []racktui.Control, selector string) []Model {
	sel, ok := find(ctls, selector)
	if !ok {
		return nil
	}
	var out []Model
	seen := map[string]bool{}
	for _, g := range attractor.Catalog() {
		for _, m := range g.Models {
			if seen[m.Key] {
				continue
			}
			if _, err := choice(ctls, sel, m.Key); err != nil {
				continue
			}
			seen[m.Key] = true
			out = append(out, Model{Key: m.Key, Label: m.Label, Group: g.Label})
		}
	}
	return out
}

// Chosen is the model chosen now: the selector's, or the family member its
// family's selector is on when the selector is on that family.
func Chosen(ctls []racktui.Control, selector string) string {
	sel, ok := find(ctls, selector)
	if !ok {
		return ""
	}
	for _, f := range families(ctls) {
		if slices.Contains(f.Options, sel.Value) && f.Value != "" {
			return f.Value
		}
	}
	return sel.Value
}

// Choice is what to set, in order, to choose model key with selector.
func Choice(ctls []racktui.Control, selector, key string) ([]Setting, error) {
	sel, ok := find(ctls, selector)
	if !ok {
		return nil, fmt.Errorf("the rack has no control %q", selector)
	}
	key, on := attractor.ModelNow(key)
	sets, err := choice(ctls, sel, key)
	if on != "" && err == nil {
		sets = append(sets, Setting{on, "1"})
	}
	return sets, err
}

func choice(ctls []racktui.Control, sel racktui.Control, key string) ([]Setting, error) {
	for _, f := range families(ctls) {
		if slot, ok := familySlot(sel, f); ok && slices.Contains(f.Options, key) {
			return []Setting{{sel.ID, slot}, {f.ID, key}}, nil
		}
	}
	if key != "" && slices.Contains(sel.Options, key) {
		return []Setting{{sel.ID, key}}, nil
	}
	return nil, fmt.Errorf("the rack has no model %q", key)
}

// families are the selectors of a family's members (fam-sprott).
func families(ctls []racktui.Control) []racktui.Control {
	var out []racktui.Control
	for _, c := range ctls {
		if c.IsSelect && strings.HasPrefix(c.ID, "fam-") && len(c.Options) > 0 {
			out = append(out, c)
		}
	}
	return out
}

func find(ctls []racktui.Control, id string) (racktui.Control, bool) {
	i := slices.IndexFunc(ctls, func(c racktui.Control) bool { return c.ID == id })
	if i < 0 {
		return racktui.Control{}, false
	}
	return ctls[i], true
}

// familySlot is the option of sel that stands for family f: whichever of
// f's members sel holds.
func familySlot(sel, f racktui.Control) (string, bool) {
	i := slices.IndexFunc(sel.Options, func(o string) bool { return slices.Contains(f.Options, o) })
	if i < 0 {
		return "", false
	}
	return sel.Options[i], true
}
