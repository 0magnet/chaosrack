package rackhost

import (
	"strings"

	"github.com/0magnet/chaosrack/pkg/racktui"
)

// optionRing is a selector's options printed round it, as Style's KNOB
// ring: the one chosen in the lit ink and the rest in the other. The page
// lights the choice and leaves every word where it is.
type optionRing struct {
	items []int // the words, by option
	lit   int   // the chosen word's ink
	unlit int   // the others'
}

// findOptionRing is the ring of c's options among items lo to hi in its box,
// as the page drew it for value: one word an option, in the options' order,
// most of them the option's name. A short name ("chrm" for chrome) counts by
// its place.
func (r *Rack) findOptionRing(c *racktui.Control, value string, box [4]float64, lo, hi int) (optionRing, bool) {
	n := len(c.Options)
	if !c.IsSelect || n < 2 {
		return optionRing{}, false
	}
	var words []int
	for i := lo; i < hi; i++ {
		if it := r.pic.Items[i]; it != nil && it.Text != "" && it.Ink != nil && inside(it, box) {
			words = append(words, i)
		}
	}
	names := func(k int, t string) bool {
		t = strings.TrimSpace(t)
		return strings.EqualFold(t, c.Options[k]) || strings.EqualFold(t, labelOf(c, c.Options[k]))
	}
	for s := 0; s+n <= len(words); s++ {
		run := words[s : s+n]
		same := 0
		for k, i := range run {
			if names(k, r.pic.Items[i].Text) {
				same++
			}
		}
		if same*2 <= n {
			continue
		}
		ring := optionRing{items: append([]int(nil), run...), lit: -1, unlit: -1}
		for k, i := range run {
			if c.Options[k] == value {
				ring.lit = *r.pic.Items[i].Ink
			} else if ring.unlit < 0 {
				ring.unlit = *r.pic.Items[i].Ink
			}
		}
		if ring.lit < 0 || ring.unlit < 0 || ring.lit == ring.unlit {
			continue
		}
		return ring, true
	}
	return optionRing{}, false
}

// lightOptions lights the word of c's value in the ring and dims the rest.
func (r *Rack) lightOptions(rg optionRing, c *racktui.Control) {
	for k, item := range rg.items {
		ink := rg.unlit
		if k < len(c.Options) && c.Options[k] == c.Value {
			ink = rg.lit
		}
		if it := r.pic.Items[item]; it.Ink == nil || *it.Ink != ink {
			r.pic.Gen++
			cp := *it
			cp.Ink = &ink
			r.pic.Items[item] = &cp
			r.changed[item] = r.pic.Gen
		}
	}
}
