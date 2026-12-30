package rackhost

import (
	"strings"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// optionRing is a selector's options printed round it, as Style's KNOB
// ring: the one chosen in the lit ink and the rest in the other. The page
// lights the choice and leaves every word where it is.
type optionRing struct {
	items []int // the words, by option
	lit   int   // the chosen word's ink
	unlit int   // the others'
	// litGlow and litStroke are the chosen word's glow and outline, which
	// the page moves with the choice (.knob-dial-lab.lab-active).
	litGlow   *int
	litStroke float64
	skirt     bool // numbers without their units (scope.SkirtLabels), beside a display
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
	for _, i := range r.partsIn(box, lo, hi) {
		if it := r.pic.Items[i]; it != nil && it.Text != "" && it.Ink != nil && inside(it, box) {
			words = append(words, i)
		}
	}
	names := func(k int, t string) bool {
		return strings.EqualFold(t, c.Options[k]) || strings.EqualFold(t, labelOf(c, c.Options[k]))
	}
	number := func(k int, t string) bool {
		n, _, cut := strings.Cut(labelOf(c, c.Options[k]), " ")
		return cut && t == n
	}
	for s := 0; s+n <= len(words); s++ {
		run := words[s : s+n]
		same, numbers := 0, 0
		for k, i := range run {
			switch t := strings.TrimSpace(r.pic.Items[i].Text); {
			case names(k, t):
				same++
			case number(k, t):
				numbers++
			}
		}
		if (same+numbers)*2 <= n {
			continue
		}
		ring := optionRing{items: append([]int(nil), run...), lit: -1, unlit: -1, skirt: numbers > same}
		for k, i := range run {
			if c.Options[k] == value {
				ring.lit = *r.pic.Items[i].Ink
				ring.litGlow, ring.litStroke = r.pic.Items[i].TextGlow, r.pic.Items[i].TextStroke
			} else if ring.unlit < 0 {
				ring.unlit = *r.pic.Items[i].Ink
			}
		}
		if ring.lit < 0 || ring.unlit < 0 || ring.lit == ring.unlit {
			continue
		}
		return ring, true
	}
	return r.findWaveRing(c, value, box, lo, hi)
}

// findWaveRing is the ring of a selector whose options are drawn round it as waves,
// and one that is no wave (OFF) by its name.
func (r *Rack) findWaveRing(c *racktui.Control, value string, box [4]float64, lo, hi int) (optionRing, bool) {
	ring, waves := optionRing{lit: -1, unlit: -1}, 0
	for i := lo; i < hi; i++ {
		it, k := r.pic.Items[i], len(ring.items)
		if it == nil || it.Ink == nil || !inside(it, box) || k == len(c.Options) {
			continue
		}
		if it.Path != "" {
			waves++
		} else if it.Text == "" || it.FontFace != "" || !strings.EqualFold(it.Text, labelOf(c, c.Options[k])) {
			continue
		}
		if c.Options[k] == value {
			ring.lit = *it.Ink
		} else {
			ring.unlit = *it.Ink
		}
		ring.items = append(ring.items, i)
	}
	return ring, waves > 0 && len(ring.items) == len(c.Options) && ring.lit >= 0 && ring.unlit >= 0
}

// lightOptions lights the word of c's value in the ring and dims the rest.
func (r *Rack) lightOptions(rg optionRing, c *racktui.Control) {
	for k, item := range rg.items {
		ink, glow, stroke := rg.unlit, (*int)(nil), 0.0
		if k < len(c.Options) && c.Options[k] == c.Value {
			ink, glow, stroke = rg.lit, rg.litGlow, rg.litStroke
		}
		it := r.pic.Items[item]
		if it.Ink != nil && *it.Ink == ink && sameGlow(it.TextGlow, glow) && it.TextStroke == stroke {
			continue
		}
		r.pic.Gen++
		cp := *it
		cp.Ink, cp.TextGlow, cp.TextStroke = &ink, glow, stroke
		r.pic.Items[item] = &cp
		r.changed[item] = r.pic.Gen
	}
}

func sameGlow(a, b *int) bool {
	return (a == nil) == (b == nil) && (a == nil || *a == *b)
}

// OptionAt is the selector and the option of it whose name, or whose color, stands at x, y
// round its knob, where a click chooses it.
func (r *Rack) OptionAt(x, y float64) (id, value string, ok bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.optionAt(r.stand.catalogPoint(x, y))
}

// optionAt is OptionAt in the catalog's places. Called with r.mu held.
func (r *Rack) optionAt(x, y float64) (id, value string, ok bool) {
	at := func(i int) bool {
		it := r.pic.Items[i]
		return it != nil && x >= it.X && x <= it.X+it.W && y >= it.Y && y <= it.Y+it.H
	}
	for id, rg := range r.optRings {
		box, shown := r.pic.Ctls[id]
		if !shown || x < box[0] || x > box[0]+box[2] || y < box[1] || y > box[1]+box[3] {
			continue
		}
		for k, item := range rg.items {
			if options := r.ctls[r.byID[id]].Options; k < len(options) && at(item) {
				return id, options[k], true
			}
		}
	}
	for k, i := range r.ledColorDots() {
		if at(i) && k < len(attractor.LEDColors) {
			return "led-color", attractor.LEDColors[k].Name, true
		}
	}
	return "", "", false
}
