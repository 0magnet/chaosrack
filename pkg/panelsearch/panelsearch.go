// Package panelsearch finds a part of the rack by words typed for it: a control
// by its address, id, label, module or what the manual says of it, and a model
// by its name. Every front end gives it one list of entries, so the same words
// find the same parts on all of them.
package panelsearch

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Kind is what an entry is of. Of two that match equally well the lower comes first.
type Kind int

// The kinds of entry.
const (
	Control Kind = iota // a control, or another part with an address
	Model               // a model of the selector
	Passage             // an entry of the manual with no control of its own
)

// Entry is one thing to find.
type Entry struct {
	Kind Kind `json:"kind"`
	// Address is bay.column.row, "" for what is not on the panel now.
	Address string `json:"address,omitempty"`
	// ID is the control's id, the model's key or the manual entry's key.
	ID    string `json:"id"`
	Label string `json:"label"`
	// Module is the control's module, or the model's category.
	Module string `json:"module,omitempty"`
	// Text is what the manual says of it.
	Text string `json:"-"`
	// Owner is the key of the model whose knob this is, and OwnerLabel its name,
	// when that model is not the one on the panel.
	Owner      string `json:"owner,omitempty"`
	OwnerLabel string `json:"ownerLabel,omitempty"`
}

// The fields of an entry by weight, the least first.
const (
	fieldText = iota
	fieldModule
	fieldLabel
	fieldID
	fieldAddress
	fieldCount
)

// How well a word fits a field.
const (
	fitNone   = iota
	fitInside // somewhere inside a word of it
	fitStart  // the start of a word of it
	fitWhole  // a whole word of it
	fitAll    // all there is of it
	fitCount
)

// Index is entries made ready to be searched.
type Index struct {
	entries []Entry
	fields  [][fieldCount]string // in lower case
}

// IndexNew makes entries ready to be searched. What matches equally well keeps
// their order.
func IndexNew(entries []Entry) *Index {
	x := &Index{entries: entries, fields: make([][fieldCount]string, len(entries))}
	for i, e := range entries {
		module := e.Module
		if e.OwnerLabel != "" {
			module += " " + e.Owner + " " + e.OwnerLabel
		}
		x.fields[i] = [fieldCount]string{
			fieldText: strings.ToLower(e.Text), fieldModule: strings.ToLower(module),
			fieldLabel: strings.ToLower(e.Label), fieldID: strings.ToLower(e.ID), fieldAddress: strings.ToLower(e.Address),
		}
	}
	return x
}

// Before is x with only the entries that come before the first of kind.
func (x *Index) Before(kind Kind) *Index {
	i := slices.IndexFunc(x.entries, func(e Entry) bool { return e.Kind == kind })
	if i < 0 {
		return x
	}
	return &Index{entries: x.entries[:i], fields: x.fields[:i]}
}

// Find is at most limit entries that have every word of query, the best first. A
// limit of 0 is all of them, and a query of no words finds nothing.
func (x *Index) Find(query string, limit int) []Entry {
	words := strings.Fields(strings.ToLower(query))
	if x == nil || len(words) == 0 {
		return nil
	}
	type match struct{ at, score int }
	var found []match
	for i := range x.entries {
		if score := entryScore(&x.fields[i], words); score > 0 {
			found = append(found, match{i, score})
		}
	}
	slices.SortStableFunc(found, func(a, b match) int {
		if a.score != b.score {
			return b.score - a.score
		}
		return int(x.entries[a.at].Kind) - int(x.entries[b.at].Kind)
	})
	if limit > 0 && len(found) > limit {
		found = found[:limit]
	}
	out := make([]Entry, len(found))
	for i, m := range found {
		out[i] = x.entries[m.at]
	}
	return out
}

// entryScore is how well fields have words, 0 when one of them is missing. A word
// counts where it weighs most.
func entryScore(fields *[fieldCount]string, words []string) int {
	total := 0
	for _, w := range words {
		best := 0
		for f := fieldCount - 1; f >= 0 && best == 0; f-- {
			fit := wordFit(fields[f], w)
			if f == fieldAddress && fit != fitNone && !addressStarts(fields[f], w) {
				fit = fitNone
			}
			if fit != fitNone {
				best = f*fitCount + fit
			}
		}
		if best == 0 {
			return 0
		}
		total += best
	}
	return total
}

// addressStarts reports whether address begins with w: a number inside one is
// another bay's column, not what was asked for.
func addressStarts(address, w string) bool { return strings.HasPrefix(address, w) }

// wordFit is how w fits text, at the best of its places.
func wordFit(text, w string) int {
	if text == w {
		return fitAll
	}
	best := fitNone
	for from := 0; from < len(text); {
		i := strings.Index(text[from:], w)
		if i < 0 {
			break
		}
		start, end := from+i, from+i+len(w)
		fit := fitInside
		if edge(utf8.DecodeLastRuneInString(text[:start])) {
			fit = fitStart
			if edge(utf8.DecodeRuneInString(text[end:])) {
				return fitWhole
			}
		}
		best = max(best, fit)
		from = end
	}
	return best
}

// edge reports whether the rune beside a match ends a word: none is there, or it
// is neither a letter nor a digit.
func edge(r rune, size int) bool {
	return size == 0 || !unicode.IsLetter(r) && !unicode.IsDigit(r)
}
