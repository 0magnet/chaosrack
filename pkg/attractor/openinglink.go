package attractor

import (
	"slices"
	"strings"
)

// openingWas is what a flow's constant opened at when links left it unsaid.
type openingWas struct{ id, value string }

// openingsWere are the flows that open at other constants now, those before
// were a loop or a torus. A link to one always says these (writeOpeningsMoved).
var openingsWere = map[string][]openingWas{
	"sprott":      {{"sprott-a", "1.6"}, {"sprott-b", "1.85"}},
	"dequanli":    {{"dequan-e", "55"}},
	"threescroll": {{"tscroll-d", "0.65"}},
}

// openingMoved reports whether model's constant id opened elsewhere once, so
// that a link says it even where it is as it opens.
func openingMoved(model, id string) bool {
	return slices.ContainsFunc(openingsWere[model], func(w openingWas) bool { return w.id == id })
}

// openingSaid reports whether pairs, each KEY and its value apart by sep, say
// model's constant id, by its whole id or without the model's name.
func openingSaid(pairs []string, prefix, sep, model, id string) bool {
	return slices.ContainsFunc(pairs, func(p string) bool {
		key, _, _ := strings.Cut(p, sep)
		key, ok := strings.CutPrefix(key, prefix)
		return ok && (key == id || model+"-"+key == id)
	})
}

// openingLink is link h, made before those flows opened as they do now, saying
// what they opened at. A model's name alone is no old view, and stays.
func openingLink(h string) string {
	parts := strings.Split(h, "&")
	if len(parts) < 2 {
		return h
	}
	for i, p := range parts {
		if cells, ok := strings.CutPrefix(p, LinkGridCells+"="); ok {
			parts[i] = LinkGridCells + "=" + openingCells(cells)
		}
	}
	model := strings.TrimPrefix(parts[0], "#")
	parts = openingAdded(parts, model, model)
	for _, p := range parts[1:] {
		if id, ok := strings.CutPrefix(p, LinkBifSweep+"="); ok {
			if flow, _, ok := BifSweepOf(id); ok && flow != model {
				parts = openingAdded(parts, model, flow) // the flow whose diagram it is
			}
		}
	}
	return strings.Join(parts, "&")
}

// openingAdded is parts, a link of shown, with what flow opened at where they
// do not say it.
func openingAdded(parts []string, shown, flow string) []string {
	for _, w := range openingsWere[flow] {
		if !openingSaid(parts[1:], "p.", "=", shown, w.id) {
			parts = append(parts, "p."+strings.TrimPrefix(w.id, shown+"-")+"="+w.value)
		}
	}
	return parts
}

// openingCells is the same for the cells of a grid that have such a model for
// their own.
func openingCells(text string) string {
	cells := strings.Split(LinkTextUnescape(text), ";")
	added := false
	for i, cell := range cells {
		_, vals, _ := strings.Cut(cell, ":")
		pairs := strings.Split(vals, ",")
		for _, p := range pairs {
			model, own := strings.CutPrefix(p, linkGridCellModel+":")
			if !own {
				continue
			}
			for _, w := range openingsWere[model] {
				if !openingSaid(pairs, "", ":", model, w.id) {
					cells[i] += "," + strings.TrimPrefix(w.id, model+"-") + ":" + w.value
					added = true
				}
			}
		}
	}
	if !added {
		return text
	}
	return strings.Join(cells, ";")
}
