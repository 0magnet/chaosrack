package rackhost

import (
	"fmt"
	"slices"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// OptionHeadings is the heading each option of selector id stands under, ""
// for one under none, or nil for a selector without headings: the models by
// category, as the page's list has them.
func (r *Rack) OptionHeadings(id string) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	i, ok := r.byID[id]
	if !ok || id != r.selector {
		return nil
	}
	out := make([]string, len(r.ctls[i].Options))
	for k, key := range r.ctls[i].Options {
		out[k] = attractor.ModelCategory(key)
	}
	return out
}

// OptionShow has selector id's cell show value without choosing it, while a
// hand turns to it: its readout, its ring of words and, for the model's, the
// two rings' pointers and the lit category. Its own value shows it as it was.
func (r *Rack) OptionShow(id, value string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	i, ok := r.byID[id]
	if !ok || !slices.Contains(r.ctls[i].Options, value) {
		return fmt.Errorf("%s has no option %q", id, value)
	}
	if id == r.selector {
		r.modelCellShow(r.familyShown(value))
	}
	c := r.ctls[i]
	c.Value = value
	r.turn(&c)
	return nil
}

// modelCellShow puts model's own picture of the MODEL cell in the panel, out
// of that model's bank, and leaves the rest of the bank as it is.
func (r *Rack) modelCellShow(model string) {
	b := r.cat.Banks[model]
	if b == nil {
		return
	}
	box, ok := b.Ctls[r.selector]
	if !ok {
		return
	}
	var now, then []int
	for i := r.outside; i < len(r.pic.Items); i++ {
		if it := r.pic.Items[i]; it != nil && inside(it, box) {
			now = append(now, i)
		}
	}
	for i, it := range b.Items {
		if it != nil && inside(it, box) {
			then = append(then, i)
		}
	}
	if len(now) != len(then) {
		return // drawn another way: the readout alone says it
	}
	r.pic.Gen++
	for k, i := range now {
		r.pic.Items[i] = b.Items[then[k]]
		r.changed[i] = r.pic.Gen
	}
}
